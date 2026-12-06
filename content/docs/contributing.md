---
title: Contributing
description: Dev setup, the test suite, the C-oracle parity harness, the perf-scan harness, and the gates a PR has to pass.
nav_group: Project
order: 2
---

## Dev setup

The root module (`github.com/odvcencio/gotreesitter`) is pure Go: no cgo, no C toolchain. `go.mod`
pins a minimum of **Go 1.22**. The parity/oracle work lives in a second module, `cgo_harness`,
kept separate specifically so the root module's own dependency metadata stays cgo-free. Its
`go.mod` requires **Go 1.25** and links the real C tree-sitter runtime, so building it needs a C
toolchain. `cgo_harness/go.mod` points back at your checkout with
`replace github.com/odvcencio/gotreesitter => ..`, so a harness run always tests your local
changes.

This repo's own docs prefix `go run`/`go test` commands with `GOWORK=off`. Do the same, especially
when you move between the root module and `cgo_harness` — it keeps module resolution pinned to
the `replace` directives here instead of drifting if you have an ambient Go workspace elsewhere.

## Running the tests

Choose the package and test pattern that cover your change. For an engine or compiler
regression, replace `TestName` below with the actual test name and run it in Docker:

```sh
bash cgo_harness/docker/run_parity_in_docker.sh -- \
  "cd /workspace && GOWORK=off go test ./grammargen -run '^TestName$' -count=1"
```

Use CI or the Docker runners for broader correctness and race coverage. Keep each diagnostic
run to one language or grammar, and check correctness before performance.

## The oracle: C parity harness

`cgo_harness` exists to answer one question: does gotreesitter produce the same tree as the real
C tree-sitter runtime? That differential comparison — "use differential testing against the C
runtime as the primary oracle," in the harness's own framework doc — is the project's core
correctness discipline. For error recovery specifically, the check goes deeper than tree diffing:
gotreesitter's recovery port is verified decision-by-decision against `parser.c`'s own recovery
functions (see [Architecture](/docs/architecture)), not just compared on final output.

Parity tests live behind the `treesitter_c_parity` build tag. For local work, run one grammar at a
time in an isolated container rather than a broad sweep:

```sh
bash cgo_harness/docker/run_single_grammar_parity.sh typescript
```

`GTS_PARITY_MODE=smoke|top50|exhaustive` scales the corpus — `smoke` is the small, CI-sized
default. The grammargen compiler currently targets eight high-value languages for its own
validation (css, javascript, typescript, tsx, c, c_sharp, cobol, fortran): it checks
grammargen-generated tables against real corpus and against the C oracle. Use the focused runner
for that, one language per container:

```sh
bash cgo_harness/docker/run_grammargen_focus_targets.sh --mode real-corpus --langs typescript
bash cgo_harness/docker/run_grammargen_focus_targets.sh --mode cgo --langs typescript
```

## The perf-scan harness

`cgo_harness/zz_perf_scan_test.go` (tags `treesitter_c_parity treesitter_c_perfscan`, gated by
`GTS_PERF_SCAN=1`) times gotreesitter against C tree-sitter per real-corpus file, per axis
(`full`, `noedit`, and an opt-in `edit` axis). It buckets every language into a verdict — `<=1.2x`,
`<=2x`, `>2x`, or `cliff>10x` — so a single pathological file cannot hide behind a healthy average:

```sh
GOMAXPROCS=1 bash cgo_harness/docker/run_parity_in_docker.sh \
  --memory 4g --cpus 1 --gomemlimit 3GiB -- \
  "cd /workspace/cgo_harness && GOWORK=off GTS_PERF_SCAN=1 GTS_PERF_SCAN_LANGS=go \
    go test . -tags 'treesitter_c_parity treesitter_c_perfscan' \
    -run '^TestPerfScanSweep$' -v -count=1 -timeout 20m"
```

Results land in `perf_scan/out/<run>/scoreboard.{json,md}` — see [Performance](/docs/performance)
for what the verdict buckets and budgets mean. For before-and-after comparisons, use `scripts/run_randomized_benchmarks.sh`. It covers
`BenchmarkGoParseFullDFA`, `BenchmarkGoParseIncrementalSingleByteEditDFA`, and
`BenchmarkGoParseIncrementalNoEditDFA` with 20 shuffle seeds, one process per seed,
`GOMAXPROCS=1`, `-count=1`, `-benchtime=750ms`, and `-benchmem`. Check deterministic work and
reuse counters first, then compare timing with `benchstat`. Keep raw output outside version
control.

## Adding or updating a grammar

To add one of the 206 grammars embedded in this repo:

1. Add the grammar's repo to `grammars/languages.manifest`.
2. Refresh pinned refs: `go run ./cmd/grammar_updater -lock grammars/languages.lock -write -report grammars/grammar_updates.json`.
3. Generate tables: `go run ./cmd/ts2go -manifest grammars/languages.manifest -outdir ./grammars -package grammars -compact=true`.
4. Add smoke samples to `cmd/parity_report/main.go` and `grammars/parse_support_test.go`.
5. Verify the changed grammar with `bash cgo_harness/docker/run_single_grammar_parity.sh <grammar>` and a focused Docker regression.

If the update touches `src/scanner.c` or the grammar's external-token list, treat it as scanner
work and update the matching hand-written Go scanner before regenerating blobs — see
[External Scanners](/docs/external-scanners). A JSON-only change with unchanged externals does
not need that extra step; regenerate the blob the normal way for however that grammar is built
(`ts2go` for most of the 206, `grammargen` for a growing subset).

To add a language from your own module without forking gotreesitter at all — the more common case
for a downstream consumer — see [Authoring Languages](/docs/authoring-languages) instead. The
path there is `grammargen.ImportGrammarJSON` → `grammargen.GenerateLanguageAndBlob` →
`grammars.Register`/`RegisterExtension`.

## Gates in v1.0

The [CI workflow](https://github.com/odvcencio/gotreesitter/blob/main/.github/workflows/ci.yml)
splits checks into a light PR tier and a heavy nightly/release tier (`ci [tier: heavy]`),
selecting compile, layout/policy guards, package tests, grammar dashboard
(`cmd/grammardashboard -check`), counter ledger (`perfcounterledger -stale`), `ccore-equality-cgo`
against pinned C tree-sitter `0.27.1`, recovery board (79/79 ratchet), and performance jobs
according to event and path rules.

Core engine changes under `internal/ccore` and root adapters also run:

- `go run ./cmd/v1guard -base <base>` — blocks language-name switches and unapproved environment
  reads in engine packages (D6).
- `go run ./cmd/v1layout -base <base>` — enforces the 16-file root facade budget, API snapshots,
  and build-tag coverage (D9).
- `go run ./cmd/citestplan -stale-run-names` — confirms every test package has a declared CI
  lane.
- `bash cgo_harness/docker/run_parity_in_docker.sh --label ccore-json -- "bash /workspace/cgo_harness/docker/ccore_equality.sh json"`
  — compares parse traces, visible-tree digests, subtree-record hashes, and incremental chains
  against pinned C `0.27.1`.

Use the [contributing guide](https://github.com/odvcencio/gotreesitter/blob/main/CONTRIBUTING.md)
for focused commands and safe local Docker runners, and [AGENTS.md](https://github.com/odvcencio/gotreesitter/blob/main/AGENTS.md)
for day-to-day workflow rules (Docker isolation, one language at a time, signed commits,
correctness and deterministic counters before timing, and keeping raw evidence out of git).

## Contributors

This list comes from GitHub's
[contributors page](https://github.com/odvcencio/gotreesitter/graphs/contributors), queried on
2026-09-27 and cross-checked against commit author names in the gotreesitter history. It lists
outside accounts with commits; the repository owner and accounts GitHub marks as bots are omitted.

- [Adrian Liechti](https://github.com/adrianliechti)
- [Alexander Trakhimenok](https://github.com/trakhimenok)
- [bz00qa](https://github.com/bz00qa)
- [Denis V](https://github.com/denisvmedia)
- [Fraser Isbester](https://github.com/Fraser-Isbester)
- [Gomez](https://github.com/frozen425)
- [Harsh Kapse](https://github.com/HarshK97)
- [Lars Lehtonen](https://github.com/alrs)
- [Qiang Li](https://github.com/qiangli)
- [Rasmus Ros](https://github.com/rasros)
- [Richard Wooding](https://github.com/richardwooding)
- [Ryan Snodgrass](https://github.com/rsnodgrass)
- [ShiroKSH](https://github.com/ShiroKSH)
- [sortA](https://github.com/sortA0329)
- [Tamás Gulácsi](https://github.com/tgulacsi)
- [Tomás Senart](https://github.com/tsenart)
- [Vladimir Dergachev](https://github.com/vdergachev)

The v0.55.1 [release notes](https://github.com/odvcencio/gotreesitter/blob/v0.55.1/CHANGELOG.md#publication-exception)
say the Python regression and false C errors addressed by that patch were reported in
[issue #454](https://github.com/odvcencio/gotreesitter/issues/454) by
[@cognociente](https://github.com/cognociente).
