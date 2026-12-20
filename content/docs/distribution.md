---
title: CLI, Serve Protocol & Distribution
description: Use gotreesitter everywhere with zero C toolchain — Go single-language packages, the CLI and persistent serve worker, npm, Python wheels, Rust, browser WASM, WASI, Homebrew, Scoop, Nix, Docker, and GitHub Actions.
nav_group: Introduction
order: 3
---

`gotreesitter` compiles with `CGO_ENABLED=0` across every desktop, server, container, browser,
and WASI target Go supports. Starting in `v1.0.0-rc.3`, the same pure-Go parser ships through
native package managers, a persistent NDJSON stdio worker (`gotreesitter serve`), and bindings
for Node.js/TypeScript, Python, Rust, browser WebAssembly, and WASI.

Upstream reference:
[docs/distribution.md](https://github.com/odvcencio/gotreesitter/blob/main/docs/distribution.md)
and
[cmd/gotreesitter/serve-protocol.md](https://github.com/odvcencio/gotreesitter/blob/main/cmd/gotreesitter/serve-protocol.md).

## Distribution matrix

| Ecosystem / Runtime | Channel | Grammar set | Zero C toolchain |
| --- | --- | --- | --- |
| **Go (single language)** | `import "github.com/odvcencio/gotreesitter/grammars/<name>"` | 1 grammar (`Language()`, `HighlightQuery()`, `TagsQuery()`) | Yes |
| **Go (full catalog)** | `go get github.com/odvcencio/gotreesitter` | 206 grammars (202 with `-tags gotreesitter_no_copyleft`) | Yes |
| **CLI (Linux / macOS)** | `scripts/install.sh`, Homebrew (`gotreesitter.rb`), Nix (`flake.nix`) | 202 permissive grammars (`gotreesitter`, `grammargen`, `tsquery`) | Yes |
| **CLI (Windows)** | `scripts/install.ps1`, Scoop (`gotreesitter.json`) | 202 permissive grammars | Yes |
| **Containers / CI** | `Dockerfile` (`FROM scratch`), `.github/actions/setup-gotreesitter` | 202 permissive grammars | Yes |
| **Node.js / Bun / Deno** | `@m31labs/gotreesitter` (`npm/`, 6 platform optional deps) | 202 permissive grammars, works with `--ignore-scripts` | Yes |
| **Python (`pip` / `uvx`)** | `gotreesitter` (`python/`, 8 `py3-none-*` binary wheels) | 202 permissive grammars, zero CPython ABI coupling | Yes |
| **Rust** | `gotreesitter-cli` (`rust/`, `Client::serve` + `query_batch`) | 202 permissive grammars, zero `cc` C build time | Yes |
| **Browser / Edge JS** | `@m31labs/gotreesitter-wasm` (`wasm/npm/`, 3.7 MB gzipped) | External `.bin` blobs loaded on demand | Yes |
| **Sandboxed WASI hosts** | `gotreesitter_<ver>_wasip1_wasm.tar.gz` (`GOOS=wasip1 GOARCH=wasm`) | 202 permissive grammars (Wasmtime, Wazero, Chicory/JVM, Ruby, .NET) | Yes |

## Go: standalone packages vs full catalog

When your Go binary needs one or a few languages, import the standalone `grammars/<name>`
package directly instead of the aggregate `grammars` catalog. Because v1.0 registers each
grammar's scanner and tables lazily via `Register<Name>Support()`, a standalone `grammars/go`
binary drops from **8.71 MiB** to **4.46 MiB** (**-48.8%**) and links zero unrelated scanners
or copyleft grammars:

```golang
import (
	"github.com/odvcencio/gotreesitter"
	golang "github.com/odvcencio/gotreesitter/grammars/go"
)

lang := golang.Language()
hl, _ := gotreesitter.NewHighlighter(lang, golang.HighlightQuery()) // v1.0.0-rc.2+
tg, _ := gotreesitter.NewTagger(lang, golang.TagsQuery())           // v1.0.0-rc.3+
```

Calling only `Language()` adds **+0 bytes** for `HighlightQuery()` or `TagsQuery()` — Go's
linker dead-code-eliminates any unused query strings automatically.

For multi-language tools that need filename detection across all 206 languages, import
`github.com/odvcencio/gotreesitter/grammars` (or pass `-tags gotreesitter_no_copyleft` to ship
the 202 permissive-only grammars without `caddy`, `disassembly`, `jq`, and `nim`).

## The `gotreesitter` CLI

Install the pure-Go CLI (`gotreesitter`, `grammargen`, `tsquery`) via Go, shell/PowerShell
installers, Homebrew, Scoop, Nix, Docker, or GitHub Actions:

```sh
# Go toolchain (latest published RC; v1.0.0-rc.3 is prepared on main, or use @main)
go install github.com/odvcencio/gotreesitter/cmd/gotreesitter@v1.0.0-rc.2

# Linux / macOS one-line installer (verifies SHA256SUMS)
curl -fsSL https://raw.githubusercontent.com/odvcencio/gotreesitter/main/scripts/install.sh | sh

# Nix flake (offline build, zero network during derivation)
nix run github:odvcencio/gotreesitter -- outline main.go

# Distroless scratch container
docker build -t gotreesitter .
docker run --rm -i gotreesitter parse -l go - < main.go
```

On Windows PowerShell (verifies `SHA256SUMS`):

```powershell
irm https://raw.githubusercontent.com/odvcencio/gotreesitter/main/scripts/install.ps1 | iex
```

In GitHub Actions:

```yaml
- uses: odvcencio/gotreesitter/.github/actions/setup-gotreesitter@v1
```

### Key CLI commands and flags (v1.0.0-rc.3)

- **`parse`**: Parse a file or stdin (`-l go`, `-blob ./custom.bin`, `-sexpr`, `-json`).
- **`query`**: Run `.scm` queries against files or run **`query -batch`** (reads JSON strings
  from stdin and writes one JSON result per document in input order, reusing one compiled
  parser and query across every document via
  [batch query protocol v1](https://github.com/odvcencio/gotreesitter/blob/main/npm/batch-protocol.md)).
- **`grep`**: Structural AST search and rewrite across files or **recursively across
  directories** (automatically skipping `.git`, `node_modules`, `vendor`, and binary files),
  with `-json` NDJSON match streaming, `-blob <path>` for custom grammars, and pre-write
  re-parse validation on rewrites.
- **`highlight` / `tags` / `outline`**: Emit syntax highlight ranges, symbol tags, or file
  outlines; all commands report early parse stops as non-zero failures instead of emitting
  partial results.
- **`cmd/tsquery`**: Generate typed Go query wrappers from `.scm` files, now supporting custom
  out-of-tree grammars via **`-blob <path>`** (validates against a compiled `.bin` blob) and
  **`-no-validate`** (explicitly skips grammar validation when no blob is on disk). Pass
  exactly one of `-lang`, `-blob`, or `-no-validate`.

## Persistent `gotreesitter serve` worker (NDJSON protocol v1)

For editors, linters, language servers, and non-Go runtimes, spawning a new CLI process per
file pays process-startup and blob-decode overhead on every call. `gotreesitter serve` starts a
single long-lived NDJSON stdio worker that lazily caches decoded grammars, parsers, compiled
queries, and open incremental syntax trees:

```sh
gotreesitter serve
```

Each request is one JSON line on stdin (`{"id": 1, "method": "...", "params": {...}}`), and
each response is one JSON line on stdout (`{"id": 1, "ok": true, "result": ...}`):

| Method | Purpose |
| --- | --- |
| `ping` | Health check and protocol version handshake (`"protocol": 1`). |
| `languages` | List built-in and dynamically loaded grammar names. |
| `load_blob` | Load a custom compiled `.bin` grammar blob by path under a custom language name. |
| `open` | Parse and pin an incremental document under a caller-chosen `doc_id`. |
| `edit` | Apply a byte/point `InputEdit` and incrementally reparse `doc_id` in place. |
| `query_document` | Execute an `.scm` query against an already-open `doc_id` without re-parsing. |
| `close` | Release the tree and free `doc_id`. |
| `parse` | One-shot parse (S-expression or structured CST) with built-in or `-blob` grammar. |
| `query` | One-shot or multi-document batch query sharing a cached compiled query. |
| `grep` | Structural pattern match or rewrite on source text. |
| `highlight` / `tags` / `outline` | Highlight spans, symbol definitions/references, or hierarchical outlines. |
| `shutdown` | Cleanly release cached resources and exit `0`. |

Because the protocol is plain newline-delimited JSON over stdin/stdout, writing a native client
in Ruby, Elixir (`Port`), PHP, Java/Kotlin, C#/.NET, Neovim Lua, or Emacs takes roughly 100
lines of standard-library code with zero FFI or C ABI coupling.

## Polyglot SDKs

### Node.js / TypeScript (`@m31labs/gotreesitter`)

Under `npm/`, `@m31labs/gotreesitter` bundles 6 platform-specific optional dependency packages
(`linux-x64`, `linux-arm64`, `darwin-x64`, `darwin-arm64`, `win32-x64`, `win32-arm64`) — no
postinstall scripts, works with `--ignore-scripts`, and exposes both ESM and CJS entrypoints
with full TypeScript declarations:

```ts
import { Client } from '@m31labs/gotreesitter';

const client = new Client();
try {
  await client.open({ doc_id: 'main', language: 'go', source: 'package main\nfunc main() {}\n' });
  const matches = await client.queryDocument({
    doc_id: 'main',
    query: '(function_declaration name: (identifier) @fn)',
  });
  console.log(matches);
} finally {
  await client.close();
}
```

### Python (`gotreesitter`)

Under `python/`, `pack_wheels.py` builds 8 platform-tagged `py3-none-*` binary wheels
(Linux `x86_64`/`aarch64` `manylinux` + `musllinux`, macOS `x86_64`/`arm64`, Windows
`amd64`/`arm64`) with zero CPython C-API version coupling. The Python package provides both
one-shot helpers and a persistent `Client` context manager over `gotreesitter serve`:

```python
from gotreesitter import Client

with Client() as client:
    client.open(doc_id="app", language="python", source="def greet(name):\n    return name\n")
    res = client.query_document(doc_id="app", query="(function_definition name: (identifier) @fn)")
    print(res)
```

### Rust (`gotreesitter-cli`)

Under `rust/`, the `gotreesitter-cli` crate wraps the static binary with zero `cc` C build time
and ships both one-shot calls (`Client::from_env()`) and a persistent `Client::serve()`
`Session` supporting `open`, `edit`, `query_document`, `parse`, `query`, `grep`, `highlight`,
`tags`, `outline`, and `load_blob`:

```rust
use gotreesitter_cli::{Client, OpenParams, QueryDocParams};

let client = Client::from_env();
let mut session = client.serve()?;
session.open(&OpenParams::new("main", "rust", "fn main() {}"))?;
let res = session.query_document(&QueryDocParams::new("main", "(function_item name: (identifier) @fn)"))?;
session.shutdown()?;
```

## Browser WebAssembly and WASI

### Browser / Edge ESM (`@m31labs/gotreesitter-wasm`)

Under `wasm/npm/`, `@m31labs/gotreesitter-wasm` packages the prebuilt `grammar_blobs_external`
WebAssembly runtime (**~3.7 MB gzipped**) together with its matching `wasm_exec.js` shim and
typed ESM/TypeScript helpers (`init`, `loadLanguage`, `parse`, `query`, `highlight`, `tags`),
plus an optional `@m31labs/gotreesitter-grammars` package shipping `.bin` blobs for on-demand
fetching. With **GTSV3** blobs (`#2119`, **7.57 MiB** total, **-51.5%** vs legacy gob), lazy
grammar downloads are roughly half their former size. For size-constrained targets, `v1.0.0-rc.1`
also restored TinyGo `-scheduler=none` compatibility (**819 KiB** uncompressed WASM build,
[#1919](https://github.com/odvcencio/gotreesitter/pull/1919)).

### Sandboxed WASI (`wasip1/wasm`)

Every release built by `scripts/pack_release_assets.mjs` emits
`gotreesitter_<ver>_wasip1_wasm.tar.gz` — the full 202-grammar CLI compiled to
`GOOS=wasip1 GOARCH=wasm`. Run it inside Wasmtime, Wazero, Chicory (JVM), or any WASI host
where spawning native child processes is restricted:

```sh
wasmtime run gotreesitter.wasm -- parse -l go - < main.go
```

## Next steps

- [Getting Started](/docs/getting-started) — parse and walk trees directly in Go.
- [Queries](/docs/queries) — S-expression query syntax and `cmd/tsquery` codegen.
- [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) — moving from `v0.59.0` to `v1.0`.
