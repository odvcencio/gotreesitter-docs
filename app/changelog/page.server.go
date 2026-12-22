package changelog

import (
	"embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	docsapp "github.com/odvcencio/gotreesitter-docs/app"
	"github.com/odvcencio/gotreesitter-docs/internal/releasecatalog"
	"m31labs.dev/gosx"
	"m31labs.dev/gosx/route"
	"m31labs.dev/gosx/server"
)

//go:embed page.gsx
var pageSource embed.FS

// known-commits.txt contains changelog SHA references verified against the
// gotreesitter history for the embedded source snapshot in releasecatalog.
// Unknown SHAs stay as inline code in the rendered changelog.
//
//go:embed known-commits.txt
var knownCommitSource string

const repositoryURL = "https://github.com/odvcencio/gotreesitter"

var (
	catalog, catalogErr = releasecatalog.Load()

	pullRequestPattern = regexp.MustCompile(`(?i)\bPRs?\s+#([0-9]+)(?:\s+and\s+#([0-9]+))?`)
	issuePattern       = regexp.MustCompile(`(?i)\bissue\s+#([0-9]+)`)
	commitPattern      = regexp.MustCompile("`([0-9a-f]{7,40})`")
	tagPattern         = regexp.MustCompile(`\bv[0-9]+\.[0-9]+\.[0-9]+(?:-rc\.[0-9]+)?\b`)
	actionsRunPattern  = regexp.MustCompile(`(?i)\brun\s+\x60?([0-9]+)\x60?\b`)
	knownActionsRuns   = map[string]struct{}{"32609724840": {}}
)

func init() {
	docsapp.RegisterStaticDocsPage(
		"Changelog",
		"Explore every GoTreeSitter release, current unreleased work, upgrade impact, and source evidence.",
		"/changelog",
		route.FileModuleOptions{
			Load: loadChangelog,
			Metadata: func(ctx *route.RouteContext, page route.FilePage, data any) (server.Metadata, error) {
				return changelogMetadata(), nil
			},
		},
	)
}

func changelogMetadata() server.Metadata {
	const (
		title       = "Changelog | gotreesitter"
		description = "Explore GoTreeSitter releases, current work, upgrade impact, and source evidence."
	)
	image := server.MediaAsset{
		URL:    docsapp.SiteURL + docsapp.PublicAssetURL("social/changelog.png"),
		Width:  1200,
		Height: 630,
		Alt:    "GoTreeSitter Changelog with an abstract syntax-tree release timeline.",
		Type:   "image/png",
	}
	return server.Metadata{
		Title:        server.Title{Absolute: title},
		Description:  description,
		MetadataBase: docsapp.SiteURL,
		Alternates:   &server.Alternates{Canonical: docsapp.SiteURL + "/changelog"},
		OpenGraph: &server.OpenGraph{
			Type:        "website",
			URL:         docsapp.SiteURL + "/changelog",
			SiteName:    "gotreesitter",
			Title:       title,
			Description: description,
			Images:      []server.MediaAsset{image},
		},
		Twitter: &server.Twitter{
			Card:        "summary_large_image",
			Title:       title,
			Description: description,
			Images:      []server.MediaAsset{image},
		},
	}
}

func loadChangelog(ctx *route.RouteContext, _ route.FilePage) (any, error) {
	if catalogErr != nil {
		return nil, fmt.Errorf("load changelog catalog: %w", catalogErr)
	}
	query := strings.TrimSpace(ctx.Query("q"))
	category := strings.TrimSpace(ctx.Query("category"))
	status := normalizeStatus(ctx.Query("status"))

	filtered := catalog.Filter(releasecatalog.Filter{
		Query:    query,
		Category: category,
		Status:   status,
	})
	releases, resultCount, err := buildReleaseViews(filtered)
	if err != nil {
		return nil, err
	}

	totalEntries := catalogEntryCount(catalog.Releases)
	currentEntries := 0
	if len(catalog.Releases) > 0 {
		currentEntries = catalogEntryCount(catalog.Releases[:1])
	}

	stableVersion := catalog.Source.CurrentStable
	prereleaseVersion := catalog.Source.LatestPrerelease
	var stableDate, prereleaseDate string
	for _, release := range catalog.Releases {
		if stableVersion != "" && release.Tag == stableVersion {
			stableDate = release.Date
		}
		if prereleaseVersion != "" && release.Tag == prereleaseVersion {
			prereleaseDate = release.Date
		}
	}

	return map[string]any{
		"filterForm":           renderFilterForm(query, category, status, catalog.Categories()),
		"hasFilters":           query != "" || category != "" || status != "",
		"query":                query,
		"resultCount":          resultCount,
		"releaseCount":         len(catalog.Releases) - 1,
		"totalEntries":         totalEntries,
		"currentEntries":       currentEntries,
		"latestVersion":        catalog.Source.LatestReleased,
		"latestReleaseURL":     repositoryURL + "/releases/tag/" + catalog.Source.LatestReleased,
		"stableVersion":        stableVersion,
		"stableDate":           stableDate,
		"stableReleaseURL":     repositoryURL + "/releases/tag/" + stableVersion,
		"hasPrerelease":        prereleaseVersion != "",
		"prereleaseVersion":    prereleaseVersion,
		"prereleaseDate":       prereleaseDate,
		"prereleaseReleaseURL": repositoryURL + "/releases/tag/" + prereleaseVersion,
		"earliestVersion":      catalog.Releases[len(catalog.Releases)-1].Tag,
		"earliestDate":         catalog.Releases[len(catalog.Releases)-1].Date,
		"sourceURL":            catalog.Source.URL,
		"sourceCommit":         catalog.Source.Commit[:12],
		"sourceSHA256":         catalog.Source.SHA256,
		"releases":             releases,
		"hasResults":           len(releases) > 0,
		"versionLinks":         buildVersionLinks(),
		"campaignTrail":        campaignTrail(),
	}, nil
}

func normalizeStatus(value string) releasecatalog.Status {
	switch releasecatalog.Status(strings.ToLower(strings.TrimSpace(value))) {
	case releasecatalog.StatusReleased:
		return releasecatalog.StatusReleased
	case releasecatalog.StatusUnreleased:
		return releasecatalog.StatusUnreleased
	default:
		return ""
	}
}

func buildReleaseViews(releases []releasecatalog.Release) ([]map[string]any, int, error) {
	views := make([]map[string]any, 0, len(releases))
	resultCount := 0
	for _, release := range releases {
		fullIndex := catalogReleaseIndex(release.Version)
		sections := make([]map[string]any, 0, len(release.Sections))
		for _, section := range release.Sections {
			introduction, err := docsapp.RenderMarkdownFragmentWithBase(section.IntroductionMarkdown, repositoryURL+"/blob/"+releasecatalog.SourceCommit+"/")
			if err != nil {
				return nil, 0, fmt.Errorf("render %s %s introduction: %w", release.Version, section.Name, err)
			}
			entries := make([]map[string]any, 0, len(section.Entries))
			for _, entry := range section.Entries {
				content, err := docsapp.RenderMarkdownFragmentWithBase(entry.BodyMarkdown, repositoryURL+"/blob/"+releasecatalog.SourceCommit+"/")
				if err != nil {
					return nil, 0, fmt.Errorf(
						"render %s %s line %d: %w",
						release.Version,
						section.Name,
						entry.SourceLine,
						err,
					)
				}
				references := extractReferences(entry.Markdown)
				entries = append(entries, map[string]any{
					"content":     content,
					"references":  references,
					"hasRefs":     len(references) > 0,
					"sourceURL":   sourceLineURL(entry.SourceLine, release.SourcePath),
					"sourceLabel": "Source line " + strconv.Itoa(entry.SourceLine),
				})
				resultCount++
			}
			sections = append(sections, map[string]any{
				"name":            section.Name,
				"introduction":    introduction,
				"hasIntroduction": section.IntroductionMarkdown != "",
				"id":              versionAnchor(release) + "-" + slug(section.Name),
				"color":           categoryColor(section.Name),
				"impact":          sectionImpact(section.Name),
				"entries":         entries,
				"entryCount":      len(entries),
				"sourceURL":       sourceLineURL(section.SourceLine, release.SourcePath),
			})
		}

		narrativeTitle, narrativeBody := releaseNarrative(release)
		trail := historicalTrail(release)
		views = append(views, map[string]any{
			"id":              versionAnchor(release),
			"version":         displayVersion(release),
			"date":            releaseDate(release),
			"status":          string(release.Status),
			"statusLabel":     statusLabel(release),
			"open":            release.Status == releasecatalog.StatusUnreleased || fullIndex == 1,
			"sections":        sections,
			"entryCount":      releaseEntryCount(release),
			"impact":          releaseImpact(release),
			"impactClass":     releaseImpactClass(release),
			"narrativeTitle":  narrativeTitle,
			"narrativeBody":   narrativeBody,
			"hasNarrative":    narrativeBody != "",
			"evidenceURL":     releaseEvidenceURL(release),
			"codeURL":         releaseCodeURL(release, fullIndex),
			"sourceURL":       sourceLineURL(release.SourceLine, release.SourcePath),
			"previous":        adjacentVersion(fullIndex + 1),
			"next":            adjacentVersion(fullIndex - 1),
			"hasPrevious":     fullIndex+1 < len(catalog.Releases),
			"hasNext":         fullIndex > 0,
			"historicalTrail": trail,
			"hasTrail":        len(trail) > 0,
		})
	}
	return views, resultCount, nil
}

func renderFilterForm(query, category string, status releasecatalog.Status, categories []string) gosx.Node {
	categoryOptions := []gosx.Node{optionNode("All categories", "", category == "")}
	for _, name := range categories {
		categoryOptions = append(categoryOptions, optionNode(name, name, category == name))
	}
	statusOptions := []gosx.Node{
		optionNode("Released and unreleased", "", status == ""),
		optionNode("Released only", string(releasecatalog.StatusReleased), status == releasecatalog.StatusReleased),
		optionNode("Unreleased only", string(releasecatalog.StatusUnreleased), status == releasecatalog.StatusUnreleased),
	}
	categorySelectArgs := []any{
		gosx.Attrs(gosx.Attr("class", "change-select"), gosx.Attr("name", "category")),
	}
	for _, option := range categoryOptions {
		categorySelectArgs = append(categorySelectArgs, option)
	}
	statusSelectArgs := []any{
		gosx.Attrs(gosx.Attr("class", "change-select"), gosx.Attr("name", "status")),
	}
	for _, option := range statusOptions {
		statusSelectArgs = append(statusSelectArgs, option)
	}

	return server.Form(
		gosx.Attrs(
			gosx.Attr("class", "change-filters"),
			gosx.Attr("method", "get"),
			gosx.Attr("action", "/changelog"),
			gosx.Attr(server.NavigationFormModeAttr, "get"),
			gosx.Attr("role", "search"),
			gosx.Attr("aria-label", "Filter changelog"),
		),
		gosx.El("label", gosx.Attrs(gosx.Attr("class", "change-field change-query")),
			gosx.El("span", gosx.Attrs(gosx.Attr("class", "change-label")), gosx.Text("Search history")),
			gosx.El("input", gosx.Attrs(
				gosx.Attr("class", "change-input"),
				gosx.Attr("type", "search"),
				gosx.Attr("name", "q"),
				gosx.Attr("value", query),
				gosx.Attr("placeholder", "recovery, scanner, allocation…"),
				gosx.Attr("autocomplete", "off"),
			)),
		),
		gosx.El("label", gosx.Attrs(gosx.Attr("class", "change-field")),
			gosx.El("span", gosx.Attrs(gosx.Attr("class", "change-label")), gosx.Text("Category")),
			gosx.El("select", categorySelectArgs...),
		),
		gosx.El("label", gosx.Attrs(gosx.Attr("class", "change-field")),
			gosx.El("span", gosx.Attrs(gosx.Attr("class", "change-label")), gosx.Text("Release status")),
			gosx.El("select", statusSelectArgs...),
		),
		gosx.El("div", gosx.Attrs(gosx.Attr("class", "change-actions")),
			gosx.El("button",
				gosx.Attrs(gosx.Attr("class", "change-submit"), gosx.Attr("type", "submit")),
				gosx.Text("Explore"),
			),
			server.Link("/changelog",
				gosx.Attrs(gosx.Attr("class", "change-reset")),
				gosx.Text("Reset"),
			),
		),
	)
}

func optionNode(label, value string, selected bool) gosx.Node {
	attrs := []any{gosx.Attr("value", value)}
	if selected {
		attrs = append(attrs, gosx.BoolAttr("selected"))
	}
	return gosx.El("option", gosx.Attrs(attrs...), gosx.Text(label))
}

func catalogEntryCount(releases []releasecatalog.Release) int {
	total := 0
	for _, release := range releases {
		total += releaseEntryCount(release)
	}
	return total
}

func releaseEntryCount(release releasecatalog.Release) int {
	total := 0
	for _, section := range release.Sections {
		total += len(section.Entries)
	}
	return total
}

func catalogReleaseIndex(version string) int {
	for i, candidate := range catalog.Releases {
		if candidate.Version == version {
			return i
		}
	}
	return -1
}

func buildVersionLinks() []map[string]any {
	links := make([]map[string]any, 0, len(catalog.Releases))
	for _, release := range catalog.Releases {
		if releaseEntryCount(release) == 0 {
			continue
		}
		links = append(links, map[string]any{
			"href":    "#" + versionAnchor(release),
			"version": displayVersion(release),
			"status":  string(release.Status),
		})
	}
	return links
}

func versionAnchor(release releasecatalog.Release) string {
	return "release-" + slug(displayVersion(release))
}

func slug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var out strings.Builder
	dash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out.WriteRune(r)
			dash = false
		default:
			if !dash && out.Len() > 0 {
				out.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(out.String(), "-")
}

func displayVersion(release releasecatalog.Release) string {
	if release.Status == releasecatalog.StatusUnreleased {
		return "Unreleased"
	}
	return release.Tag
}

func releaseDate(release releasecatalog.Release) string {
	if release.Status == releasecatalog.StatusUnreleased {
		return "Current main"
	}
	return release.Date
}

func statusLabel(release releasecatalog.Release) string {
	if release.Status == releasecatalog.StatusUnreleased {
		return "Unreleased · may change"
	}
	if release.IsPrerelease() {
		return "Pre-release · immutable"
	}
	return "Released · immutable"
}

func sourceLineURL(line int, sourcePath ...string) string {
	url := catalog.Source.URL
	if len(sourcePath) > 0 && sourcePath[0] != "" {
		url = repositoryURL + "/blob/" + releasecatalog.SourceCommit + "/" + sourcePath[0]
	}
	if line <= 0 {
		return url
	}
	return url + "#L" + strconv.Itoa(line)
}

func releaseEvidenceURL(release releasecatalog.Release) string {
	if release.Status == releasecatalog.StatusUnreleased {
		return catalog.Source.URL
	}
	return repositoryURL + "/releases/tag/" + release.Tag
}

func releaseCodeURL(release releasecatalog.Release, index int) string {
	if release.Status == releasecatalog.StatusUnreleased {
		return repositoryURL + "/compare/" + catalog.Source.LatestReleased + "...HEAD"
	}
	if index >= 0 && index+1 < len(catalog.Releases) {
		older := catalog.Releases[index+1]
		if older.Status == releasecatalog.StatusReleased {
			return repositoryURL + "/compare/" + older.Tag + "..." + release.Tag
		}
	}
	return repositoryURL + "/releases/tag/" + release.Tag
}

func adjacentVersion(index int) map[string]any {
	if index < 0 || index >= len(catalog.Releases) {
		return map[string]any{}
	}
	release := catalog.Releases[index]
	return map[string]any{
		"href":    "#" + versionAnchor(release),
		"version": displayVersion(release),
	}
}

func categoryColor(category string) string {
	switch strings.ToLower(category) {
	case "security":
		return "c-red"
	case "removed":
		return "c-orange"
	case "fixed":
		return "c-green"
	case "performance", "improved":
		return "c-cyan"
	case "added":
		return "c-violet"
	case "changed":
		return "c-yellow"
	case "known issues":
		return "c-pink"
	default:
		return "c-blue"
	}
}

func sectionImpact(category string) string {
	switch strings.ToLower(category) {
	case "security":
		return "Security update"
	case "removed":
		return "Review before upgrading"
	case "changed":
		return "Behavior can change"
	case "known issues":
		return "Known release limit"
	case "fixed":
		return "Defect correction"
	case "performance", "improved":
		return "Runtime efficiency"
	case "added":
		return "New capability"
	default:
		return "Project maintenance"
	}
}

func releaseImpact(release releasecatalog.Release) string {
	priority := map[string]int{
		"security": 7, "removed": 6, "changed": 5, "known issues": 4,
		"fixed": 3, "performance": 2, "improved": 2, "added": 1,
	}
	bestName := "Project maintenance"
	best := 0
	for _, section := range release.Sections {
		if score := priority[strings.ToLower(section.Name)]; score > best {
			best = score
			bestName = sectionImpact(section.Name)
		}
	}
	return bestName
}

func releaseImpactClass(release releasecatalog.Release) string {
	impact := releaseImpact(release)
	switch impact {
	case "Security update":
		return "impact-security"
	case "Review before upgrading":
		return "impact-removed"
	case "Behavior can change", "Known release limit":
		return "impact-review"
	case "Defect correction":
		return "impact-fixed"
	case "Runtime efficiency":
		return "impact-performance"
	case "New capability":
		return "impact-added"
	default:
		return "impact-maintenance"
	}
}

func releaseNarrative(release releasecatalog.Release) (string, string) {
	switch displayVersion(release) {
	case "v1.0.0-rc.4":
		return "Cut cold first-use highlighting 2.8×–8.7×, add HighlightTreeRange, shrink small trees 3×, and eliminate per-call external scanner allocations.",
			"This release candidate cuts cold first-use highlighting by 2.8×–8.7× on GOMAXPROCS=1 (#2131, #2139: Swift 456 → 54 ms and 124 → 66 MB peak RSS, C# 219 → 25 ms, TypeScript 56 → 10.5 ms, Rust 52 → 9.7 ms, Bash 45 → 13.2 ms, Go 13.9 → 4.9 ms) through on-demand per-pattern query analysis and leaner load/validation/config-hash paths. It also introduces Highlighter.HighlightTreeRange and HighlightTreeRangeUTF16 (8 KB slice of a 177 KB Go file in 0.4 ms vs 9 ms), shrinks small-tree pages 3× (1 KB Go tree 328 → 110 KB), matches C descendant lookups in O(depth) time (100k-item list 28 ms → 2 µs, 0 allocs), adds a single-walk query cursor with on-demand node refresh (3.0×–4.6× faster post-edit highlighting; #2136), removes per-call external scanner allocations (8 KB HTML/Bash 12,215/5,479 → 14/11; #2138) while caching scanner lookahead (-27% Bash parse time; #2141), reuses completed query-cursor buffers, caches incremental lex layout sensitivity (#2133), excludes all copyleft grammar assets under gotreesitter_no_copyleft (#2134), adds plain-C baselines across 38 files (#2135), and adds 52-step C edit-session parity (#2140)."
	case "v1.0.0-rc.3":
		return "Ship GTSV3 blobs (-51.5%), persistent CLI serving, overlay views, Canopy split, Ed25519 release receipts, and cross-platform packaging.",
			"This release candidate packs all 206 shipped grammar blobs plus lean.bin into GTSV3 (7.57 MiB, -51.5% vs gob), moves python to internal/tablebuild (178 fresh ts2go / 28 grammargen-owned / 0 stale), moves syntax-fact extraction to Canopy (m31labs.dev/canopy/pkg/facts), and adds layered overlay views, the persistent NDJSON stdio worker (gotreesitter serve, protocol v1), -blob custom grammar loading, batch queries, standalone TagsQuery() across all 206 packages, and 6-platform npm / 8-target PyPI / Rust / browser WASM packaging wired into release.yml. It also ships live offline Ed25519 Hyphae release-receipt verification (cmd/releasegate), CheckpointIncomplete() fail-closed guards across pythonruntime and 16 stateful scanners, D8 error-split C-oracle replay (internal/d8replay), and cross-tool hardening (#2121–#2126)."
	case "v1.0.0-rc.2":
		return "Export standalone HighlightQuery() across all 206 grammar packages.",
			"Every standalone grammars/<name> package now exports HighlightQuery() string returning its resolved built-in highlight query (including .scm overrides and query inheritance) without importing the aggregate grammars catalog, adding zero bytes to binaries that do not call it."
	case "v1.0.0-rc.1":
		return "Make internal/ccore universal, delete the legacy engine, and freeze the v1.0 architecture.",
			"This first v1.0 release candidate deletes the legacy Go parser engine (-268k LOC), makes internal/ccore universal across all 206 built-in grammars (206/206 Fresh, Recover, Incr, and Ranges), custom LoadLanguage/grammargen grammars, and caller TokenSource streams, and trims the root gotreesitter package from 449 to 16 files behind a cmd/facadegen facade over internal/engine and pure-stdlib internal/scanner. Zero-*Node-header ccore.NodeReader fast paths cut consumer latency by 45% geomean (FactProgramGo -78%), lazy per-grammar support registration shrinks standalone grammars/go binaries by 48.8% (8.71 MiB to 4.46 MiB), TinyGo -scheduler=none builds drop to 819 KiB WASM, JS/TS/TSX move to in-repo grammargen ownership with ES2018 tagged template literals, and all 6 W5 typescript/1MB exemptions are retired."
	case "v0.59.0":
		return "Parse all 206 built-in grammars through the certified core.",
			"This release completes core certification across all 206 built-in grammars (50/50 top-50, 100/100 top-100, 30/30 Tier 1), with 206/206 incremental reuse, 118/118 bound Go external scanners, 141/206 included-range parsing, 163/206 error-tree incremental reuse, and 11/206 native ambiguity forests. It retires the frozen compact scheduler, routes public queries and highlighters through internal/query (4.04x geomean speedup), ships Swift 0.7.4 and internal/tablebuild Go DSL custody for 24 owned grammars, and ratchets recovery parity at 79/79 against the C reference runtime. Review the upgrade notes for newly matching C error trees, Go/Swift grammar updates, parse-stop behavior, and planned v1 API removals; one parser can still opt out with SetAdmissionCandidateRoute(false)."
	case "v0.58.0":
		return "Parse 34 grammars through the certified core.",
			"This release serves 34 grammars, among them C, TypeScript, JSON, Python, Rust and Kotlin, through ccore, the C-faithful parser core, by default. Each passed a graduation gate against pinned C for trees and subtree reuse, and against the existing engine for time and memory. Trees for those grammars can differ from v0.57.0 where it differed from C; review the upgrade notes. Other grammars keep production GLR parsing, and one parser can opt out with SetAdmissionCandidateRoute(false). It also adds context-aware and strict LangEntry parsing and fixes a Norg scanner stop. The linked notes give the per-grammar evidence."
	case "v0.57.0":
		return "Parse from the command line and upgrade editor integrations.",
			"This release adds a pure-Go parser command and grammar-entry helpers. It corrects highlight priorities and inheritance, fixes Make, Kotlin, TypeScript and PowerShell parsing, and reduces measured scanner and allocation work. Review the upgrade notes for removed JSON token sources, scanner APIs and command changes. Production GLR parsing remains the default."
	case "v0.56.0":
		return "Reuse certified syntax and expand opt-in code facts.",
			"This release extends certified incremental reuse and keeps fresh verification where history or recovery remains unproven. It adds opt-in declaration, signature and call-argument facts for Go, Python, JavaScript, TypeScript and TSX. It also bounds scanner checkpoint memory and corrects recovery and tree-error handling. The linked notes state each feature's scope and measurement limits."
	case "v0.55.1":
		return "Restore Python speed and correct large C parses.",
			"This patch restores Python parsing speed on files without unpacking. It fixes false C errors beyond the string-call limit. It also reduces Scala alias work and extends the Dart reuse guard. Transient-error incremental trees remain unresolved. The linked notes state the measured results and their limits."
	case "v0.55.0":
		return "Correct Python trees and reduce pathological parse work.",
			"This release fixes Python escape spans and splat binding. It reduces pathological C# election work and bounds Make, HTTP, and Dart work. It also fixes query capture ordering and makes explicit route settings override the admission allowlist. The highlighter route option applies to injected parsers."
	case "v0.54.0":
		return "Production parsing by default, with reuse fixes.",
			"Version 0.54.0 makes compact parsing opt-in through GTS_ADMISSION_CANDIDATE=1. It adds FactProgram.ExtractInto, reduces scanner overhead, and fixes GLR cache invalidation, incremental token-source resume, reuse-budget stops, missing-edit fallback, and YAML error shapes. Groovy incremental calls use a fresh parse. Compact parser graduation remains incomplete."
	case "v0.53.0":
		return "Safer trees, restored speed, and closer C parity.",
			"This release fixes timeout, tree-handle, and incremental-reuse contract faults an audit found. It restores the same-width token-invariant shortcut behind authenticated proofs, so single-byte edits fall to about 127.5 microseconds. The default memory budget now scales with input size, and reserved-word and query-predicate handling match C in more cases. Compact parser graduation remains unfinished."
	case "v0.52.0":
		return "Safer edits with an explicit performance cost.",
			"This release disables the unsafe same-width shortcut while preserving ordinary subtree reuse and no-edit reuse. Recovery optimizations reduce full-parse allocations. The measured single-byte edit becomes about 1,964 times slower. Complete lexical dependency proofs remain required before restoring the shortcut. Compact parser graduation remains unfinished."
	case "v0.50.1":
		return "Single-language builds work again.",
			"Shared lexer helpers had moved into subset-gated files, so a build selecting one grammar could not compile. CI now sweeps every single-language subset build, which is how this class of break gets caught before a release rather than after."
	case "v0.50.0":
		return "The file outline grew to cover most of the language set.",
			"Tags-query coverage rose from 30 languages to 84, and a differential test now checks every resolved query against the official C runtime. TypeScript and TSX also stopped splitting a signed right-shift operator into two generic closers."
	case "v0.49.0":
		return "Compiled fact extraction arrived, and recovery got cheaper.",
			"FactProgram compiles definition, call, heritage, and import work into one pass. Recovery reduced allocations and time across the benchmark fleet, and Lean 4 joined the opt-in grammar set."
	case "v0.48.0":
		return "The parser campaign moved into an immutable release.",
			"The tag adds Swift corpus coverage, route evidence, recovery corrections, and bounded parser improvements."
	case "v0.47.1":
		return "An emergency correction restored valid Go recovery.",
			"Recovery reductions preserve deferred parent links during fresh parses. Complete Go trees survive final materialization. The invariant check still rejects invalid replacements."
	case "v0.47.0":
		return "The graduation campaign became measurable.",
			"This release sealed the full-parse receipts for the production and compact paths. It expanded the recovery evidence. The compact path stayed diagnostic."
	default:
		return "", ""
	}
}

func extractReferences(markdown string) []map[string]any {
	var references []map[string]any
	seen := make(map[string]struct{})
	appendReference := func(label, href, kind string) {
		if _, exists := seen[href]; exists {
			return
		}
		seen[href] = struct{}{}
		references = append(references, map[string]any{
			"label": label,
			"href":  href,
			"kind":  kind,
		})
	}

	for _, match := range pullRequestPattern.FindAllStringSubmatch(markdown, -1) {
		for _, number := range match[1:] {
			if number != "" {
				appendReference("PR #"+number, repositoryURL+"/pull/"+number, "pull request")
			}
		}
	}
	for _, match := range issuePattern.FindAllStringSubmatch(markdown, -1) {
		appendReference("Issue #"+match[1], repositoryURL+"/issues/"+match[1], "issue")
	}
	for _, match := range commitPattern.FindAllStringSubmatch(markdown, -1) {
		if _, verified := verifiedCommitRefs()[match[1]]; verified {
			appendReference("Commit "+match[1], repositoryURL+"/commit/"+match[1], "commit")
		}
	}
	for _, match := range actionsRunPattern.FindAllStringSubmatch(markdown, -1) {
		if _, resolved := knownActionsRuns[match[1]]; resolved {
			appendReference("Run "+match[1], repositoryURL+"/actions/runs/"+match[1], "workflow run")
		}
	}
	for _, span := range tagPattern.FindAllStringIndex(markdown, -1) {
		tag := markdown[span[0]:span[1]]
		if span[1] < len(markdown) && markdown[span[1]] == '-' {
			continue
		}
		if isCatalogReleaseTag(tag) {
			appendReference(tag, repositoryURL+"/releases/tag/"+tag, "release")
		}
	}
	return references
}

func verifiedCommitRefs() map[string]struct{} {
	refs := make(map[string]struct{})
	for _, ref := range strings.Fields(knownCommitSource) {
		refs[ref] = struct{}{}
	}
	return refs
}

func isCatalogReleaseTag(tag string) bool {
	for _, release := range catalog.Releases {
		if release.Tag == tag || release.Version == tag {
			return true
		}
	}
	return false
}

func historicalTrail(release releasecatalog.Release) []map[string]any {
	switch displayVersion(release) {
	case "v0.47.1":
		return []map[string]any{
			trailLink("Issue #490", "Go grammar regression", repositoryURL+"/issues/490"),
			trailLink("PR #495", "Recovery correction", repositoryURL+"/pull/495"),
			trailLink("PR #496", "Emergency release", repositoryURL+"/pull/496"),
		}
	default:
		return nil
	}
}

func campaignTrail() []map[string]any {
	return []map[string]any{
		trailLink("v1.0.0-rc.4", "2.8×–8.7× faster cold highlight, HighlightTreeRange, 3× smaller trees & zero-alloc scanners", repositoryURL+"/releases/tag/v1.0.0-rc.4"),
		trailLink("v1.0.0-rc.3", "GTSV3 (-51.5%), serve worker, overlay, Canopy split & Ed25519 receipts", repositoryURL+"/releases/tag/v1.0.0-rc.3"),
		trailLink("v1.0.0-rc.2", "Standalone HighlightQuery() across 206 packages", repositoryURL+"/releases/tag/v1.0.0-rc.2"),
		trailLink("v1.0.0-rc.1", "Universal ccore, legacy deleted, 16-file root facade", repositoryURL+"/releases/tag/v1.0.0-rc.1"),
		trailLink("v0.59.0", "206/206 certified on ccore, internal/query 4.04x", repositoryURL+"/releases/tag/v0.59.0"),
		trailLink("v0.58.0", "First 34 grammars graduated onto ccore", repositoryURL+"/releases/tag/v0.58.0"),
		trailLink("v0.48.0", "Swift corpus and recovery retirement campaign", repositoryURL+"/releases/tag/v0.48.0"),
	}
}

func trailLink(label, description, href string) map[string]any {
	return map[string]any{
		"label":       label,
		"description": description,
		"href":        href,
	}
}
