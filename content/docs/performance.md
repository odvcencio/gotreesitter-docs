---
title: Performance
description: Dated gotreesitter benchmark results, their scope, and v1 speed targets.
nav_group: Internals
order: 2
---

## Certified core comparisons

These runs measure the ordinary API on `internal/ccore` — the universal engine in `v1.0.0-rc.1`–`rc.3`
(and default across all 206 built-in grammars since `v0.59.0`) — at the commits named in each
linked receipt. See [Parser Engines and Universal ccore](/docs/parser-engines) for the full
206-grammar capability breakdown and fail-closed fallback rules.

The ratio is gotreesitter time divided by the time of pinned C called through its
official Go binding (CGo), which is what a Go program would use instead of
gotreesitter. A value below 1 means gotreesitter took less time than the binding.
It does not mean that gotreesitter is faster than C: the binding calls back into
Go for every C allocation, so a C program does the same work in less time. These
runs did not time plain C.
[Compare gotreesitter, the CGo binding and plain C](https://github.com/odvcencio/gotreesitter/blob/main/docs/benchmarks.md#compare-gotreesitter-the-cgo-binding-and-plain-c)
gives the command that times all three.

These paired runs use 20 explicitly shuffled seeds and compare the same input and
operation. Fresh fixtures are about 2 KiB. The CSS and TOML rows name what each
edit typed into a 137 KiB file. No code read the tree between the parse and the
edit. An editor that runs queries on each tree waits longer than these rows say,
because gotreesitter then also updates the nodes that the queries returned.

The CSS and TOML runs are from commit `cb594f399` (18 November 2026). Since
30 November 2026, gotreesitter also reuses trees that contain syntax errors in both
grammars ([#1881](https://github.com/odvcencio/gotreesitter/pull/1881),
[#1902](https://github.com/odvcencio/gotreesitter/pull/1902)). No published run
measures these keystrokes on newer code.

| Grammar | Operation | Go / CGo |
| --- | --- | ---: |
| JSON | Fresh parse, 2,026 bytes | 0.43× |
| Python | Fresh parse, 2,045 bytes | 0.44× |
| Kotlin | Fresh parse, 2,051 bytes | 0.38× |
| Diff | Fresh parse, 1,935 bytes | 0.30× |
| CSS | Edit: letter, newline, `//` | 0.79× |
| CSS | Edit: space, `(` | 8.8–9.0× |
| TOML | Edit: letter, newline | 0.69× |
| TOML | Edit: space, `(`, `//` | 2.3–2.7× |

[JSON, Python, and Diff runs](https://github.com/odvcencio/gotreesitter/releases/download/evidence/ccore-vs-c-fresh-f3e39124-2b4f6885.tar.gz),
[Kotlin runs](https://github.com/odvcencio/gotreesitter/releases/download/evidence/kotlin-direct-go-c-7576cb43.tar.gz),
[CSS runs](https://github.com/odvcencio/gotreesitter/releases/download/evidence/cognociente-css-go-c-timing-cb594f399.tar.gz),
[TOML runs](https://github.com/odvcencio/gotreesitter/releases/download/evidence/cognociente-toml-go-c-timing-cb594f399.tar.gz).

### v1.0.0-rc.1 – rc.3 consumer, binary-size, and query wins

Building on `v0.59.0`'s core and query passes, the `v1.0.0-rc.1`–`rc.3` wave delivered measured
improvements in tree-consumer latency, binary footprint, WASM size, and batch query throughput:

- **Zero-`*Node`-header consumer fast paths (`ccore.NodeReader`)**: Walking `internal/ccore`
  trees directly without interning public `*Node` headers cut geomean latency across `facts`,
  `understanding`, `imports`, `tagger`, and `outliner` by **45%**, and cut `FactProgramGo` by
  **78%** ([#1936](https://github.com/odvcencio/gotreesitter/pull/1936)). (`FactProgram`,
  `understanding`, and `imports` have since moved to Canopy in
  [#2109](https://github.com/odvcencio/gotreesitter/pull/2109); `Query`, `Highlighter`,
  `Tagger.TagTree`, and `Outliner.OutlineTree` continue to use `ccore.NodeReader`.)
- **GTSV3 shipped grammar blobs**: Repacking all 206 shipped blobs (plus
  `grammars/lean/lean.bin`) into the structured **GTSV3** format (`GTSV3\x00\x00\x01`) shrank
  total blob size to **7.57 MiB / 7,932,970 B** (**-51.5%** vs legacy gob,
  [#2119](https://github.com/odvcencio/gotreesitter/pull/2119)).
- **Standalone binary footprint (`Register<Name>Support()`)**: Moving runtime support for all
  196 scanner/table-bearing grammars out of eager `init()` hooks into `sync.Once`-guarded
  per-grammar helpers cut a standalone `grammars/go` binary from **8.71 MiB** to **4.46 MiB**
  (**-48.8%**) with **+0 bytes** of overhead from unused `HighlightQuery()` / `TagsQuery()`
  exports ([#1939](https://github.com/odvcencio/gotreesitter/pull/1939),
  [#1947](https://github.com/odvcencio/gotreesitter/pull/1947),
  [#1956](https://github.com/odvcencio/gotreesitter/pull/1956)).
- **TinyGo WASM & zero W5 exemptions**: Avoiding goroutines and timers under TinyGo
  `-scheduler=none` restored an **819 KiB** uncompressed WASM build
  ([#1919](https://github.com/odvcencio/gotreesitter/pull/1919)), while all **6** remaining W5
  `typescript/1MB` editor-latency work exemptions were retired
  ([#1940](https://github.com/odvcencio/gotreesitter/pull/1940)).
- **First-query setup, batching, and Racket allocation budget (`v1.0.0-rc.3`)**: First-query
  setup batches grammar hashing and reuses storage for equivalent parser states; `gotreesitter
  query -batch` and `gotreesitter serve` amortize parser and query setup across documents; and
  the Racket external scanner compares here-string terminators without allocating whole lines
  ([#1949](https://github.com/odvcencio/gotreesitter/pull/1949),
  [#1953](https://github.com/odvcencio/gotreesitter/pull/1953)).
- **Cold first-use highlighting, post-edit keystrokes, scanners, and small trees (`v1.0.0-rc.4`)**:
  Cold first-use highlighting runs **2.8×–8.7×** faster across the 10 languages measured on
  `GOMAXPROCS=1` (Swift **456 ms → 54 ms**, peak RSS **124 MB → 66 MB**; C# **219 → 25 ms**;
  TypeScript **56 → 10.5 ms**; Rust **52 → 9.7 ms**; Bash **45 → 13.2 ms**; Go **13.9 → 4.9 ms**)
  ([#2131](https://github.com/odvcencio/gotreesitter/issues/2131),
  [#2139](https://github.com/odvcencio/gotreesitter/pull/2139)). Single-walk query cursor and
  on-demand node refresh cut post-edit highlighting **3.0×–4.6×** (140 KB Go keystroke
  **20 ms / 37,481 allocs → 4.5 ms / 546 allocs**; 32 KB Elixir `Tree.Edit` **0.55 → 0.01 ms**)
  ([#2136](https://github.com/odvcencio/gotreesitter/pull/2136)), external scanners eliminate
  per-call allocations (8 KB HTML/Bash **12,215/5,479 → 14/11**, **-26% to -36%** parse time)
  ([#2138](https://github.com/odvcencio/gotreesitter/pull/2138)), and `HighlightTreeRange`
  highlights an 8 KB slice of a 177 KB Go file in **0.4 ms** vs **9 ms** while smaller pages cut
  1 KB Go trees from **328 KB** to **110 KB** and position lookups in 100k-item lists from
  **28 ms** to **2 µs** (0 allocs) ([#2141](https://github.com/odvcencio/gotreesitter/pull/2141)).

### v0.59.0 core, query, and Swift throughput passes

Across v0.59.0, four `internal/ccore` optimization passes, public `internal/query`
routing, and Swift 0.7.4 certification delivered measured improvements on
randomized 20-seed `benchstat` and corpus runs:

- **Core parse & edit passes**: Go full-parse latency dropped by **16.13%**
  ([#1860](https://github.com/odvcencio/gotreesitter/pull/1860)), **13.79%**
  ([#1906](https://github.com/odvcencio/gotreesitter/pull/1906)), and **29.23%**
  ([#1907](https://github.com/odvcencio/gotreesitter/pull/1907)); single-byte
  incremental edit latency dropped by **27.27%**
  ([#1906](https://github.com/odvcencio/gotreesitter/pull/1906)) and **7.18%**
  ([#1907](https://github.com/odvcencio/gotreesitter/pull/1907)).
- **Public queries and highlighting (`internal/query`)**: Routing `Query`,
  `QueryCursor`, and `Highlighter` through `internal/query` cut query latency by
  **4.04×** geomean and `Highlight` allocations by **6,145×** (`92,172` → `15`,
  [#1863](https://github.com/odvcencio/gotreesitter/pull/1863),
  [benchmark archive](https://github.com/odvcencio/gotreesitter/releases/download/evidence/query-public-routing-bench-e1e99b870.tar.gz)).
- **Swift 0.7.4 on `ccore`**: Parsing the 27 KB `SplitArgumentTests.swift`
  dropped from **4.95 s** (`HasError=true`) on v0.58.0 to **3.7 ms**
  (`HasError=false`), and an ~824-file Swift repository dropped from **6m 00s**
  to **1.09 s** ([#1859](https://github.com/odvcencio/gotreesitter/pull/1859),
  [#1877](https://github.com/odvcencio/gotreesitter/pull/1877),
  [#1915](https://github.com/odvcencio/gotreesitter/issues/1915)).

A replay of reported end-of-file edits for Diff and Make also checked visible
trees and parent links. All cases in that replay matched C's visible output.
Some unfinished inputs still produced syntax errors in both parsers.
[Cognociente’s report](https://github.com/odvcencio/gotreesitter/issues/454#issuecomment-6878214215),
[end-of-file replay](https://github.com/odvcencio/gotreesitter/releases/download/evidence/cognociente-diff-make-eof-ca30c275.tar.gz).

## v0.55.1 control on a quiet host

That release uses the legacy engine by default. The historical switch
`GTS_ADMISSION_CANDIDATE=1` opts into its separate compact route.

Upstream measured the exact v0.55.1 source, commit
[92db945f](https://github.com/odvcencio/gotreesitter/commit/92db945f28de67be51de8235c9cd4e25a900f648),
on 2026-09-27. The medians below are from gts-bench-1: C3-standard-8, Xeon
Platinum 8481C, four cores with SMT off, Ubuntu 24.04, and Go 1.26.4. The input
is a generated Go file with 500 functions that never forks. It is a control,
not a typical source file. The
[upstream BENCH.md receipt](https://github.com/odvcencio/gotreesitter/blob/8ef769e7b7ce258fae1d43bb609e2db66911d2db/BENCH.md#primary-trio-baseline)
and [PR #1355](https://github.com/odvcencio/gotreesitter/pull/1355) describe the measurement.

| Benchmark | Median | Allocations/op |
|---|---:|---:|
| Full parse | 8,686,195 ns/op | 8 |
| Single-byte edit | 177,281 ns/op | 5 |
| No-edit reparse | 8.318 ns/op | 0 |

The allocation counts come from the v0.55.1
[CHANGELOG measurement scope](https://github.com/odvcencio/gotreesitter/blob/v0.55.1/CHANGELOG.md#measurement-scope).
The host was pinned to CPU 2. Upstream used 20 shuffled seeds, one process per
seed, GOMAXPROCS=1, -benchtime=750ms, and -benchmem.

To run the same control on gotreesitter main, upstream used this command and
[benchmark script](https://github.com/odvcencio/gotreesitter/blob/8ef769e7b7ce258fae1d43bb609e2db66911d2db/scripts/bench_baseline.sh):

```sh
GOMAXPROCS=1 GOWORK=off taskset -c 2 bash scripts/bench_baseline.sh <out>
```

This script is on upstream main. It is not part of the v0.55.1 tag.

## Sealed Go-versus-C receipt

The hardware-attested v9 receipt measured four frozen Go files on 2026-08-02,
at build 492cd600, inside an AMD SEV Confidential Space VM. Its equal-fixture
geometric mean was 4.815x C for production and 3.986x C for compact. This is
not a v0.55.1 measurement. The signed receipt cannot be rerun outside
Confidential Space. Upstream keeps its scope and limits in the
[sealed receipt](https://github.com/odvcencio/gotreesitter/blob/8ef769e7b7ce258fae1d43bb609e2db66911d2db/BENCH.md#sealed-epoch--v9-hardware-attested-authoritative).

## v1.0 speed targets

The v1 design sets these targets. Owner decision O-Q3 makes the engine-floor
and tuned rows release-blocking for v1.0. Stretch targets remain directional.

| Layer | Scope | v1.0 target |
|---|---|---|
| Engine floor | All 206 grammars | Median at most 3x C; no file above 5x; no cliff failures. |
| Tuned | Top 50 grammars | Median at most 2.5x C; no language above 4x; 99th-percentile edit latency at most 20 ms at 137 KiB. |
| Stretch | Top 20 grammars | Full parse at most 2x C; edit latency at or below C. |

See [the v1 design](https://github.com/odvcencio/gotreesitter/blob/main/docs/v1-design.md#d13-engine-floor-tuned-and-stretch-targets)
for the complete gate and [The road to v1](/docs/v1) for the release plan.

## History

### v0.54.0 default-route comparison

The 2026-09-23 v0.54.0 release notes compare the prior default with the new
default on a fixed nine-language corpus of typical files. They name Buildbox's
tamarack harness but publish no hardware model. Lower Go/C ratios mean less
time. These results are historical and do not describe v0.55.1.

| Language | Prior default Go / C | v0.54.0 Go / C | Speedup |
|---|---:|---:|---:|
| Go | 5.97x | 5.42x | 1.10x |
| Python | 2.87x | 1.54x | 1.86x |
| TypeScript | 3.17x | 2.31x | 1.37x |
| Rust | 5.06x | 2.53x | 2.00x |
| YAML | 3.56x | 2.34x | 1.52x |
| Bash | 3.65x | 2.08x | 1.75x |
| Markdown | 6.36x | 2.87x | 2.22x |
| Lua | 4.66x | 2.33x | 2.00x |
| CSS | 4.60x | 2.36x | 1.95x |

TypeScript and YAML used the production fallback for every case in the prior
default: compact parsing declined, then production parsed again. The release
notes cite [PR #1264](https://github.com/odvcencio/gotreesitter/pull/1264).
They do not publish a combined ratio.

### v0.53.0 release comparison

The 2026-09-19 release notes compare v0.52.0 with the v0.53.0 candidate
48503fef. This historical run used twenty shuffled pairs, GOMAXPROCS=1,
-benchtime=750ms, the gts_parsercorephase0 tag, and one pinned Intel Core
Ultra 9 285 CPU in a container with 4 GiB of memory.

| Benchmark | v0.52.0 | v0.53.0 | Time change |
|---|---:|---:|---:|
| Full parse | 13.099 ms | 9.637 ms | -26.43% |
| Single-byte edit | 2,294.1 us | 127.5 us | -94.44% |
| No-edit reparse | 2.612 ns | 4.043 ns | +54.80% |

The v0.53.0 edited lane allocated five objects and its no-edit lane allocated
zero. These are historical results on one host, not v0.55.1 timings or C
comparisons. See the
[v0.54.0 release notes](https://github.com/odvcencio/gotreesitter/blob/v0.54.0/CHANGELOG.md#0530---2026-09-19).

## Scope

Full parsing, edited parsing, no-edit reuse, and parser-core diagnostics are
separate workloads. The control above does not exercise GLR forks. Read each
receipt for its source revision, input, host, correctness checks, and timing
method. Report correctness separately from time and memory.

The project roadmap points to the current [v1 design](https://github.com/odvcencio/gotreesitter/blob/main/docs/v1-design.md).
See [Recovery and Correctness](/docs/recovery-and-correctness) for the published
correctness scopes.
