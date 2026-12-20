---
title: Getting Started
description: Try gotreesitter in the browser, then parse and inspect your first file in Go.
nav_group: Introduction
order: 2
layout: steps
---

Start in the [browser playground](/playground): choose Go, edit the sample, and inspect its
syntax tree. You can try a grammar before installing anything.

## Requirements

You need Go 1.22.0 or newer (`go.mod` specifies `go 1.22.0`, zero third-party runtime
dependencies). Confirm the minimum in
[go.mod](https://github.com/odvcencio/gotreesitter/blob/main/go.mod).

## Install

Install the latest published v1.0 release candidate (`v1.0.0-rc.2`; `v1.0.0-rc.3` is prepared
on `main` and pending tag publication) or the current stable release (`v0.59.0`):

```sh
# Latest published v1.0 release candidate (universal ccore, legacy engine removed)
go get github.com/odvcencio/gotreesitter@v1.0.0-rc.2

# Current stable release
go get github.com/odvcencio/gotreesitter@v0.59.0
```

You get the parser and all 206 built-in grammars in the same module. For single-language
binaries, import `github.com/odvcencio/gotreesitter/grammars/<name>` directly so the Go linker
only embeds that one grammar (~4.46 MiB vs 8.71 MiB, with `Language()`, `HighlightQuery()`, and
`TagsQuery()`). Looking for the CLI, Node, Python, Rust, browser WASM, or WASI instead? See
[CLI, Serve Protocol & Distribution](/docs/distribution).

> [!TIP] Upgrading from `v0.59.0`?
> Most standard callers need zero code changes. See
> [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) for the complete list of
> retired legacy APIs and [Parser Engines](/docs/parser-engines) for universal `ccore` behavior.

## Parse a Go file

This complete program parses a small Go file and prints its named syntax tree:

```go title=main.go
package main

import (
	"fmt"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	src := []byte("package main\n\nfunc main() {}\n")
	lang := grammars.GoLanguage()
	parser := gts.NewParser(lang)

	tree, err := parser.Parse(src)
	if err != nil {
		panic(err)
	}
	defer tree.Release()

	root := tree.RootNode()
	fmt.Println(root.SExpr(lang))
}
```

```text
(source_file (package_clause (package_identifier)) (function_declaration (identifier) (parameter_list) (block)))
```

You load Go's parse tables with `grammars.GoLanguage` and bind a parser to them with
`NewParser`. `Parse` returns a tree, and `RootNode` gives you its top node. `SExpr` prints named
nodes while leaving punctuation and keywords out; call `Release` when you are done with the tree.

## Read a node

Use `NamedChild` to select the function declaration. This program prints its node type, byte
range, and source text:

```go title=read-node.go
package main

import (
	"fmt"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	src := []byte("package main\n\nfunc main() {}\n")
	lang := grammars.GoLanguage()
	tree, err := gts.NewParser(lang).Parse(src)
	if err != nil {
		panic(err)
	}
	defer tree.Release()

	fn := tree.RootNode().NamedChild(1)
	fmt.Println(fn.Type(lang))
	fmt.Println(fn.StartByte(), fn.EndByte())
	fmt.Println(fn.Text(src))
}
```

```text
function_declaration
14 28
func main() {}
```

You see the declaration name, its byte offsets into `src`, and the source covered by that node.
`Type` uses the language to turn a numeric symbol into a name. `NamedChild` skips punctuation;
`Child` includes every grammar child.

## Walk children

Use `Child` when you want to see keywords and punctuation as well as named nodes:

```go title=walk-children.go
package main

import (
	"fmt"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	src := []byte("package main\n\nfunc main() {}\n")
	lang := grammars.GoLanguage()
	tree, err := gts.NewParser(lang).Parse(src)
	if err != nil {
		panic(err)
	}
	defer tree.Release()

	fn := tree.RootNode().NamedChild(1)
	for i := 0; i < fn.ChildCount(); i++ {
		child := fn.Child(i)
		fmt.Printf("%s named=%v\n", child.Type(lang), child.IsNamed())
	}
}
```

```text
func named=false
identifier named=true
parameter_list named=true
block named=true
```

You see the `func` keyword, followed by three named nodes. Use `NamedChildCount` and `NamedChild`
when you only need the grammar structure.

## Choose a language by filename

When you do not know the language ahead of time, ask the registry to detect it:

```go
entry := grammars.DetectLanguage("main.go")
if entry == nil {
	return
}
lang := entry.Language()
parser := gts.NewParser(lang)
tree, err := parser.Parse(src)
if err != nil {
	panic(err)
}
defer tree.Release()
```

`DetectLanguage` checks registered filenames and extensions. It returns nil when no grammar
matches; `entry.Language()` loads the matching grammar.

## Check for syntax errors

A file with syntax errors can still produce a tree. Check its root node:

```go
tree, err := parser.Parse([]byte("package main\nfunc main( {\n"))
if err != nil {
	panic(err)
}
defer tree.Release()
if tree.RootNode().HasError() {
	fmt.Println("the tree contains a syntax error")
}
```

Errors returned by `Parse` report setup problems. `HasError` reports `ERROR` or `MISSING` nodes in
the parsed tree.

## Keep going

- [CLI, Serve Protocol & Distribution](/docs/distribution) — run gotreesitter from the CLI, Node, Python, Rust, browser WASM, or WASI.
- [Queries](/docs/queries) find nodes by structure and generate typed Go wrappers with `cmd/tsquery`.
- [Incremental Parsing](/docs/incremental-parsing) reuses a previous tree after an edit.
- [Syntax Highlighting](/docs/syntax-highlighting) and [Code Navigation](/docs/code-navigation) use standalone `HighlightQuery()` and `TagsQuery()`.
- [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) covers v1.0 breaking removals and SemVer guarantees.
