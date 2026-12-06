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
	{"tok": "Go", "ttl": "Universal pure-Go ccore", "body": "One C-faithful engine with zero CGo, a 16-file root facade, and stdlib-only runtime dependencies under the MIT license.", "color": "c-cyan"},
	{"tok": "206", "ttl": "206 standalone grammar packages", "body": "The v1.0.0-rc.3 registry includes 206 languages, with 118 Go external scanners and 4 registered token sources. Each grammars/<name> package exports Language(), HighlightQuery(), and TagsQuery().", "color": "c-violet"},
	{"tok": ".scm", "ttl": "Queries, highlighting & tsquery", "body": "Unified internal/query engine, zero-*Node-header fact/tag/outline fast paths, and cmd/tsquery codegen with -blob and -no-validate.", "color": "c-blue"},
	{"tok": "Δ", "ttl": "Incremental & polyglot serve", "body": "206/206 clean incremental reuse and 163/206 error-tree reuse, plus gotreesitter serve powering Node, Python, Rust, WASM, and WASI.", "color": "c-green"},
}
