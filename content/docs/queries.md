---
title: Queries
description: Find syntax patterns in a parsed tree with tree-sitter's S-expression query language and gotreesitter's query engine.
nav_group: Using the Parser
order: 3
---

A query is a set of S-expression patterns matched against a parsed tree. Queries answer questions
like "every exported function," "every string literal inside a loop," or "every import statement"
without a hand-written tree walk. The same engine backs gotreesitter's
[syntax highlighter](/docs/syntax-highlighting), [symbol tagger](/docs/code-navigation), and
[multi-language injection parser](/docs/language-injection) — all three compile a query and run it
against your tree. This page covers the query language and the `Query`/`QueryCursor` API
directly.

This page assumes you already have a `*gotreesitter.Tree` — see
[Syntax Trees and Nodes](/docs/syntax-trees-and-nodes) if you need that first.

## Quick start

```go
lang := grammars.GoLanguage()

parser := gts.NewParser(lang)
tree, err := parser.Parse([]byte(src))
if err != nil {
    log.Fatal(err)
}
defer tree.Release()

q, err := gts.NewQuery(`
(function_declaration
  name: (identifier) @func.name) @func.def
`, lang)
if err != nil {
    log.Fatal(err)
}

cursor := q.Exec(tree.RootNode(), lang, tree.Source())
for {
    match, ok := cursor.NextMatch()
    if !ok {
        break
    }
    for _, cap := range match.Captures {
        fmt.Printf("%s: %s\n", cap.Name, cap.Text(tree.Source()))
    }
}
```
> [!TIP] Compile-time safety
> `gts.NewQuery(source string, lang *gts.Language) (*gts.Query, error)` compiles a query against
> a specific language and resolves every node type and field name up front. A query written for
> the wrong grammar fails at compile time (`query: unknown node type "foo"`), not silently at
> match time. A compiled `*Query` is safe to reuse and to share across goroutines.

## The pattern language

A pattern is a parenthesized S-expression rooted at a node type:

```scheme
(function_declaration
  name: (identifier) @name
  parameters: (parameter_list) @params
  body: (block) @body) @func
```

**Captures** — `@name` — label a node (or a whole subtree) so you can read it back from
`match.Captures`. A pattern can carry any number of captures at any depth, including one on the
outermost node (`@func` above).

**Field constraints** — `field: (pattern)` — require the child to sit in a specific grammar
field, not just anywhere among the node's children. This is how the example above pins `@name` to
the function's name rather than, say, a parameter that happens to also be an identifier.

**Negated fields** — `!field` — require a field to be *absent*.
`(function_declaration !result name: (identifier) @name)` matches only functions with no declared
return value.

**Wildcards** — `_` matches any node at all, named or anonymous (keywords and punctuation
included). `(_)` — parenthesized — matches any *named* node only. This distinction is real and
load-bearing:

```go
// (function_declaration _ @child)   -> captures "func", the name, the
//                                       parameter list, the result type,
//                                       and the body: every child.
// (function_declaration (_) @child) -> captures every child except "func":
//                                       anonymous keyword/punctuation tokens
//                                       are excluded.
```
**Anchors** — `.` — require adjacency with no intervening (named) sibling. A `.` before the first
child pattern anchors it to the parent's first named child; a `.` after the last one anchors it to
the last; a `.` between two sibling patterns requires them to be immediately adjacent, and the
matcher backtracks across earlier siblings to find a pair that satisfies it.

```go
// On "func F(a int, b string, c bool) {}":
q, _ := gts.NewQuery(`(parameter_list . (parameter_declaration) @first)`, lang)
// -> 1 match, @first = "a int". The leading `.` pins the capture to the
//    first named child; without it, all three parameters match.

// `.` counts *named* siblings only, so the anonymous "," between parameters
// doesn't break adjacency — every consecutive pair matches:
q, _ = gts.NewQuery(`(parameter_list
  (parameter_declaration) @a . (parameter_declaration) @b)`, lang)
// -> 2 matches: ("a int", "b string") and ("b string", "c bool").
_ = q
```
**Quantifiers** — `?`, `*`, `+` — suffix a pattern to make it optional, zero-or-more, or
one-or-more. `?` is straightforward: the capture is simply absent from the match when the
optional node is not there. `*`/`+` on a *child* pattern are more specific than they look: they
collect one **contiguous run** of matching siblings into a single match, and stop at the first
sibling that does not match — which includes punctuation. Two adjacent comment nodes form a
contiguous run and both land in one match:

```go
// source: two "//" comments directly followed by a func decl
q, _ := gts.NewQuery(`(source_file (comment)+ @doc)`, lang)
// -> 1 match, @doc captured twice (both comments)
_ = q
```
but a comma-separated parameter list is *not* contiguous — the "," tokens between
`parameter_declaration` nodes break the run:

```go
q, _ := gts.NewQuery(`(parameter_list (parameter_declaration)+ @param)`, lang)
// on "F(a int, b string, c bool)": 1 match, @param captured once ("a int")
_ = q
```
To capture every item in a comma- or punctuation-separated list, skip the quantifier entirely and
let the pattern match repeatedly on its own. An **unquantified** repeated child pattern produces
one match per occurrence, which is the idiom highlight queries actually use:

```go
q, _ := gts.NewQuery(`(parameter_list (parameter_declaration) @param)`, lang)
// on the same source: 3 separate matches, one @param capture each
_ = q
```
**Alternation** — `[...]` — matches any one of several node types (or string literals) at a
position:

```scheme
[
  (function_declaration)
  (method_declaration)
] @decl
```

**String literals** — `"text"` — match an anonymous token by its exact text, for example
`"return"` or `"+"`. Use this inside an alternation for keyword sets: `["if" "else"] @keyword`.

**Grouping** — `(pattern1 pattern2 ...)` without a leading node type groups a run of sibling
patterns, mainly so a quantifier can apply to the whole group at once
(`((line_comment) (line_comment))* @doc-block`).

**The `ERROR` node** — `(ERROR) @err` matches the parser's error nodes: spans the parser could not
assign to any grammar rule (the same nodes `node.IsError()` reports — see
[Syntax Trees and Nodes](/docs/syntax-trees-and-nodes)). `ERROR` resolves to the real error symbol
at compile time, so patterns like `(ERROR (identifier) @salvaged)` work for picking recognizable
pieces out of broken regions.

**Missing nodes.** `(MISSING)`, `(MISSING identifier)`, and `(MISSING ";")`
match missing nodes. Use `Node.IsMissing()` for direct tree inspection.

**Supertypes.** A supertype pattern requires the corresponding hidden supertype.
`supertype/subtype` also constrains the subtype. Grammar metadata affects these checks;
the [dated parity boards](https://github.com/odvcencio/gotreesitter/blob/v0.55.1/docs/c-parity-boards.md)
record known map and query differences. Do not assume all supertype queries match C.

The pattern language is upstream tree-sitter's, and upstream's query docs are the canonical spec
for it: [syntax](https://tree-sitter.github.io/tree-sitter/using-parsers/queries/1-syntax.html),
[operators](https://tree-sitter.github.io/tree-sitter/using-parsers/queries/2-operators.html), and
[predicates and directives](https://tree-sitter.github.io/tree-sitter/using-parsers/queries/3-predicates-and-directives.html).
The parity boards record known differences. Predicate evaluation is described below.

## Predicates

A predicate is a parenthesized directive following the patterns it applies to, written
`(#name? args...)`. Unlike the reference C tree-sitter library — which only parses predicates and
leaves evaluation to whatever binding consumes the query — gotreesitter's engine evaluates
predicates itself and filters matches before they reach you.

| Predicate | Meaning |
|---|---|
| `#eq?` / `#not-eq?` | Capture text equals (or doesn't) a literal or another capture's text |
| `#match?` / `#not-match?` | Capture text matches (or doesn't) a Go regexp |
| `#any-of?` / `#not-any-of?` | Capture text is (or isn't) one of a list of literals |
| `#any-eq?` / `#any-not-eq?` | At least one node under a repeated capture equals (or doesn't) a value |
| `#any-match?` / `#any-not-match?` | At least one node under a repeated capture matches (or doesn't) a regexp |
| `#lua-match?` | Capture text matches a Lua string pattern (common in ported Neovim queries) |
| `#has-ancestor?` / `#not-has-ancestor?` | Capture has (or lacks) an ancestor of a given type |
| `#has-parent?` / `#not-has-parent?` | Capture's immediate parent is (or isn't) a given type |
| `#is?` / `#is-not?` | Capture has (or lacks) a named property; checks a simple property/capture-name relationship (e.g. `local`, `function`), not full scope analysis |
| `#count?` | Number of nodes under a capture satisfies a comparison (`>`, `<`, `>=`, `<=`, `==`, `!=`) against an integer |
| `#is-exported?` | Capture text starts with an uppercase letter (a Go-flavored convenience) |

```go
q, _ := gts.NewQuery(`
(function_declaration
  name: (identifier) @name
  (#match? @name "^[A-Z]"))
`, lang)
_ = q
```
`#set!` attaches pattern metadata, read with `QueryMatch.SetValues(q, key)` (since `v0.59.0`,
when `#set!` sets a key more than once in a pattern, `SetValues` returns the last value).
`#offset!` applies row and column offsets to capture ranges:
`QueryCapture.ByteRange()`, `PointRange()`, and `Range()` return the effective range.
`Text(source)` respects the offset and any `#strip!` text override. The captured `Node`
keeps its original range. Use capture accessors when you consume an offset capture.

`#select-adjacent!` filters captures by adjacency. `#strip!` removes a regular-expression
match from returned text. All public `Query`, `QueryCursor`, and `Highlighter` calls run
through unified `internal/query` over `ccore.NodeReader` (**4.04×** geomean speedup over the
retired legacy matcher, with batched first-query grammar hashing in `v1.0.0-rc.3`).

## Running a query

`Query.Execute(tree *gts.Tree) []QueryMatch` runs against a tree's root and materializes every
match. `Query.ExecuteNode(node, lang, source)` starts from an arbitrary node instead of the tree
root — useful for querying a single function body. `Query.ExecuteInto(tree, dst)` appends into a
caller-owned slice to avoid a fresh allocation on repeated calls.

For large files or early termination, use the streaming cursor instead of materializing
everything:

```go
cursor := q.Exec(tree.RootNode(), lang, tree.Source())
cursor.SetByteRange(0, 4096)   // restrict matches to a byte window
cursor.SetMatchLimit(100)      // cap match count; DidExceedMatchLimit() reports overflow

for {
    match, ok := cursor.NextMatch()
    if !ok {
        break
    }
    _ = match
}
```
`QueryCursor` also has `SetPointRange` (row/column window), `SetUTF16Range` (the UTF-16
equivalent, for trees produced by a UTF-16 parse), `SetMaxStartDepth`, and `NextCapture()` — a
capture-at-a-time alternative to `NextMatch()` that yields captures in **document order**
([#2098](https://github.com/odvcencio/gotreesitter/pull/2098)). `NextCapture()` evaluates
predicates early (before later captures in the same match exist), skips captures outside the
cursor's byte or point range, and allocates nothing per capture for patterns without directives.
Under `SetMatchLimit`, `NextCapture()` and `NextMatch()` can return different sets; call
`NextMatch()` and iterate its captures to keep match-order grouping. A `QueryCursor` is
single-use and **not** safe for concurrent use; get one per goroutine from `q.Exec(...)` (the
`*Query` itself is fine to share).

Each `QueryMatch` carries `PatternIndex` (which top-level pattern in the source matched — useful
with multi-pattern queries and `q.PredicatesForPattern(idx)`) and `Captures []QueryCapture`, where
each `QueryCapture` has `Name`, `Node *gts.Node`, and a `Text(source []byte) string` method that
respects offset ranges and any `#strip!` override.

## Typed query codegen (`cmd/tsquery`) and CLI batch queries

If you keep queries in `.scm` files, `cmd/tsquery` generates a typed Go wrapper with structs
and match helpers so your application embeds compiled query logic instead of parsing `.scm`
strings at startup. Starting in **`v1.0.0-rc.3`**
([#1951](https://github.com/odvcencio/gotreesitter/issues/1951),
[#1952](https://github.com/odvcencio/gotreesitter/pull/1952)), `tsquery` supports both built-in
and custom out-of-tree grammars — pass **exactly one** of `-lang`, `-blob`, or `-no-validate`:

```sh
# Built-in registry grammar (validated against the built-in Go grammar)
tsquery -input queries/funcs.scm -lang go -output funcs_query.go -package mypkg

# Custom out-of-tree grammar blob (validated via gotreesitter.LoadLanguage)
tsquery -input queries/rules.scm -blob ./my_dsl.bin -output rules_query.go -package mypkg

# Explicitly skip grammar validation when no .bin blob is on disk
tsquery -input queries/rules.scm -no-validate -output rules_query.go -package mypkg
```

To execute a query over many documents from the CLI or another language without paying startup
and query-compilation cost per file, use **`gotreesitter query -batch`** (reads JSON source
strings on stdin and writes one JSON result per document in input order) or the persistent
**`gotreesitter serve`** worker — see [CLI, Serve Protocol & Distribution](/docs/distribution).

## Compile-checked example

The following compiles and runs against `github.com/odvcencio/gotreesitter/grammars`:

```go title=main.go
package main

import (
	"fmt"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

const src = `package main

func Add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}
`

func main() {
	lang := grammars.GoLanguage()

	parser := gts.NewParser(lang)
	tree, err := parser.Parse([]byte(src))
	if err != nil {
		panic(err)
	}
	defer tree.Release()

	q, err := gts.NewQuery(`
(function_declaration
  name: (identifier) @func.name) @func.def
`, lang)
	if err != nil {
		panic(err)
	}

	cursor := q.Exec(tree.RootNode(), lang, tree.Source())
	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, cap := range match.Captures {
			fmt.Printf("%s: %s\n", cap.Name, cap.Text(tree.Source()))
		}
	}

	// Exported-only functions, via a predicate.
	exported, err := gts.NewQuery(`
(function_declaration
  name: (identifier) @func.name
  (#match? @func.name "^[A-Z]"))
`, lang)
	if err != nil {
		panic(err)
	}
	fmt.Println("exported funcs:", len(exported.Execute(tree)))
}
```
This prints both function definitions and their names, then reports `exported funcs: 1` (only
`Add` starts with an uppercase letter).

Queries are grammar-specific by construction, but the pattern language itself stays the same
across all 206 grammars. Once you have a tree in hand, see
[incremental parsing](/docs/incremental-parsing) for how to keep it up to date across edits
instead of reparsing from scratch.
