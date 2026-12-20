package docs

import (
	"m31labs.dev/gosx"
	"m31labs.dev/gosx/route"
)

func init() {
	RegisterStaticDocsPage(
		"Overview",
		"A pure-Go tree-sitter runtime with 206 built-in grammars, incremental parsing, and no CGo dependency.",
		"/",
		route.FileModuleOptions{
			Bindings: func(ctx *route.RouteContext, page route.FilePage, data any) route.FileTemplateBindings {
				return route.FileTemplateBindings{
					Values: map[string]any{
						"features": landingFeatures,
					},
					Funcs: map[string]any{
						"parserDemo": func() gosx.Node { return landingParserDemoNode(ctx.Nonce()) },
					},
				}
			},
		},
	)
}

// landingFeatures backs the compact feature grid on the landing page.
var landingFeatures = []map[string]any{
	{"tok": "Go", "ttl": "Universal pure-Go ccore", "body": "One C-faithful engine with zero CGo, a 12-file root facade, compact GTSV3 blobs (-51.5%), and stdlib-only runtime dependencies under the MIT license.", "color": "c-cyan"},
	{"tok": "206", "ttl": "206 standalone grammar packages", "body": "The registry includes 206 languages, with 118 Go external scanners and 4 registered token sources (28 grammargen-owned, 178 ts2go, 0 stale). Each grammars/<name> package exports Language(), HighlightQuery(), and TagsQuery().", "color": "c-violet"},
	{"tok": ".scm", "ttl": "Queries, highlighting & tsquery", "body": "Unified internal/query engine, zero-*Node-header tagger/outliner fast paths, and cmd/tsquery codegen with -blob and -no-validate.", "color": "c-blue"},
	{"tok": "Δ", "ttl": "Incremental, overlay & serve", "body": "206/206 clean and error-tree incremental reuse, layered overlay document views, and gotreesitter serve powering Node, Python, Rust, WASM, and WASI.", "color": "c-green"},
}
