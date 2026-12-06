package docs

import (
	"sort"
	"strconv"
	"strings"

	"m31labs.dev/gosx/content"
)

// docsNavGroupOrder fixes the sidebar section order and is the grouping key
// each content/docs/*.md file's frontmatter `nav_group` must match. A doc
// whose frontmatter nav_group doesn't match one of these lands in a
// trailing "More" section instead of silently disappearing from the nav.
//
// These keys are left exactly as the content frontmatter already has them
// docsNavGroupLabels below maps each key to its current sidebar `.navsec`
// label: "Start here", "Guides", "Grammar authoring", "Reference", and
// "Project".
var docsNavGroupOrder = []string{
	"Introduction",
	"Using the Parser",
	"Languages",
	"Internals",
	"Project",
}

var docsNavGroupLabels = map[string]string{
	"Introduction":     "Start here",
	"Using the Parser": "Guides",
	"Languages":        "Grammar authoring",
	"Internals":        "Reference",
	"Project":          "Project",
}

// docsNavDotPalette is public/docs.css's 8-color `.ndot` palette
// (.c-violet/.c-blue/.c-cyan/.c-green/.c-yellow/.c-orange/.c-red/.c-pink).
// It's the deterministic fallback for any doc slug missing from
// docsNavDotColors, so a new content/docs/*.md page always gets a dot
// color instead of an empty class.
var docsNavDotPalette = []string{
	"c-violet", "c-blue", "c-cyan", "c-green", "c-yellow", "c-orange", "c-red", "c-pink",
}

// docsNavDotColors assigns each shipped docs page a palette color for its
// sidebar `.ndot`, chosen to stay visually distinct within each section.
var docsNavDotColors = map[string]string{
	"introduction":             "c-pink",
	"getting-started":          "c-yellow",
	"distribution":             "c-cyan",
	"syntax-trees-and-nodes":   "c-blue",
	"tree-cursors":             "c-cyan",
	"queries":                  "c-violet",
	"incremental-parsing":      "c-green",
	"syntax-highlighting":      "c-orange",
	"code-navigation":          "c-red",
	"language-injection":       "c-pink",
	"parser-engines":           "c-blue",
	"languages":                "c-cyan",
	"authoring-languages":      "c-violet",
	"external-scanners":        "c-red",
	"recovery-and-correctness": "c-violet",
	"performance":              "c-blue",
	"architecture":             "c-orange",
	"playground":               "c-orange",
	"contributing":             "c-green",
	"migrating-from-smacker":   "c-yellow",
	"v1":                       "c-pink",
	"v1-migration":             "c-red",
}

type docsNavLink struct {
	Slug  string
	Label string
	Order int
	Color string
}

// docsPageEyebrowBySlug gives a handful of content/docs/*.md pages explicit
// `.eyebrow` text. Other pages fall back to docsPageEyebrowByGroup below.
var docsPageEyebrowBySlug = map[string]string{
	"getting-started": "Getting Started",
	"languages":       "Explore",
	"playground":      "Playground",
}

// docsPageEyebrowByGroup maps a doc's nav_group to the `.eyebrow` design
// uses for that kind of page (Guide/Reference/Grammar authoring/Project),
// distinct from docsNavGroupLabels' sidebar section headings ("Guides" vs.
// "Guide", etc. — the eyebrow reads as a singular tag on the page itself).
var docsPageEyebrowByGroup = map[string]string{
	"Introduction":     "Introduction",
	"Using the Parser": "Guide",
	"Languages":        "Grammar authoring",
	"Internals":        "Reference",
	"Project":          "Project",
}

// docsPageEyebrow resolves a document's `.eyebrow` tag: an explicit
// per-slug override, else its nav_group's tag, else the group's sidebar
// label, else a plain "Docs" fallback so a new content/docs/*.md page never
// renders an empty eyebrow.
func docsPageEyebrow(doc content.Document) string {
	slug := strings.Trim(strings.TrimSpace(doc.Slug), "/")
	if tag, ok := docsPageEyebrowBySlug[slug]; ok {
		return tag
	}
	group := strings.TrimSpace(doc.Frontmatter["nav_group"])
	if tag, ok := docsPageEyebrowByGroup[group]; ok {
		return tag
	}
	if label := docsNavGroupLabel(group); label != "" {
		return label
	}
	return "Docs"
}

// buildDocsNavGroups reads the loaded docs collection's frontmatter and
// returns the sidebar nav data: groups in docsNavGroupOrder (relabeled via
// docsNavGroupLabels), each sorted by the `order` frontmatter field, each
// item carrying its `.ndot` color. Nothing here is hand-maintained beyond
// the color/label tables above — dropping a new content/docs/*.md file with
// a valid nav_group is enough for it to show up.
func buildDocsNavGroups() []map[string]any {
	docs := docsLibrary.Collection("docs")

	byGroup := make(map[string][]docsNavLink, len(docsNavGroupOrder)+1)
	for i, doc := range docs {
		label := strings.TrimSpace(doc.Frontmatter["title"])
		if label == "" {
			label = doc.Slug
		}
		order, _ := strconv.Atoi(strings.TrimSpace(doc.Frontmatter["order"]))

		group := strings.TrimSpace(doc.Frontmatter["nav_group"])
		if !docsNavGroupKnown(group) {
			group = "More"
		}
		byGroup[group] = append(byGroup[group], docsNavLink{
			Slug:  doc.Slug,
			Label: label,
			Order: order,
			Color: docsNavDotColor(doc.Slug, i),
		})
	}

	names := append([]string(nil), docsNavGroupOrder...)
	if _, ok := byGroup["More"]; ok {
		names = append(names, "More")
	}

	groups := make([]map[string]any, 0, len(names))
	for _, name := range names {
		links := byGroup[name]
		if len(links) == 0 {
			continue
		}
		sort.SliceStable(links, func(i, j int) bool {
			if links[i].Order != links[j].Order {
				return links[i].Order < links[j].Order
			}
			return links[i].Label < links[j].Label
		})
		items := make([]map[string]any, 0, len(links))
		for _, l := range links {
			items = append(items, map[string]any{
				"slug":  l.Slug,
				"label": l.Label,
				"color": l.Color,
			})
		}
		groups = append(groups, map[string]any{
			"name":  docsNavGroupLabel(name),
			"items": items,
		})
	}
	return groups
}

func docsNavGroupKnown(name string) bool {
	for _, candidate := range docsNavGroupOrder {
		if candidate == name {
			return true
		}
	}
	return false
}

func docsNavGroupLabel(name string) string {
	if label, ok := docsNavGroupLabels[name]; ok {
		return label
	}
	return name
}

func docsNavDotColor(slug string, fallbackIndex int) string {
	if color, ok := docsNavDotColors[slug]; ok {
		return color
	}
	return docsNavDotPalette[fallbackIndex%len(docsNavDotPalette)]
}
