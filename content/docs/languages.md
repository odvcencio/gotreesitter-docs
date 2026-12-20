---
title: Languages
description: The grammars package in depth — the LangEntry registry, loading languages dynamically, and the full 206-grammar catalog.
nav_group: Languages
order: 1
---

[Getting Started](/docs/getting-started) shows the shortest path to a language: call
`grammars.GoLanguage()`, hand it to `gts.NewParser`, and parse. This page is the deep reference
behind that call — the registry those `XLanguage()` functions live in, what a
`*gotreesitter.Language` actually is, how to load one you did not compile in, and the full list of
the 206 grammars gotreesitter ships.

## Loading a built-in language

You have two ways to import a built-in grammar:

1. **Standalone single-language package (`grammars/<name>`, recommended for small binaries)**:
   Every one of the 206 grammars ships as its own package exporting `Language()`,
   `HighlightQuery()` (`v1.0.0-rc.2`), and `TagsQuery()` (`v1.0.0-rc.3`). Because `v1.0`
   registers scanner and table support lazily via `Register<Name>Support()`, a standalone
   `grammars/go` binary drops from **8.71 MiB** to **4.46 MiB** (**-48.8%**), links zero
   unrelated scanners or copyleft grammars, and adds **+0 bytes** for uncalled query helpers:

   ```golang
   import (
   	gts "github.com/odvcencio/gotreesitter"
   	golang "github.com/odvcencio/gotreesitter/grammars/go"
   )

   lang := golang.Language()
   hl, _ := gts.NewHighlighter(lang, golang.HighlightQuery())
   tg, _ := gts.NewTagger(lang, golang.TagsQuery())
   ```

2. **Full aggregate catalog (`grammars`)**: Every embedded grammar also has a matching
   `XLanguage() *gotreesitter.Language` function in the `grammars` package — `GoLanguage()`,
   `PythonLanguage()`, `RustLanguage()`, and so on for all 206 (or 202 permissive-only grammars
   with `-tags gotreesitter_no_copyleft`, excluding `caddy`, `disassembly`, `jq`, and `nim`):

```go
import (
	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

lang := grammars.GoLanguage()
parser := gts.NewParser(lang)

tree, err := parser.Parse([]byte("package main\n\nfunc main() {}\n"))
if err != nil {
	panic(err)
}
fmt.Println(tree.RootNode().Type(lang)) // "source_file"
```

The function name does not always spell the grammar name literally: the `c_sharp` grammar's
loader is `CSharpLanguage()`, following Go naming instead of a literal mirror. If you are not sure
of the exact identifier, do not guess — resolve a `LangEntry` from the registry (next section) and
call its `Language` field instead of hardcoding a function name.

Each `XLanguage()` call is cheap after the first: the loader decompresses the blob once and caches
it, so calling `grammars.GoLanguage()` from multiple goroutines or in a loop does not repeat the
work.

## The registry: `LangEntry` and `AllLanguages`

The `grammars` package keeps every built-in grammar in an internal registry, exposed read-only
through `grammars.AllLanguages() []LangEntry`. Calling it is metadata-only — it does **not**
decompress any blob or build any parse table, so it is safe to call on every request, not just at
startup:

```go
entries := grammars.AllLanguages()
fmt.Println(len(entries)) // 206

for _, e := range entries {
	fmt.Println(e.Name, e.Extensions)
}
```

`LangEntry` (`grammars/registry.go`) is the full record behind each name:

| Field | Type | What it's for |
|---|---|---|
| `Name` | `string` | Canonical grammar name — `"go"`, `"c_sharp"`, `"embedded_template"`. What `AllLanguages`, `Register`, and file detection key on. |
| `Extensions` | `[]string` | File suffixes with the leading dot, e.g. `[".go"]` or `[".js", ".mjs", ".cjs"]` for JavaScript. Feeds `DetectLanguage`. |
| `Shebangs` | `[]string` | Exact shebang-line prefixes to match. Unset on every built-in today — shebang detection instead runs off an internal linguist-interpreter table (`#!/usr/bin/env python3` → `python`), which `DetectLanguageByShebang` also consults. The field is for a language that needs an exact, non-table match. |
| `Language` | `func() *gotreesitter.Language` | The lazy loader: first call decodes the grammar, later calls return the cached result. This is what an `XLanguage()` function like `GoLanguage()` actually is. |
| `GrammarSource` | `GrammarSource` | How the grammar was produced: `"ts2go_blob"` (extracted from upstream C `parser.c`), `"grammargen_blob"` (compiled by gotreesitter and shipped as a blob), or `"grammargen"` (generated at runtime with no embedded blob — how out-of-tree `RegisterExtension` callers typically register). |
| `HighlightQuery` | `string` | The tree-sitter `highlights.scm` text, for syntax-highlighting integrations. |
| `InheritHighlights` | `string` | Parent language whose highlight query gets prepended to this one's (child overrides win). Unset on every built-in; meant for an extension language composing with an existing grammar. |
| `TagsQuery` | `string` | A `tags.scm` query for symbol extraction, when explicitly authored. No built-in ships one explicitly — call `grammars.ResolveTagsQuery(entry)` instead of reading the field directly; it infers a query from the grammar's symbols and caches the result. |
| `TokenSourceFactory` | `func(src []byte, lang *gotreesitter.Language) gotreesitter.TokenSource` | Non-nil only for languages with a hand-written Go token source instead of the DFA lexer (default build: `authzed`, `c`, `cpp`, `java`). Pass its result to `Parser.ParseWithTokenSource`. |
| `Quality` | `ParseQuality` | Reserved for a `full` / `partial` / `none` classification. Every registered entry has it unset (`""`) today — nothing populates it yet, despite the field's doc comment. For a real classification, call `grammars.AuditParseSupport()` instead. |

`AuditParseSupport() []ParseSupport` answers *how* a language will actually parse — DFA lexer,
hand-written token source, or blocked on a missing external scanner — not just that it is
registered. It loads each grammar (so, unlike `AllLanguages`, it is not free) and reports a
`Backend` (`dfa`, `dfa-partial`, `token_source`, `unsupported`) plus a `Reason` for each.

## Finding a language for a file

`DetectLanguage(filename) *LangEntry` — covered in [Getting Started](/docs/getting-started) — is
the function you will use most: it checks exact filenames first (`Dockerfile`, `.bashrc`), then
registered extensions longest-suffix-first, then a large table of extended extensions. Three more
functions round out the toolkit for cases `DetectLanguage` does not cover:

```go
entry := grammars.DetectLanguageByName("golang")           // linguist alias -> "go"
entry  = grammars.DetectLanguageByShebang("#!/usr/bin/env python3\n") // -> "python"
name  := grammars.DisplayName(entry)                        // "Go" / "Python", not "go" / "python"
fmt.Println(name)
```

`DetectLanguageByName` accepts linguist's canonical names and common aliases — `"C++"`, `"cpp"`,
`"Go"`, `"golang"`, `"F#"`, `"fsharp"` all resolve — as well as any of gotreesitter's own grammar
names, and (for extensions registered through `RegisterExtension`) their markdown fence aliases.
`DetectLanguage` also matches multi-dot suffixes longest-first (for example `.d.ts` or `.blade.php`,
[#2113](https://github.com/odvcencio/gotreesitter/pull/2113)).
`DisplayName` runs the inverse direction for UI: it returns the human title for a grammar name,
falling back to title-casing the name itself when no curated entry exists.

## Loading a language dynamically

Everything above assumes the grammar you want is already compiled into your binary. When it is
not — you are building a plugin system, serving grammars to WASM on demand, or shipping a grammar
your own module generated — load a blob at runtime instead:

```go
blob := grammars.BlobByName("python")       // encoded blob; nil if not embedded
lang, err := grammars.LoadLanguage("python", blob)
if err != nil {
	panic(err)
}
tree, err := gts.NewParser(lang).Parse([]byte("x = 1\n"))
if err != nil {
	panic(err)
}
_ = tree
```

`grammars.BlobByName(name string) []byte` returns the same compressed bytes the registry decodes
internally. This is useful for shipping a grammar to a browser-side WASM module or another
process, since every built-in today is blob-backed (`ts2go_blob` or `grammargen_blob`; no
built-in uses the no-blob `grammargen` source).

There are two `LoadLanguage` functions, and the difference matters:

- **`gotreesitter.LoadLanguage(data []byte) (*Language, error)`** (root package) only
  deserializes the blob. It is the only function you need to load a pre-compiled grammar, with no
  other dependency, no `grammargen` import, and no registry.
- **`grammars.LoadLanguage(name string, data []byte) (*gotreesitter.Language, error)`** runs the
  same deserialization, then attaches any external scanner and external-lex-state table
  registered under `name`. Use this one whenever the language has an external scanner — see
  [External Scanners](/docs/external-scanners) — or you will get a `Language` that silently
  cannot recognize its context-sensitive tokens.

Both run the same post-load repair pass (`InferGeneratedRepeatAuxMetadata`); only the `grammars`
loader also attaches scanners. Pick one door and load through it consistently.

Writing and shipping your own grammar this way — with the pipeline that produces the blob in the
first place — is the subject of [Authoring Languages](/docs/authoring-languages).

### Grammar Format v1 metadata and blob certification

Compiled shipped blobs use **GTSV3** (`GTSV3\x00\x00\x01`, **7.57 MiB**, **-51.5%** vs legacy
gob) wrapped in a versioned `GTSVER1\0` header; `lang.BlobInfo()` reports the outer header after
loading and `lang.GrammarBlobSHA256()` reports the content digest. The loader still accepts legacy
gob and headerless blobs and caps decompressed payloads at `64 MiB` (`MaxDecompressedBlobSize`) by
default. See [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration#grammar-format-v1-binary-specification)
for the complete binary layout and safety limits.

Import `github.com/odvcencio/gotreesitter/grammars/runtime` as `grammarruntime`
and call `grammarruntime.DecodeAndCertifyLanguageBlob(name, data)` when loading external bytes
through the built-in repair and certification path. Note that for grammars whose support is
registered lazily in `v1.0`, call `grammarruntime.Register<Name>Support()` (or import
`grammars/<name>`) before loading a standalone blob by name. See
[grammars/runtime/embedded_loader.go](https://github.com/odvcencio/gotreesitter/blob/main/grammars/runtime/embedded_loader.go).

## Why `Type`, `SExpr`, and field lookups take a `*Language`

[Syntax Trees and Nodes](/docs/syntax-trees-and-nodes) covers the `Node` API in full. Here is the
short version of *why* four of its methods — `Type(lang)`, `SExpr(lang)`,
`ChildByFieldName(name, lang)`, `FieldNameForChild(i, lang)` — need a language argument, a
registry detail worth knowing here.

A `Node` never stores its type or field names as strings. It stores a `Symbol` — a `uint16` — and,
per child, a `FieldID`, also a `uint16`. The strings live once, in the `*Language` that produced
them: `Language.SymbolNames []string` and `Language.FieldNames []string`, indexed by those IDs.
`Type(lang)` resolves to exactly `lang.SymbolNames[node.Symbol()]`, unescaped for display. This is
not an arbitrary API choice: `Node` is a fixed 104-byte struct with a size ratchet enforced by a
test (`TestNodeLayoutSizeBudget` in `tree_test.go`), and a syntax tree can hold millions of nodes.
An 8-byte `*Language` pointer on every single one would be pure overhead for information the tree
already carries once, on `Tree.Language()`. The header has fallen from 152 bytes through several
memory releases, but millions of pointer-rich Go nodes still cost more than C's compact subtrees;
the [Performance](/docs/performance) page records the current memory receipts.

In practice you rarely thread `lang` by hand past the initial parse: `tree.Language()` returns the
same `*Language` the tree was parsed with, so `root.Type(tree.Language())` works from any node
descended from that tree, with no need to keep your own reference around.

## Inspecting grammar format metadata and content identity

Every built-in grammar runs C-faithful recovery and parsing universally on `internal/ccore` in
`v1.0` (the legacy `CRecoveryCostCompetitionCapable` and
`CRecoveryCostCompetitionEnabledByDefault` fields were removed in `v1.0.0-rc.1`). To pin or
audit exact grammar tables across upgrades, inspect `lang.Version()`, `lang.BlobInfo()`, and
`lang.GrammarBlobSHA256()` directly on the loaded `*Language`:

```go
entry := grammars.DetectLanguageByName("rust")
lang := entry.Language()
info := lang.BlobInfo()
sum, ok := lang.GrammarBlobSHA256()
fmt.Printf("abi=%d header=%v schema=%d minRuntime=%d hasSum=%v sha256=%x\n",
	lang.Version(), info.HasHeader, info.SchemaVersion, info.MinRuntimeVersion, ok, sum)
```

See [v1.0 Migration, Versioning & Grammar Format](/docs/v1-migration) for the full Grammar
Format v1 specification and pinning contract.

## The full catalog

The [language guide](https://github.com/odvcencio/gotreesitter/blob/main/docs/languages.md)
and [grammar status dashboard](https://github.com/odvcencio/gotreesitter/blob/main/docs/grammar-dashboard.md)
track all **206** registry grammars — **206/206** certified on `internal/ccore` across `Fresh`,
`Recover`, `Incr`, `Ranges`, and `ErrReuse`, with **28** repository-owned via `grammargen` /
`internal/tablebuild` (including `go`, `python`, `swift`, `yaml`, `regex`, `javascript`,
`typescript`, and `tsx`) and **178** mirrored via `ts2go` (**0** stale), plus **118** bound
external scanners. Four languages also register token-source factories (`authzed`, `c`, `cpp`,
and `java`), whose registry helpers use the `table-v1` scan provider on `internal/ccore`. Build
tags (`gotreesitter_no_copyleft`, `grammar_subset`, `grammar_blobs_external`) can change the
registry; inspect `AllLanguages()` for your build.

The default catalog is listed below.

```langlist
ada                csv                forth              json               pem                starlark
agda               cuda               fortran            json5              perl               svelte
angular            cue                fsharp             jsonnet            php                swift
apex               cylc               gdscript           julia              pkl                tablegen
arduino            d                  git_config         just               powershell         tcl
asm                dart               git_rebase         kconfig            prisma             teal
astro              desktop            gitattributes      kdl                prolog             templ
authzed            devicetree         gitcommit          kotlin             promql             textproto
awk                dhall              gitignore          ledger             properties         thrift
bash               diff               gleam              less               proto              tlaplus
bass               disassembly        glsl               linkerscript       pug                tmux
beancount          djot               gn                 liquid             puppet             todotxt
bibtex             dockerfile         go                 llvm               purescript         toml
bicep              dot                godot_resource     lua                python             tsx
bitbake            doxygen            gomod              luau               ql                 turtle
blade              dtd                graphql            make               r                  twig
brightscript       earthfile          groovy             markdown           racket             typescript
c                  ebnf               hack               markdown_inline    regex              typst
c_sharp            editorconfig       hare               matlab             rego               uxntal
caddy              eds                haskell            mermaid            requirements       v
cairo              eex                haxe               meson              rescript           verilog
capnp              elisp              hcl                mojo               robot              vhdl
chatito            elixir             heex               move               ron                vimdoc
circom             elm                hlsl               nginx              rst                vue
clojure            elsa               html               nickel             ruby               wat
cmake              embedded_template  http               nim                rust               wgsl
cobol              enforce            hurl               ninja              scala              wolfram
comment            erlang             hyprlang           nix                scheme             xml
commonlisp         facility           ini                norg               scss               yaml
cooklang           faust              janet              nushell            smithy             yuck
corn               fennel             java               objc               solidity           zig
cpon               fidl               javascript         ocaml              sparql
cpp                firrtl             jinja2             odin               sql
crystal            fish               jq                 org                squirrel
css                foam               jsdoc              pascal             ssh_config
```

That list holds grammar *names* — the registry key and the argument to `DetectLanguageByName`.
Several map to more than one extension (`javascript` covers `.js`, `.mjs`, `.cjs`); a few read
differently from the file type's common name (`c_sharp` for `.cs`, `embedded_template` for ERB).
When in doubt, resolve by filename with `DetectLanguage` instead of guessing the registry name
from the extension.

## Next steps

- [Authoring Languages](/docs/authoring-languages) — bring a grammar that isn't in the 206, without
  forking gotreesitter.
- [External Scanners](/docs/external-scanners) — when a grammar needs hand-written Go lexing, and
  how to port one.
- [Recovery and Correctness](/docs/recovery-and-correctness) — the election model and dated parity boards.
- [Syntax Trees and Nodes](/docs/syntax-trees-and-nodes) — the complete `Node` API.
