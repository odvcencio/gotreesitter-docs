---
title: Parser Engines and Universal ccore
description: How internal/ccore serves all 206 built-in grammars, custom blobs, and caller TokenSource streams in v1.0, and how fail-closed incremental fallback works.
nav_group: Using the Parser
order: 9
---

Starting in `v1.0.0-rc.1`, gotreesitter has **one parser engine**: `internal/ccore`, a pure-Go,
stdlib-only port of the C tree-sitter runtime. Both the frozen compact scheduler (retired in
`v0.59.0`, [#1858](https://github.com/odvcencio/gotreesitter/pull/1858)) and the legacy Go GLR
engine (deleted in `v1.0.0-rc.1`, -268k LOC,
[#1929](https://github.com/odvcencio/gotreesitter/pull/1929)) have been removed.

Every parse call — all **206 of 206** built-in grammars, custom `LoadLanguage` and `grammargen`
grammars, unregistered custom external scanners, and ordinary caller `TokenSource` streams —
executes through `internal/ccore`. No C toolchain, no CGo, and no route selection switches are
needed.

## Certified capability matrix (all 206 grammars)

Every built-in grammar passed the per-grammar graduation gate against the pinned C tree-sitter
reference runtime:

| Capability mode | Certified grammars | Runtime behavior |
| --- | ---: | --- |
| `Fresh`, `Recover`, `Incr`, `Ranges` | **206 / 206** | Every built-in grammar parses fresh, recovers from syntax errors, reuses clean subtrees incrementally, and supports `SetIncludedRanges` on `internal/ccore` (remaining 65 `Ranges` grammars completed in `v1.0.0-rc.1`). |
| `Scanner` | **118 / 118** | Every built-in Go external scanner is registered, bound via `Register<Name>Support()`, and verified against pinned C by 200,000-call `scandiff` differential checks. |
| `ErrReuse` | **163 / 206** | Certified error-tree incremental reuse; the other 43 grammars fail closed to a fresh parse on `internal/ccore` when an edit involves syntax errors. |
| `Forest` | **11 / 206** | Native ambiguity forest parsing (`arduino`, `awk`, `gitattributes`, `gitignore`, `javascript`, `json5`, `kdl`, `nix`, `prisma`, `squirrel`, `uxntal`) handled internally inside `internal/ccore`. |

The [certificate ledger](https://github.com/odvcencio/gotreesitter/blob/main/testdata/ccore_certificates.json)
and the CI-checked [grammar status dashboard](https://github.com/odvcencio/gotreesitter/blob/main/docs/grammar-dashboard.md)
record the exact grammar blob hashes, certified modes, and shortcuts.

`internal/ccore` also serves every registry helper (`LangEntry.Parse`, `ParseContext`,
`ParseStrict`, `grammars.ParseFile`, `ParseFilePooled`, `LangEntry.NewHighlighter`, and
`ParseIncrementalWithTokenSource` with registered factories). For `authzed`, `c`, `cpp`, and
`java`, certificates carry the `table-v1` scan provider so registry helpers lex with the
grammar's own tables and match `Parser.Parse`. `SetParseWorkLimits` (`IterationLimit` and
`NodeLimit`), `SetLogger`, and `SetProgressCallback` run directly on `internal/ccore`. Early
parse stops return an empty stopped `ERROR` tree (`HasError() == true`,
`ParseStoppedEarly() == true`, original `ParseStopReason()`).

## Fail-closed incremental fallback

`ParseIncremental` reuses unchanged subtrees by reference when the grammar, scanner, and old
tree are certified reuse-safe. When reuse cannot be proven safe, `internal/ccore` falls back
cleanly to a fresh parse rather than risking tree corruption, and reports the exact reason on
`IncrementalParseProfile.ReuseUnsupportedReason`:

- Uncertified custom `LoadLanguage` / `grammargen` grammars or modified grammar configurations
- Unregistered custom external scanners or changed scanner/table bindings
- Ordinary caller-supplied `TokenSource` streams
- Explicit `ParseWorkLimits` (`IterationLimit` / `NodeLimit`)
- UTF-16 old trees, released trees, cross-language trees, or mismatched edit histories
- Syntax-error edits on the 43 grammars without `ErrReuse`

## Upgrading an editor integration from v0.59.0 to v1.0

1. **Remove deleted route switches.** `SetAdmissionCandidateRoute`,
   `ClearAdmissionCandidateRoute`, `SetAdmissionCandidateRouteDefault`,
   `GTS_ADMISSION_CANDIDATE`, `AdmissionCandidateCounters`, `WithHighlighterAdmissionCandidateRoute`,
   and `ParseForestExperimental` were removed in `v1.0.0-rc.1`. Delete calls to them — every
   grammar already runs on `internal/ccore`. See
   [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) for the full 580-symbol
   removal list.
2. **Follow the edit-before-reparse contract.** Record each edit with `oldTree.Edit(edit)`
   before calling `parser.ParseIncremental(newSrc, oldTree)`. Compute
   `DiffChangedRanges(oldTree, newTree)` before releasing `oldTree`, and include
   `oldTree.ChangedRanges()` when query predicates inspect source text (an edit can keep the
   syntax shape unchanged). Release every returned handle, including no-edit reparses that return
   the same pointer. `internal/ccore` trees share no `*Node` headers with their old tree and
   carry no recorded edits on the new tree.
3. **Check syntax errors separately from early stops.** Inspect `tree.RootNode().HasError()` for
   syntax errors and `tree.ParseStoppedEarly()` / `tree.ParseStopReason()` (or use
   `ParseStrict` / `ParseIncrementalStrict`) for timeouts, cancellation, progress-callback stops,
   memory budgets, and work limits.
4. **Verify custom `grammargen` + external scanner grammars.** Because `v1.0` removes the legacy
   engine's non-C post-reduce lookahead re-lexing, custom `grammargen` grammars whose external
   tokens overlap in an LALR reduce state should enable `EnableLRSplitting = true` or
   disambiguate in the scanner.

Graduation checks fresh and edited syntax, scanner behavior, subtree reuse, tree ownership,
memory, and latency. See [The Road to v1](/docs/v1#how-one-language-graduates) for the
qualification gate and [Performance](/docs/performance#certified-core-comparisons) for paired
Go-versus-C benchmarks.
