package docs

func Page() Node {
	return <section class="page home-page">
		<section class="home-hero" aria-labelledby="home-title">
			<div class="home-intro">
				<p class="eyebrow">gotreesitter · Go · current v0.59.0 · pre-release v1.0.0-rc.3</p>
				<h1 class="home-title" id="home-title">Read the code. Follow the tree.</h1>
				<p class="home-lede">
					gotreesitter parses Tree-sitter grammars in pure Go — no CGo, no C toolchain. Universal <code>internal/ccore</code> across all 206 grammars, standalone single-language packages, a persistent CLI worker, and native bindings for Node, Python, Rust, WASM, and WASI.
				</p>
				<p class="home-facts">
					Released 2026-12-20 · 206 grammars · 118 Go external scanners · 4 registered token sources · universal ccore · no CGo · MIT
				</p>
			</div>
			<div class="home-parse-heading">
				<span class="section-kicker">A real parse from the pinned runtime</span>
				<h2>Six samples. Source beside its syntax tree.</h2>
			</div>
			{parserDemo()}
			<div class="home-install">
				<div class="home-install-option">
					<span class="install-label">Current release (v0.59.0)</span>
					<div class="install" aria-label="Install gotreesitter v0.59.0">
						<code class="cmd mono" tabindex="0" aria-label="Installation command for current release; scroll horizontally to read the full command"><span class="pr" aria-hidden="true">$ </span>go get github.com/odvcencio/gotreesitter@v0.59.0</code>
					</div>
				</div>
				<div class="home-install-option">
					<span class="install-label">Pre-release (v1.0.0-rc.3)</span>
					<div class="install" aria-label="Install gotreesitter v1.0.0-rc.3">
						<code class="cmd mono" tabindex="0" aria-label="Installation command for pre-release; scroll horizontally to read the full command"><span class="pr" aria-hidden="true">$ </span>go get github.com/odvcencio/gotreesitter@v1.0.0-rc.3</code>
					</div>
				</div>
			</div>
		</section>

		<section class="playground-band" aria-labelledby="playground-band-title">
			<div class="playground-band-copy">
				<span class="section-kicker">Try a parse in your browser</span>
				<h2 id="playground-band-title">206 languages, parsed in your browser; your code never leaves the tab.</h2>
				<p>Open the GoSX playground with a starter sample. Parsing runs in WebAssembly on your device.</p>
			</div>
			<nav class="playground-language-links" aria-label="Open a playground sample">
				<a href="/playground?lang=go" data-gosx-link="true">Go <span aria-hidden="true">↗</span></a>
				<a href="/playground?lang=python" data-gosx-link="true">Python <span aria-hidden="true">↗</span></a>
				<a href="/playground?lang=rust" data-gosx-link="true">Rust <span aria-hidden="true">↗</span></a>
				<a href="/playground?lang=typescript" data-gosx-link="true">TypeScript <span aria-hidden="true">↗</span></a>
				<a href="/playground?lang=json" data-gosx-link="true">JSON <span aria-hidden="true">↗</span></a>
				<a href="/playground?lang=html" data-gosx-link="true">HTML <span aria-hidden="true">↗</span></a>
			</nav>
		</section>

		<section class="home-receipts" aria-labelledby="receipts-title">
			<div class="home-section-heading">
				<h2 class="h2" id="receipts-title">Universal ccore parsing in v1.0.0-rc.3</h2>
				<p>The legacy engine is retired. All 206 built-in grammars (206/206 Fresh, Recover, Incr, Ranges, ErrReuse), custom blobs, and caller token sources parse on <code>internal/ccore</code>.</p>
			</div>
			<div class="receipt-grid">
				<article class="receipt-card">
					<div class="receipt-card-head"><h3>Fresh parses against the CGo binding</h3></div>
					<p>Paired runs on the same locked files, about 2 KiB each. Values are gotreesitter time divided by the time of C called through its Go binding.</p>
					<dl class="receipt-measures">
						<div><dt>JSON</dt><dd>0.43×</dd></div>
						<div><dt>Python</dt><dd>0.44×</dd></div>
						<div><dt>Kotlin</dt><dd>0.38×</dd></div>
					</dl>
					<a href="/docs/performance#certified-core-comparisons" data-gosx-link="true">Inputs and benchmarks <span aria-hidden="true">→</span></a>
				</article>
				<article class="receipt-card">
					<div class="receipt-card-head"><h3>v1.0 engine &amp; consumer wins</h3></div>
					<p>Compact GTSV3 structured grammar blobs, lazy standalone grammar packages, and paired editor workloads.</p>
					<dl class="receipt-measures">
						<div><dt>Shipped grammar blobs</dt><dd>7.57 MiB (-51.5%, GTSV3)</dd></div>
						<div><dt>Standalone binary</dt><dd>4.46 MiB (-48.8%)</dd></div>
						<div><dt>Edit an unread CSS / TOML tree, vs CGo</dt><dd>0.79× / 0.69×</dd></div>
					</dl>
					<a href="/docs/incremental-parsing" data-gosx-link="true">Integrate incremental parsing <span aria-hidden="true">→</span></a>
				</article>
			</div>
		</section>

		<section class="road-strip" aria-labelledby="road-title">
			<div><h2 id="road-title">Upgrading to v1.0 or embedding outside Go?</h2></div>
			<p>Read the <a href="/docs/v1-migration" data-gosx-link="true">v1.0 migration, versioning, and grammar-format guide <span aria-hidden="true">→</span></a> or the <a href="/docs/distribution" data-gosx-link="true">CLI, serve protocol, and multi-language distribution guide <span aria-hidden="true">→</span></a>.</p>
		</section>

		<section class="home-features" aria-labelledby="features-title">
			<div class="home-section-heading">
				<span class="section-kicker">The runtime around the parser</span>
				<h2 class="h2" id="features-title">Tools for working with syntax trees</h2>
			</div>
			<div class="grid3 home-feature-grid">
				<Each as="f" of={features}>
					<article class="feat">
						<div class={"featicon " + f.color} aria-hidden="true">{f.tok}</div>
						<h3>{f.ttl}</h3>
						<p>{f.body}</p>
					</article>
				</Each>
			</div>
		</section>

		<footer class="home-footer">
			<span>gotreesitter · current v0.59.0 · pre-release v1.0.0-rc.3 · MIT</span>
			<a href="/docs/v1-migration" data-gosx-link="true">v1.0 migration <span aria-hidden="true">→</span></a>
			<a href="/docs/distribution" data-gosx-link="true">Distribution <span aria-hidden="true">→</span></a>
			<a href="/docs/performance" data-gosx-link="true">Performance evidence <span aria-hidden="true">→</span></a>
			<a href="/docs/contributing#contributors" data-gosx-link="true">Contributors <span aria-hidden="true">→</span></a>
		</footer>
	</section>
}
