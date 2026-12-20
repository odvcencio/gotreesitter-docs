---
title: Introduction
description: gotreesitter is a pure-Go tree-sitter runtime with universal internal/ccore, 206 built-in grammars, standalone single-language packages, and polyglot distribution.
nav_group: Introduction
order: 1
---

gotreesitter is a pure-Go runtime for [tree-sitter](https://tree-sitter.github.io/). It reads
tree-sitter grammar tables and parses source into syntax trees, with incremental parsing,
queries, syntax highlighting, code navigation, language injection, and a persistent CLI worker
for non-Go runtimes — all with zero CGo and zero third-party runtime dependencies.

## What it is

The parser, lexer, incremental engine, arena allocator, query engine, tree cursor, and all 118
bundled external scanners are Go code. In `v1.0.0-rc.1`–`rc.3`, the legacy Go parser engine has
been deleted (-268k LOC): all **206 of 206** built-in grammars, custom `LoadLanguage` and
`grammargen` grammars, unregistered external scanners, and caller `TokenSource` streams parse
universally through `internal/ccore`, a C-faithful pure-Go port of tree-sitter's runtime behind
a 12-file generated root facade.

The runtime reads tree-sitter parse tables. `ts2go` extracts tables from upstream `parser.c`
files (`178` grammars), `grammargen` (`internal/tablebuild`) compiles `28` repository-owned
grammars from canonical in-repo definitions (including Go, Python, Swift, YAML, Regex,
JavaScript, TypeScript, and TSX), and `grammars` ships 206 generated Grammar Format v1 **GTSV3**
blobs (**7.57 MiB**, **-51.5%** vs legacy gob). The current
[README](https://github.com/odvcencio/gotreesitter/blob/main/README.md) describes the runtime,
registry, and release status (`v0.59.0` stable, `v1.0.0-rc.3` prerelease prepared on `main`).

## What you can build

- **Parse with standalone or catalog grammars.** Import a single language via
  `github.com/odvcencio/gotreesitter/grammars/<name>` — exporting `Language()`,
  `HighlightQuery()` (v1.0.0-rc.2), and `TagsQuery()` (v1.0.0-rc.3) with lazy support
  registration (**4.46 MiB** standalone Go binary, **-48.8%**) — or import the full 206-language
  `grammars` registry with filename, alias, and shebang detection.
- **Reuse unchanged syntax after edits.** All **206 of 206** built-in grammars are certified on
  `internal/ccore` for fresh parsing, error recovery, clean incremental reuse, included ranges,
  and error-tree incremental reuse (`Fresh`, `Recover`, `Incr`, `Ranges`, `ErrReuse`), with
  **118/118** bound external scanners and the [`overlay`](https://github.com/odvcencio/gotreesitter/blob/main/overlay/README.md)
  package for incremental editor buffers.
- **Query, highlight, tag, and outline at native speed.** Unified `internal/query`
  (**4.04×** geomean speedup) and zero-`*Node`-header `ccore.NodeReader` fast paths across
  `Query`, `Highlighter`, `Tagger.TagTree`, and `Outliner.OutlineTree` (higher-level syntax-fact,
  understanding, and import extractors moved to Canopy in `#2109`).
- **Run outside Go with zero C toolchain.** `gotreesitter serve` (NDJSON stdio protocol v1),
  batch queries, recursive structural `grep`, and packaged SDKs for Node/TypeScript, Python
  wheels, Rust, browser WebAssembly (`@m31labs/gotreesitter-wasm` and 819 KiB TinyGo builds),
  and WASI (`wasip1/wasm`). See [CLI, Serve Protocol & Distribution](/docs/distribution).

See [Parser Engines](/docs/parser-engines) for the universal `internal/ccore` capability matrix
and [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) for upgrade notes from
`v0.59.0`.

## Measured control input

Upstream measured the exact v0.55.1 source, commit
[92db945f](https://github.com/odvcencio/gotreesitter/commit/92db945f28de67be51de8235c9cd4e25a900f648),
on 2026-09-27 at gts-bench-1: C3-standard-8, Xeon Platinum 8481C, four cores with SMT off,
Ubuntu 24.04, Go 1.26.4, pinned to CPU 2. The medians used 20 shuffled seeds, one process per
seed, GOMAXPROCS=1, -benchtime=750ms, and -benchmem. Upstream's
[benchmark receipt](https://github.com/odvcencio/gotreesitter/blob/8ef769e7b7ce258fae1d43bb609e2db66911d2db/BENCH.md#primary-trio-baseline)
and [PR #1355](https://github.com/odvcencio/gotreesitter/pull/1355) give the method.

| Benchmark | Median | Allocations/op |
|---|---:|---:|
| Full parse | 8,686,195 ns/op | 8 |
| Single-byte edit | 177,281 ns/op | 5 |
| No-edit reparse | 8.318 ns/op | 0 |

The allocation counts are from the v0.55.1
[CHANGELOG measurement scope](https://github.com/odvcencio/gotreesitter/blob/v0.55.1/CHANGELOG.md#measurement-scope).
The workload is a generated 500-function Go file that never forks. Treat it as a control, not
typical code.

## Parity has a measured scope

On `internal/ccore`, the recovery parity board ratchets node-for-node agreement at **79 of 79**
cases (and **79 of 79** `HasError` agreement) against the pinned C reference runtime in CI
(`TestParityRecoveryBoard`, up from the historical 2026-09-19 legacy board result of 39 of 79
against C 0.25.1). All 118 external scanners pass 200,000-call `scandiff` differential checks
against C. Other parity areas have separate boards and results; see
[Recovery and Correctness](/docs/recovery-and-correctness) for the board dates, methods, and
known gaps.

The CGo parity harness uses C as a test oracle; it is not linked into the runtime. See
[Contributing](/docs/contributing) for the separate harness and its requirements.

## v1.0 release status and speed targets

`v1.0.0-rc.1` through `v1.0.0-rc.3` complete the universal-engine architecture, delete the
legacy engine, certify 206/206 grammars across `Fresh`, `Recover`, `Incr`, and `Ranges`, and
retire all W5 `typescript/1MB` editor-latency exemptions. The
[v1 design](https://github.com/odvcencio/gotreesitter/blob/main/docs/v1-design.md) defines the
release-blocking D13 speed targets (engine-floor median <= 3× C across all 206 grammars with no
file > 5×; top-50 median <= 2.5× C with no language > 4× and p99 edit <= 20 ms at 137 KiB) and
top-20 stretch targets (full parse <= 2× C, edit <= C). See [The Road to v1](/docs/v1) and
[v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration).

## A quick look

```go title=main.go
package main

import (
	"fmt"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	src := []byte(`package main

func main() {
	println("hello, world")
}
`)

	lang := grammars.GoLanguage()
	tree, err := gts.NewParser(lang).Parse(src)
	if err != nil {
		panic(err)
	}

	fmt.Println(tree.RootNode().SExpr(lang))
}
```

```text
(source_file (package_clause (package_identifier)) (function_declaration (identifier) (parameter_list) (block (statement_list (expression_statement (call_expression (identifier) (argument_list (interpreted_string_literal (interpreted_string_literal_content)))))))))
```

> [!TIP] Next
> Continue to [Getting Started](/docs/getting-started) for short steps you can run in your own
> module.
