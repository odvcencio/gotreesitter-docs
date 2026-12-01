---
title: Parser Engines and Upgrade Guide
description: How all 206 built-in grammars run on the certified C-faithful core in v0.59.0 and how to compare parser routes before upgrading an editor.
nav_group: Using the Parser
order: 9
---

The published v0.59.0 module and the playground use the certified defaults
described here.

gotreesitter is a pure-Go tree-sitter runtime. It uses one public parser API for
the certified C-faithful parser core (`ccore`, verified against the C reference
runtime) and the legacy GLR fallback engine. No C toolchain or additional
dependency is needed to use either engine. The frozen compact scheduler was
retired and removed in v0.59.0 ([#1858](https://github.com/odvcencio/gotreesitter/pull/1858)).

## Which grammars use the certified core?

In [v0.59.0](https://github.com/odvcencio/gotreesitter/releases/tag/v0.59.0),
all **206 of 206** built-in grammars have default certificates (up from 34 in
v0.58.0, covering 50/50 top-50, 100/100 top-100, and 30/30 Tier 1 grammars).

| Capability mode | Certified grammars | Behavior when uncovered |
| --- | ---: | --- |
| `Fresh`, `Recover`, `Incr` | 206 / 206 | Every built-in grammar parses fresh, recovers from errors, and reuses clean subtrees on `ccore` by default. |
| `Scanner` | 118 / 118 | Every built-in Go external scanner is registered, bound, and verified against pinned C by 200,000-call `scandiff`. |
| `Ranges` | 141 / 206 | The remaining 65 grammars fall back to the legacy engine when `SetIncludedRanges` is used. |
| `ErrReuse` | 163 / 206 | The remaining 43 grammars reparse fresh on edits involving syntax errors. |
| `Forest` | 11 / 206 | Native ambiguity forest parsing (`arduino`, `awk`, `gitattributes`, `gitignore`, `javascript`, `json5`, `kdl`, `nix`, `prisma`, `squirrel`, `uxntal`); `ParseForestExperimental` stays on the legacy forest engine. |

The [v0.59.0 certificate list](https://github.com/odvcencio/gotreesitter/blob/v0.59.0/testdata/ccore_certificates.json)
and the CI-checked [grammar status dashboard](https://github.com/odvcencio/gotreesitter/blob/v0.59.0/docs/grammar-dashboard.md)
record the exact grammar blobs, modes, and shortcuts.

The `ccore` default also covers registry helpers (`LangEntry.Parse`,
`ParseContext`, `ParseStrict`, `grammars.ParseFile`, `ParseFilePooled`,
`LangEntry.NewHighlighter`, and `ParseIncrementalWithTokenSource` with
registered factories). For `authzed`, `c`, `cpp`, and `java`, certificates carry
the `table-v1` scan provider so those helpers lex through the grammar's own
tables and match `Parser.Parse`. `SetParseWorkLimits` (iteration and node
limits), `SetLogger`, and `SetProgressCallback` run directly on `ccore`. Early
parse stops return an empty stopped `ERROR` tree with the original
`ParseStopReason()` instead of falling back to the legacy engine. Only explicit
opt-outs (`SetAdmissionCandidateRoute(false)`), uncertified included ranges on
the 65 grammars without `Ranges`, `ParseForestExperimental`, or ordinary
caller-supplied `TokenSource` implementations use the legacy engine.

## Upgrade an editor integration

1. Keep using the same `Parser` or registered grammar entry. For an A/B check,
   create a second parser with the same grammar and call
   `SetAdmissionCandidateRoute(false)` on it. The setting applies from that
   parser's next parse; set it before the first parse so each comparison has
   its own tree history. The process-wide default
   (`SetAdmissionCandidateRouteDefault`, `GTS_ADMISSION_CANDIDATE`) remains as a
   fail-closed compatibility stub and does not move certified grammars off the
   core.
2. Pass the exact source for each parse. Record each edit with `Tree.Edit`
   before reparsing. Release each returned handle, including an unchanged
   result that uses the old pointer. Certified core trees share no `*Node` with
   their old tree and carry no recorded edits on the new tree.
   [Incremental example](/docs/incremental-parsing)
3. Compare fresh and edited trees on the files and keystrokes your application
   sees — newly certified grammars now match the C reference runtime where v0.58.0's
   legacy engine diverged, especially on syntax errors. Review the v0.59.0
   upgrade notes for Go (`tree-sitter-go` via `internal/tablebuild`), Swift
   0.7.4 (drops the `"nil"` token in favor of `(nil_literal)` and updates
   `highlights.scm` captures), Nginx scanner snapshots, and `internal/query`
   match ordering. Check syntax errors separately from early stops. If a reader
   must keep an old snapshot while editing, give it its own `Tree.Copy()`.
4. Measure initial parse and edit latency separately. Use the same grammar
   revision, input, edit history, and output work for both implementations.

Graduation checks fresh and edited syntax, scanner behavior, subtree reuse,
tree ownership, memory, and latency. A certificate records the tested behavior
of one grammar and does not specify a speed ratio for other files or
configurations. [Graduation gates](/docs/v1#how-one-language-graduates)

See [Performance](/docs/performance#certified-core-comparisons) for the fresh-parse, query, Swift, and editor benchmarks.
