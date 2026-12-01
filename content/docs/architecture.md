---
title: Architecture
description: How gotreesitter's GLR engine, C-faithful recovery, GSS-forest fast path, and two-layer grammar system fit together — a map for contributors.
nav_group: Internals
order: 3
---

gotreesitter implements the tree-sitter runtime in Go. Its lexer, GLR parser, incremental
engine, arena allocator, and query engine are checked against a real C build. Recovery follows
the C parser's decision steps and cost constants, then is checked against the C oracle. This
page maps the parts, describes how a parse moves through them, and points to the files to read.

## Two layers: engine and grammar data

gotreesitter splits into two layers that happen to live in one Go module.

The **engine** — the root package `github.com/odvcencio/gotreesitter` (`parser.go`, `glr.go`,
`lexer.go`, `tree.go`, `arena.go`, and the files around them) — knows nothing about Go-the-language
or Python-the-language. It knows only `Language` (`language.go`), a struct that mirrors
tree-sitter's `TSLanguage`: parse-action tables, a lexer DFA, field maps, symbol metadata, and an
optional external scanner. Hand it any well-formed `Language` and it can parse it.

The **grammar data** — `github.com/odvcencio/gotreesitter/grammars` — is 206 of those `Language`
values, one per supported language, plus the machinery to load them lazily.
`grammars.GoLanguage()`, `grammars.PythonLanguage()`, and 204 more `XLanguage()` functions each
lazily decode one compressed blob under `grammars/grammar_blobs/*.bin` (`loadEmbeddedLanguage`,
`grammars/embedded_loader.go`). Loaded grammars are cached. When cache limits are configured, the
cache can evict least-recently used grammars to bound retained memory.

The dependency runs one direction only: nothing in the engine imports `grammars`. What the
grammars package adds — external scanners, hand-written token sources, preferred-language
overrides — plugs into the engine through public interfaces (`ExternalScanner`, `TokenSource`)
and struct fields (`Language.ExternalScanner`).

## Making a parse table

Where do the 206 `Language` values come from? Two pipelines feed the same target shape.

`ts2go` (`cmd/ts2go`) reads a tree-sitter-generated `parser.c` file — the output of upstream
`tree-sitter generate` — and translates its parse tables, lex tables, and field maps into Go.
This produces most of the 206 embedded grammars today (see [Contributing](/docs/contributing) for
the exact command).

`grammargen` (the `grammargen` package, driven by `cmd/grammargen`) is gotreesitter's own grammar
compiler, including `internal/tablebuild` (a pure-Go tree-sitter table
generator) alongside its legacy LALR/LR(1) builder (`grammargen/lr_split.go`) and lexer-DFA
construction (`grammargen/dfa.go`). It never shells out to the tree-sitter CLI. It accepts a
resolved `grammar.json` (`grammargen.ImportGrammarJSON`), a hand-authored Go DSL grammar, or a
compact `.grammar` file, and it emits a `*gotreesitter.Language`, a blob, generated Go DSL source,
or a tree-sitter-compatible `parser.c` (`grammargen/encode.go`). In v0.59.0, 24 of the 206
embedded grammars are `GrammarMaintenanceOwn` — built reproducibly from in-repo canonical sources
(Go, Swift, YAML, Regex, plus 20 upstream-blocked grammars moved to Go DSL custody).

Both pipelines converge on the same `Language` shape and the same blob format, so the runtime does
not care which one produced a given grammar. That convergence is also the no-fork extension path:
`ImportGrammarJSON` → `GenerateLanguageAndBlob` → `grammars.Register` /
`grammars.RegisterExtension` lets a consumer add or override a language from their own module
without forking gotreesitter — see [Authoring Languages](/docs/authoring-languages).

## Default route in v0.59.0

All **206 of 206** built-in grammars parse through the certified C-faithful core (`internal/ccore`)
by default in v0.59.0. Public `Query`, `QueryCursor`, and `Highlighter` calls also execute through
`internal/query` (standard tree-sitter query semantics). The frozen compact scheduler
(`internal/parsercorephase0`) was retired and removed in [#1858](https://github.com/odvcencio/gotreesitter/pull/1858).
The legacy GLR engine now serves only explicit opt-outs (`SetAdmissionCandidateRoute(false)`) and
uncertified options (for example, included ranges on the 65 grammars without `Ranges`,
`ParseForestExperimental`, or an ordinary caller-supplied `TokenSource`). The v0.59.0
[admission switch](https://github.com/odvcencio/gotreesitter/blob/v0.59.0/admission_switch.go)
and [certificate list](https://github.com/odvcencio/gotreesitter/blob/v0.59.0/testdata/ccore_certificates.json)
show the released defaults.

## Certified parsing

The root parser can use `internal/ccore`, a pure-Go port of the C parser, for a
certified request. It binds the shipped grammar tables and scanner to the core
and exposes the result as the usual `Tree` and `Node` types. Grammar identity,
parse options, and input determine what route can serve a request. See
[engine selection](/docs/parser-engines) and [the roadmap](/docs/v1).

The next sections describe the original GLR path.

## Anatomy of a parse

```go
lang := grammars.GoLanguage()
parser := gts.NewParser(lang)

tree, err := parser.Parse(src)
if err != nil {
    panic(err)
}

tree.Edit(edit) // an InputEdit describing the changed byte range
newTree, err := parser.ParseIncremental(newSrc, tree)
if err != nil {
    panic(err)
}
fmt.Println(newTree.RootNode().HasError())
```

`Parser.Parse` (`parser_api.go`) wraps one call: `p.parseInternal` (`parser.go`), documented in
the source as "the core GLR parsing loop shared by `Parse` and `ParseWithTokenSource`." `Parse`
first tries a fast path (the GSS-forest, below). If that declines, `parseInternal` runs the full
loop:

1. **Tokens.** A `TokenSource` (one method, `Next() Token`) feeds the loop. Most grammars use the
   generic DFA walker (`dfaTokenSource`, `parser_dfa_token_source.go`), which executes the lex
   DFA table baked into the `Language` ahead of time. Four registry entries also register hand-written Go token sources
   (`authzed`, `c`, `cpp`, `java`), such as `grammars.AuthzedTokenSource` (on v0.59.0 `ccore`, their registry helpers use the `table-v1` scan provider by default). Context-sensitive tokens, such as indentation or
   heredocs, can use an `ExternalScanner` (118 bound implementations) (`Create`/`Destroy`/`Serialize`/
   `Deserialize`/`Scan`) for individual context-sensitive tokens inside an otherwise DFA-driven
   grammar.
2. **GLR dispatch.** Each token drives a lookup in `Language.ParseActions`. One action, one stack
   — ordinary LR. When there is more than one action, the parser forks (next section).
3. **Tree.** Surviving stacks accumulate `Node`s (`tree.go`) out of a slab arena (below).
   `parser_result_root_build.go` picks or assembles the final root from whatever stacks are still
   alive at EOF.
4. **Result.** A post-build pass (`normalizeResultCompatibility`, `parser_result_compat.go`)
   dispatches by language name to one of the `parser_result_<lang>.go` files. In the source's own
   words, these files apply "narrow post-build tree rewrites that keep gotreesitter output
   aligned with C tree-sitter" — field attachment, alias flattening, and a handful of per-language
   shape fixes — before the `*Tree` goes back to the caller.

`ParseIncremental` skips most of that. A `reuseCursor` (`incremental.go`) walks the edit region of
the old tree in pre-order and splices in untouched subtrees by reference. Each interior node
carries the parser state it had *before* its children were reduced (`Node.preGotoState`), so the
parser can skip a whole reused subtree and resume in the right state without re-deriving its
contents. A narrower fast path (`tryTokenInvariantLeafEdit`, `incremental_leaf_fastpath.go`)
recognizes edits that do not shift any token boundary and patches a single leaf directly — this is
a path for authenticated same-width reuse. Edited parsing allocates in the current dated
control; only no-edit reuse has zero allocations. See [Performance](/docs/performance).

## The GLR core and the graph-structured stack

`Language.ParseActions` maps every `(state, symbol)` pair to a `ParseActionEntry` holding one or
more `ParseAction`s (`language.go`). When there is more than one — the grammar is locally
ambiguous at that point — the loop in `parser.go` forks: one `glrStack` (`glr.go`) per
alternative, and the engine explores each one independently. A stack that hits a dead end is
dropped; the rest keep going.

Forking does not mean copying the whole stack forever. Stacks share a graph-structured stack
(GSS): `gssStack`/`gssNode` (`glr_gss.go`) let a fork share the unchanged tail of its parent and
diverge only where it actually differs. Stacks that land back on the same `(state, position)`
merge instead of being explored as separate universes forever (`mergeKeyForStack`,
`stackCompareMerge`, both in `glr.go`). Safety caps — iteration count, stack depth, and node
count, all scaled to input size, plus a hard ceiling on live stack versions
(`GOT_GLR_MAX_STACKS`, default 8) — stop a pathologically ambiguous grammar from forking forever
and force a clean stop instead.

For grammars whose ambiguity produces a lot of *dead-end* forking — the same subtree rebuilt and
deep-compared for equivalence over and over — `glr_forest.go` adds an alternative representation.
One GSS node holds several `(state, position)` alternatives as forest links instead of one tree
per stack, closer to how C tree-sitter's graph-structured stack behaves internally. This is an
opt-in fast path, curated per grammar (`builtinForestDefaults`) or opted into directly
(`Language.WantsForest`). It declines back to the ordinary GLR path on anything but a clean,
complete parse; it has no recovery of its own, though a smaller curated subset
(`languageWantsForestRecover`) also carries a narrower forest-side recovery path certified against
the C oracle. A language joins the default set only once its output is checked
byte-range-identical to the ordinary path (or to C) on real corpus. Measure the effect on your corpus. See [Performance](/docs/performance) for dated published results.

## Recovery: the C-faithful port, and the fallback

When the lookahead has no action at all, tree-sitter's C runtime does not just error out — it
runs a specific, documented algorithm to recover (`parser.c`'s `handle_error`/`recover`/
`condense_stack`, an error-cost model, and pruning to the best few candidate versions).
`parser_recover_c.go` ports that algorithm decision-by-decision rather than approximating it. Its
header states the discipline outright: "THE C CODE IS THE SPEC," followed by a literal map from
each C function to its Go counterpart. Absorbing stacks pause instead of dying (mirroring C's
`StackStatusPaused`), error cost accrues per stack using the same constants as C's
`error_costs.h`, and the best-scoring version resumes through the same condense step C uses
(`cCondenseAndResume`, porting `ts_parser__condense_stack`).

This path is gated per grammar: `Language.CRecoveryCostCompetitionCapable` records that a
grammar's tables carry the RECOVER/ERROR_STATE surface the port needs, and
`CRecoveryCostCompetitionEnabledByDefault` records that it is certified safe as default behavior.
Elected grammars get recovery decisions matched to C's; the rest fall back to a simpler
panic-mode resync (`tryResyncErrorRecoveryMode`, `parser_reduce.go`) that pops to the top-level
state, wraps the damage in one `ERROR` node, and resumes — safe and bounded, but not
decision-matched to C.

## Arenas: why the hot path allocates nothing

Every `Node` comes from a slab-backed `nodeArena` (`arena.go`), never an individual heap
allocation. Full parses and incremental edits draw from differently sized slab classes
(`arenaClassFull` vs. `arenaClassIncremental`). Arenas are ref-counted, so a tree that borrows
reused subtrees from an old tree keeps that arena alive exactly as long as needed, and arenas are
pooled and reused across parses instead of being handed back to the garbage collector every time.
That discipline is what makes a no-op incremental reparse a genuine 0 bytes / 0 allocations
operation rather than just a small one: the hot path has nothing left to allocate.

## Finding your way around

| Area | Start here |
|---|---|
| GLR core: forking, merging | `glr.go`, `glr_gss.go`, `glr_forest.go` |
| Error recovery | `parser_recover_c.go`, `parser_reduce.go`, `parser_recovery.go` |
| Lexing | `lexer.go`, `parser_dfa_token_source.go`, `external_lexer.go` |
| Incremental reparsing | `incremental.go`, `incremental_leaf_fastpath.go` |
| Memory | `arena.go` |
| Tree / public API | `tree.go`, `parser_api.go`, `cursor.go` |
| Per-language result shaping | `parser_result_compat.go`, `parser_result_<lang>.go` |
| Query engine | `query.go`, `query_compile.go`, `query_matcher.go` |
| Highlighting, injection, rewriting | `highlight.go`, `injection.go`, `rewrite.go` |
| Grammar compiler | `grammargen/` (`lr.go`, `lr_split.go`, `dfa.go`, `encode.go`) |
| C-table extraction | `cmd/ts2go/` |
| Grammar data, loading, registry | `grammars/` (`embedded_loader.go`, `registry.go`) |

> [!WARNING] Before you touch GLR or recovery
> This codebase gates GLR and recovery changes against a real C tree-sitter build, not just its
> own test suite. If you plan to change GLR or recovery behavior, read
> [Contributing](/docs/contributing) next.
