---
title: Code Navigation
description: Extract symbol definitions and references with the Tagger — tags queries, the definition/reference convention, and inferred queries for all 206 grammars.
nav_group: Using the Parser
order: 6
---

Code navigation is the "jump to definition" / "find all references" layer. Instead of styled
ranges, it gives you a flat list of symbols — this function is *defined* here, *called* there —
with precise source locations for both the whole construct and the identifier inside it. In
gotreesitter that layer is the `Tagger`, the symbol-extraction sibling of the
[syntax highlighter](/docs/syntax-highlighting): the two share a construction shape and a query
engine, but produce different output.

The model follows upstream tree-sitter's
[code navigation](https://tree-sitter.github.io/tree-sitter/4-code-navigation.html) system: a
*tags query* whose capture names follow a fixed convention identifies definition and reference
sites, and the runtime turns matches into tag records. Upstream ships this as the
`tree-sitter tags` CLI over per-grammar `tags.scm` files. gotreesitter ships it as a library API,
with one difference in where the queries come from (below).

If the query language is new to you, start with [Queries](/docs/queries) first — a tags query is
an ordinary query with a naming convention, nothing more.

## Quick start

```go
entry := grammars.DetectLanguage("main.go")
lang := entry.Language()

tagger, err := gts.NewTagger(lang, grammars.ResolveTagsQuery(*entry))
if err != nil {
    log.Fatal(err)
}

tags := tagger.Tag([]byte("package main\n\nfunc Add(a, b int) int { return a + b }\nfunc main() { Add(1, 2) }\n"))
for _, t := range tags {
    fmt.Printf("%-20s %-6s bytes [%d, %d)\n", t.Kind, t.Name, t.NameRange.StartByte, t.NameRange.EndByte)
}
```

On that input the tagger reports `definition.function` for `Add` and `main`, and
`reference.call` for the `Add(1, 2)` call site — three tags, each carrying both the span of the
whole construct and the span of just the identifier.

## Where tags queries come from

There are two zero-config ways to get a language's resolved tags query:

1. **Standalone package `TagsQuery()` (`v1.0.0-rc.3+`, recommended for single-language binaries)**:
   Every one of the 206 standalone `grammars/<name>` packages exports `TagsQuery() string`,
   verified 206/206 SHA-256 identical to `grammars.ResolveTagsQuery` with **+0 bytes** of
   binary-size overhead when uncalled ([#1956](https://github.com/odvcencio/gotreesitter/pull/1956)):

   ```golang
   import (
   	gts "github.com/odvcencio/gotreesitter"
   	golang "github.com/odvcencio/gotreesitter/grammars/go"
   )

   tagger, err := gts.NewTagger(golang.Language(), golang.TagsQuery())
   ```

2. **Aggregate registry `grammars.ResolveTagsQuery(entry)`**:
   Built-in `LangEntry.TagsQuery` fields remain empty unless explicitly populated via
   `grammars.Register`. `ResolveTagsQuery` returns an explicit `TagsQuery` if present, uses
   hand-tuned overrides where available (such as Go's field-constrained patterns), and otherwise
   infers and caches a query from candidate patterns matching the grammar's actual node types.

One honest asterisk follows from inference: coverage varies by grammar. A language whose grammar
uses the common node-type vocabulary gets a useful query for free. A grammar with idiosyncratic
node names may match few or none of the candidate patterns, and `ResolveTagsQuery` returns
whatever subset applies — possibly a very short query. For production navigation over a specific
language, write a real tags query for it (upstream's per-grammar `tags.scm` files are a good
starting point) and pass it to `NewTagger` yourself. Inference is the batteries-included default,
not the ceiling. Note also that inference may trigger grammar loading for the language, since it
needs the node-type list.

## The capture convention

A tags query names things with a two-capture pattern:

```scheme
(function_declaration name: (identifier) @name) @definition.function
(call_expression function: (identifier) @name) @reference.call
```

- The **enclosing node** is captured as `@definition.X` or `@reference.Y` — the capture name
  becomes the tag's `Kind`, verbatim.
- The **identifier** is captured as `@name` — its text becomes the tag's `Name`, and its span
  becomes the tag's `NameRange`.

Two fallback rules apply: a match with no `@definition.*`/`@reference.*` capture is dropped
entirely, and a match with a kind capture but no `@name` still produces a tag, whose `Name` falls
back to the full text of the captured node's range.

The kind vocabulary is open — `definition.function`, `definition.method`, `definition.class`,
`definition.type`, `definition.constant`, `reference.call`, `reference.implementation`, or
whatever your query emits. gotreesitter does not validate kinds against a fixed list.

## The output

```go
type Tag struct {
    Kind      string // "definition.function", "reference.call", ...
    Name      string // the captured symbol text
    Range     Range  // full span of the tagged node
    NameRange Range  // span of the @name capture
}
```

`Range` bundles byte offsets and `Point` (row/column) pairs, so a tag is directly usable for both
index storage and editor UI. Definition-versus-reference is the `Kind` prefix — there is no
separate boolean field. Filter with `strings.HasPrefix(t.Kind, "definition.")` or match the full
kind strings you care about. There is no doc-comment field either. Upstream's tags CLI extracts
adjacent doc comments, but the library `Tagger` here does not — if you need doc text, walk from
the tagged node to its preceding sibling comment through the
[Node API](/docs/syntax-trees-and-nodes).

## Three ways to run it

- **`Tag(source []byte) []Tag`** — parse and tag in one call. Use this as the everyday entry
  point.
- **`TagTree(tree *Tree) []Tag`** — tag a tree you already have. If you are highlighting,
  linting, and tagging the same file, parse once and share the tree instead of paying for three
  parses.
- **`TagIncremental(source, oldTree) ([]Tag, *Tree)`** — the editor path. It follows the same
  edit-first contract as everything else in the engine: call `oldTree.Edit(...)` with the
  [`InputEdit`](/docs/incremental-parsing), then `TagIncremental` returns the full new tag set
  plus the new tree, which you own. Release the old handle even when the returned pointer is the same.

All three have UTF-16 mirrors for LSP-shaped callers — `TagUTF16`, `TagUTF16Bytes`,
`TagTreeUTF16`, `TagIncrementalUTF16`, `TagIncrementalUTF16Bytes` — returning `UTF16Tag` with
code-unit coordinates.

Like the highlighter, languages with a custom lexer bridge need their token source wired through:
the option is `WithTaggerTokenSourceFactory`, and the registry's two-argument
`LangEntry.TokenSourceFactory` adapts with the same closure pattern shown on the
[syntax highlighting](/docs/syntax-highlighting) page.

## The lightweight alternative

For "give me the definitions in this file" without any query at all, the engine also offers a
pair of one-pass helpers: `gts.ExtractDefinitionSpans(tree) []DefinitionSpan` and
`gts.ExtractCalls(tree) []CallRef`. They walk the tree once with hard-coded knowledge of common
declaration and call shapes, and they return compact language-neutral records (`Lang`, `Kind`,
`Name`, and byte spans for the node and the name). They are deliberately conservative: they skip
unknown languages and shapes instead of guessing, and they are not query-configurable. Reach for
them in batch-indexing tools where you want the cheap 90%, and reach for the `Tagger` when you
want control over what counts as a symbol.

## Zero-`*Node`-header fast paths and `FactProgram`

In `v1.0.0-rc.1`, `FactProgram`, `ExtractCodeUnderstanding`, `ExtractDefinitionSpans`,
`ExtractCalls`, `ExtractHeritage`, `EnclosingDefinition`, `ExtractImports`, `Tagger.TagTree`,
and `Outliner.OutlineTree` traverse parsed `internal/ccore` trees directly through
`ccore.NodeReader` without interning public `*Node` wrapper headers, cutting geomean latency by
**45%** and `FactProgramGo` by **78%** ([#1936](https://github.com/odvcencio/gotreesitter/pull/1936)).

`FactProgram` extracts definitions, calls, heritage, and imports in one tree traversal.
`ExtractInto(tree, dst)` replaces the destination contents and reuses its slices:

```go
program, err := gts.NewFactProgram(lang, gts.FactAll)
if err != nil {
    log.Fatal(err)
}
var facts gts.FactSet
program.ExtractInto(tree, &facts)
```

Use trees built with the same `Language` value as the program. A nil program, invalid tree,
or language mismatch clears the destination but retains its capacity. A nil destination does
nothing. Copy result slices before the next extraction if you need to retain them.
Use a separate destination for each concurrent extraction. Assign `gts.FactSet{}` to release
retained storage. See the [source contract](https://github.com/odvcencio/gotreesitter/blob/v0.55.1/fact_program.go).

## Compile-checked example

```go title=main.go
package main

import (
	"fmt"
	"strings"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	src := []byte("package main\n\nfunc Add(a, b int) int { return a + b }\nfunc main() { Add(1, 2) }\n")

	entry := grammars.DetectLanguage("main.go")
	lang := entry.Language()

	tagger, err := gts.NewTagger(lang, grammars.ResolveTagsQuery(*entry))
	if err != nil {
		panic(err)
	}

	for _, t := range tagger.Tag(src) {
		role := "ref"
		if strings.HasPrefix(t.Kind, "definition.") {
			role = "def"
		}
		fmt.Printf("%s %-20s %-6s line %d\n", role, t.Kind, t.Name, t.NameRange.StartPoint.Row+1)
	}
}
```

```text
def definition.function  Add    line 3
def definition.function  main   line 4
ref reference.call       Add    line 4
```

A symbol index for a whole repository is this loop plus file walking: detect the language per
file, resolve (or supply) its tags query, tag, and store `(Kind, Name, path, NameRange)` tuples.
Definitions become your jump-to-definition table; references become find-all-references.

## Next steps

- [Syntax Highlighting](/docs/syntax-highlighting) — the same construction pattern producing
  styled ranges instead of symbols; the two share trees through `TagTree`.
- [Queries](/docs/queries) — the pattern language for writing a better tags query than the
  inferred one.
- [Incremental Parsing](/docs/incremental-parsing) — the edit contract behind
  `TagIncremental`.
- [Languages](/docs/languages) — `LangEntry`, `DetectLanguage`, and registering your own
  entry with an explicit `TagsQuery`.
