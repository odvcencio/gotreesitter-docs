#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export GOWORK=off
export GOFLAGS=-mod=readonly

fail() {
  echo "error: $*" >&2
  exit 1
}

for command in git go gosx tinygo curl grep sed awk mktemp find sort python3; do
  command -v "$command" >/dev/null 2>&1 || fail "required command not found: $command"
done

go_toolchain="$(awk '$1 == "toolchain" { print $2; exit }' go.mod)"
[[ -n "$go_toolchain" ]] || fail "go.mod has no toolchain directive"
[[ "$(go env GOVERSION)" == "$go_toolchain" ]] || fail "Go $(go env GOVERSION) does not match go.mod $go_toolchain"

tinygo_version="$(tinygo version | awk '{ print $3; exit }')"
[[ "$tinygo_version" == "0.41.1" ]] || fail "TinyGo $tinygo_version does not match required 0.41.1"

module_version() {
  local module="$1"
  local metadata
  local version
  metadata="$(go list -m -json "$module")"
  if grep -Eq '"Replace"[[:space:]]*:[[:space:]]*\{' <<<"$metadata"; then
    fail "$module is replaced in the resolved module graph"
  fi
  version="$(awk -F '"' '/^[[:space:]]*"Version"[[:space:]]*:/ { print $4; exit }' <<<"$metadata")"
  [[ -n "$version" ]] || fail "cannot read $module version"
  printf '%s\n' "$version"
}

gosx_version="$(module_version m31labs.dev/gosx)"
gts_version="$(module_version github.com/odvcencio/gotreesitter)"
gosx_cli_version="$(gosx version 2>&1)"
[[ "${gosx_cli_version##* }" == "$gosx_version" ]] || fail "gosx CLI does not match go.mod $gosx_version"
grep -Fq "GoSX ${gosx_version#v}" README.md || fail "README GoSX requirement does not match go.mod"
grep -Fq "m31labs.dev/gosx/cmd/gosx@$gosx_version" README.md || fail "README GoSX install command does not match go.mod"

# Application behavior must be authored in Go/GoSX. Ignore generated files
# through the repository's normal ignore rules. Reject tracked or new source.
authored_scripts="$(git ls-files --cached --others --exclude-standard -- '*.js' '*.jsx' '*.ts' '*.tsx')" ||
  fail "cannot inspect application source files with Git"
if [[ -n "$authored_scripts" ]]; then
  fail "application-authored JavaScript remains in the repository"
fi
if grep -R -n --include='*.gsx' '<script' app; then
  fail "a .gsx component contains a script escape hatch"
fi

rm -rf build dist
go run ./cmd/build-playground-wasm
test -s public/playground/runtime.wasm.br
go run ./cmd/build-authoring-wasm
while IFS= read -r source; do
  gosx check "$source"
done < <(find app -name '*.gsx' -type f | sort)

go mod verify
go test ./...
go vet ./...
gosx export .
gosx build --prod .
# GoSX 0.57.1 disables VCS stamping in its server build. Rebuild the same
# native target with real revision metadata for the deployment bundle.
go build -trimpath -buildvcs=true -o dist/server/app .
go version -m dist/server/app
# GoSX v0.65.0 `gosx size` pins canonical assetmeasure GoVersion == "1.26.0",
# which rejects binaries built with toolchain go1.26.4. Fall back to validating
# and summarizing dist/build.json until GoSX 0.66.0 relaxes the patch pin.
if ! gosx size --json dist; then
  echo "note: gosx size declined under $(go env GOVERSION); validating dist/build.json summary" >&2
  python3 -c 'import json; d=json.load(open("dist/build.json")); print("publicAssets:", len(d.get("publicAssets",{})), "runtimeScripts:", len(d.get("runtime",{}).get("scripts",{})))'
fi

test -x dist/run.sh
test -x dist/server/app
test -s dist/build.json

port="${VERIFY_PORT:-18080}"
base="http://127.0.0.1:${port}"
server_log="$(mktemp)"
page_body="$(mktemp)"
route_pages="$(mktemp -d)"
server_pid=""

cleanup() {
  if [[ -n "$server_pid" ]]; then
    kill "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
  rm -f "$server_log" "$page_body"
  rm -rf "$route_pages"
}
trap cleanup EXIT

PORT="$port" GOSX_ENV=production ./dist/run.sh >"$server_log" 2>&1 &
server_pid=$!
for _ in $(seq 1 60); do
  if curl --silent --fail "$base/healthz" >/dev/null; then
    break
  fi
  if ! kill -0 "$server_pid" 2>/dev/null; then
    cat "$server_log" >&2
    exit 1
  fi
  sleep 0.25
done
curl --silent --fail "$base/healthz" | grep -q '"ok":true'

routes=("/" "/playground" "/authoring")
routes+=("/changelog")
for source in content/docs/*.md; do
  routes+=("/docs/$(basename "$source" .md)")
done
for index in "${!routes[@]}"; do
  route="${routes[$index]}"
  route_page="$route_pages/$index.html"
  curl --silent --show-error --fail --output "$route_page" "$base$route"
  grep -Fq '<html data-gosx-document="true" lang="en"' "$route_page" ||
    fail "document language is missing from $route"
  grep -Fq 'gotreesitter</title>' "$route_page" ||
    fail "lowercase gotreesitter title brand is missing from $route"
  if grep -Fq 'GoTreeSitter Docs</title>' "$route_page"; then
    fail "legacy page title brand remains on $route"
  fi
  if grep -Eq 'fonts\.googleapis\.com|fonts\.gstatic\.com' "$route_page"; then
    fail "remote Google Fonts reference remains on $route"
  fi
  grep -Fq 'rel="canonical"' "$route_page" || fail "canonical metadata missing from $route"
  grep -Fq "href=\"https://gotreesitter.m31labs.dev$route\"" "$route_page" ||
    fail "canonical metadata does not match $route"
done

python3 - "$route_pages" <<'PY'
import pathlib
import re
import sys

# Require an alphabetic final domain label so Go module versions such as
# gotreesitter@v0.55.1 are not mistaken for email addresses.
email = re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}")
for path in pathlib.Path(sys.argv[1]).glob("*.html"):
    html = path.read_text()
    outside = re.sub(r"<!--email_off-->.*?<!--/email_off-->", "", html, flags=re.S)
    match = email.search(outside)
    if match:
        raise SystemExit(f"email-shaped text outside email_off markers in {path.name}: {match.group(0)}")
PY

while IFS= read -r href; do
  [[ -n "$href" ]] || continue
  curl --silent --show-error --fail --output /dev/null "$base$href" ||
    fail "internal link does not resolve: $href"
done < <(
  grep -rhoE 'href="/[^"]*"' "$route_pages" |
    sed -e 's/^href="//' -e 's/"$//' -e 's/&amp;/\&/g' -e 's/#.*$//' |
    sort -u
)

curl --silent --show-error --fail --output "$page_body" "$base/"
grep -Fq 'Read the code. Follow the tree.' "$page_body" || fail "landing route contract missing from /"
grep -Fq 'v0.59.0' "$page_body" || fail "v0.59.0 missing from /"
grep -Fq 'v1.0.0-rc.3' "$page_body" || fail "v1.0.0-rc.3 missing from /"
curl --silent --show-error --fail --output "$page_body" "$base/docs/performance"
grep -Fq '4.815' "$page_body" || fail "sealed v9 production ratio missing from /docs/performance"
external_scanners_html="$(curl --silent --show-error --fail "$base/docs/external-scanners")"
grep -Fq 'Certified checkpointed reuse for clean old trees.' <<<"$external_scanners_html" ||
  fail "Markdown clean-tree reuse contract missing from /docs/external-scanners"
grep -Fq 'Fallback (uncertified) for edited parses.' <<<"$external_scanners_html" ||
  fail "Markdown Inline fallback contract missing from /docs/external-scanners"
curl --silent --show-error --fail --output "$page_body" "$base/docs/performance"
grep -Fq '177,281' "$page_body" || fail "v0.55.1 single-byte edit result missing from /docs/performance"
grep -Fq 'GTS_ADMISSION_CANDIDATE=1' "$page_body" || fail "compact opt-in route missing from /docs/performance"
grep -Fq 'Certified core comparisons' "$page_body" || fail "certified benchmark scope missing from /docs/performance"
curl --silent --show-error --fail --output "$page_body" "$base/docs/parser-engines"
grep -Fq '206 of 206' "$page_body" || fail "206-of-206 certification status missing from /docs/parser-engines"
grep -Fq 'internal/ccore' "$page_body" || fail "universal internal/ccore status missing from /docs/parser-engines"
curl --silent --show-error --fail --output "$page_body" "$base/docs/v1-migration"
grep -Fq 'Grammar Format v1' "$page_body" || fail "Grammar Format v1 contract missing from /docs/v1-migration"
curl --silent --show-error --fail --output "$page_body" "$base/docs/distribution"
grep -Fq 'gotreesitter serve' "$page_body" || fail "serve protocol contract missing from /docs/distribution"
curl --silent --show-error --fail --output "$page_body" "$base/changelog"
grep -q 'History you can interrogate' "$page_body" || fail "changelog hero missing from /changelog"
grep -Fq "$gts_version" "$page_body" || fail "$gts_version missing from /changelog"
grep -Fq 'v0.59.0' "$page_body" || fail "v0.59.0 missing from /changelog"
grep -Fq 'v1.0.0-rc.3' "$page_body" || fail "v1.0.0-rc.3 missing from /changelog"
grep -q 'href="/changelog" aria-current="page"' "$page_body" || fail "active changelog navigation state is missing"

languages_html="$(curl --silent --show-error --fail "$base/docs/languages")"
lang_search_url="$(grep -oE '/_app/islands/LangSearch\.json\?v=[0-9a-f]{12}' <<<"$languages_html" | head -n 1)"
[[ -n "$lang_search_url" ]] || fail "cannot find content-versioned LangSearch island URL"
curl --silent --show-error --fail "$base$lang_search_url" | grep -q 'LangSearch'

# The server delivers a GoSX surface and immutable engine asset. It has no
# mutation endpoint, form submission, or route that can receive editor text.
curl --silent --show-error --fail --output "$page_body" "$base/playground"
grep -q 'data-gosx-engine="GotreesitterPlayground"' "$page_body" || fail "playground GoSX engine mount is missing"
grep -q 'data-gosx-main="true"' "$page_body" || fail "managed-navigation main boundary is missing"
grep -q 'data-gosx-navigation="true"' "$page_body" || fail "GoSX navigation runtime is missing"
grep -Fq 'v0.59.0' "$page_body" || fail "v0.59.0 missing from /playground"
grep -Fq 'v1.0.0-rc.3' "$page_body" || fail "v1.0.0-rc.3 missing from /playground"
if grep -Eq '<form|action="/playground|src="[^"]*playground\.js' "$page_body"; then
  fail "playground still exposes a server submission or bespoke JS path"
fi
wasm_url="$(grep -oE '/playground/runtime\.wasm\?v=[0-9a-f]{12}' "$page_body" | head -n 1)"
[[ -n "$wasm_url" ]] || fail "content-versioned playground WASM URL is missing"
curl --silent --show-error --fail --head "$base$wasm_url" | grep -Fqi 'content-type: application/wasm' || fail "playground engine is not served as application/wasm"

curl --silent --show-error --fail --head -H 'Accept-Encoding: br' "$base$wasm_url" |
  grep -Fqi 'content-encoding: br' || fail "playground engine Brotli transport is missing"

PLAYGROUND_BASE_URL="$base" go run ./cmd/verify-playground-browser

curl --silent --show-error --fail --output "$page_body" "$base/authoring"
grep -q 'data-gosx-engine="GotreesitterAuthoring"' "$page_body" || fail "authoring GoSX engine mount is missing"
grep -Fq 'v0.59.0' "$page_body" || fail "v0.59.0 missing from /authoring"
grep -Fq 'v1.0.0-rc.3' "$page_body" || fail "v1.0.0-rc.3 missing from /authoring"
authoring_wasm_url="$(grep -oE '/authoring/authoring\.wasm\?v=[0-9a-f]{12}' "$page_body" | head -n 1)"
[[ -n "$authoring_wasm_url" ]] || fail "content-versioned authoring WASM URL is missing"
curl --silent --show-error --fail --head "$base$authoring_wasm_url" |
  grep -Fqi 'content-type: application/wasm' || fail "authoring engine is not served as application/wasm"
authoring_worker_url="$(grep -oE '/authoring/authoring-worker\.js\?v=[0-9a-f]{12}' "$page_body" | head -n 1)"
[[ -n "$authoring_worker_url" ]] || fail "content-versioned authoring worker URL is missing"
curl --silent --show-error --fail --output /dev/null "$base$authoring_worker_url"
authoring_bases_url="$(grep -oE '/authoring/bases/index\.json\?v=[0-9a-f]{12}' "$page_body" | head -n 1)"
[[ -n "$authoring_bases_url" ]] || fail "content-versioned authoring base index URL is missing"
curl --silent --show-error --fail "$base$authoring_bases_url" | grep -Eq '"name"[[:space:]]*:[[:space:]]*"calc"' ||
  fail "authoring base index does not include calc"

if [[ "${RUN_BROWSER_PERF:-0}" == "1" ]]; then
  for route in / /docs/getting-started /docs/performance; do
    gosx perf --coverage --budget perf-budget.json --budget-profile docs "$base$route"
  done
  gosx perf --coverage --budget perf-budget.json --budget-profile playground "$base/playground"
fi

echo "production verification passed"
echo "verified GoSX $gosx_version with gotreesitter $gts_version"
