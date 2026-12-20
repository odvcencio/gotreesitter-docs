---
title: Migrating from smacker/go-tree-sitter
description: Move a CGo smacker/go-tree-sitter integration to the native pure-Go gotreesitter v1.0 API.
nav_group: Using the Parser
order: 8
---

gotreesitter does not ship `compat/smacker` shims — migrate directly to the native pure-Go API.
All 206 built-in grammars parse universally on `internal/ccore` with zero CGo and zero C
cross-toolchain required.

## Install

```sh
# Latest published v1.0 release candidate (v1.0.0-rc.3 is prepared on main; or @v0.59.0 for stable)
go get github.com/odvcencio/gotreesitter@v1.0.0-rc.2
```

## Operation mapping

| `smacker/go-tree-sitter` | Native `gotreesitter` (`v1.0`) |
|---|---|
| Select a Go grammar (single-language binary) | `golang "github.com/odvcencio/gotreesitter/grammars/go"` → `golang.Language()` |
| Select a Go grammar (full catalog) | `grammars.GoLanguage()` |
| Create a parser | `gotreesitter.NewParser(lang)` |
| Parse bytes | `parser.Parse(source)` |
| Incremental reparse | `oldTree.Edit(edit)` then `parser.ParseIncremental(newSrc, oldTree)` |
| Read the root | `tree.RootNode()` |
| Read a node type | `node.Type(lang)` |
| Read node text | `node.Text(source)` |
| Find a field | `node.ChildByFieldName(name, lang)` |
| Highlight / tags queries (standalone) | `golang.HighlightQuery()` (`rc.2+`), `golang.TagsQuery()` (`rc.3+`) |
| Release a tree | `tree.Release()` |

The native node API passes `*Language` and `source []byte` where needed instead of storing
redundant pointers on every node. Update callers and verify tree shapes, queries, error inputs,
and incremental edit sequences against your test suite.

See [Getting Started](/docs/getting-started), [Queries](/docs/queries),
[Incremental Parsing](/docs/incremental-parsing), and
[v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) for the complete `v1.0`
contracts.
