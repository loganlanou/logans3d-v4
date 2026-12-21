package layout

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/loganlanou/logans3d-v4/internal/brand"
)

// maxSearchDescription is about how much of a description Google displays.
const maxSearchDescription = 160

// categoryNouns describes one item from a category, for titles such as
// "Pachycephalosaurus - 3D Printed Dinosaur".
var categoryNouns = map[string]string{
	"dinosaurs": "Dinosaur",
	"dragons":   "Dragon",
	"animals":   "Animal",
	"fidgets":   "Fidget Toy",
	"fantasy":   "Fantasy Figure",
}

// WithPage sets the title and description everywhere they appear: search
// results, Facebook and Twitter cards.
func (pm PageMeta) WithPage(title, description string) PageMeta {
	// Shared pages name the hub brand in their titles; other brands use their own name.
	if b := brand.Current(); !b.IsHub() {
		title = strings.ReplaceAll(title, "Logan's 3D Creations", b.Name)
	}
	pm.Title = title
	pm.OGTitle = title
	pm.TwitterTitle = title
	pm.Description = description
	pm.OGDescription = description
	pm.TwitterDescription = description
	return pm
}

// WithNoIndex keeps the page out of search results.
func (pm PageMeta) WithNoIndex() PageMeta {
	pm.NoIndex = true
	return pm
}

// WithBreadcrumbs adds the Home > Shop > Product trail shown in search results.
func (pm PageMeta) WithBreadcrumbs(items ...BreadcrumbItem) PageMeta {
	bytes, err := json.Marshal(buildBreadcrumbSchema(pm.SiteURL, items))
	if err != nil {
		slog.Error("failed to encode breadcrumbs", "error", err)
		return pm
	}
	pm.BreadcrumbSchemaJSON = string(bytes)
	return pm
}

// applyCategoryWording rewrites the generated title and description with the
// product's category. Text entered in the admin SEO fields is never replaced.
func (pm *PageMeta) applyCategoryWording() {
	if pm.Product == nil || len(pm.Categories) == 0 {
		return
	}
	noun, ok := categoryNouns[pm.Categories[len(pm.Categories)-1].Slug]
	if !ok {
		return
	}

	if pm.Product.SeoTitle.String == "" {
		title := fmt.Sprintf("%s - 3D Printed %s", pm.Product.Name, noun)
		pm.Title = title + " | " + pm.OGSiteName
		pm.OGTitle = title
		pm.TwitterTitle = title
	}

	if pm.Product.SeoDescription.String == "" {
		source := pm.Product.Description.String
		if source == "" {
			source = pm.Product.ShortDescription.String
		}
		pm.Description = productSearchDescription(source, "3D printed "+strings.ToLower(noun), pm.OGSiteName)
		pm.OGDescription = pm.Description
		pm.TwitterDescription = pm.Description
	}
}

// productSearchDescription turns a product description into a search snippet:
// short ones gain a closing sentence, long ones are trimmed at a word.
func productSearchDescription(description, kind, siteName string) string {
	description = strings.Join(strings.Fields(description), " ")
	closing := fmt.Sprintf("%s made by %s in Cadott, Wisconsin.", strings.ToUpper(kind[:1])+kind[1:], siteName)

	if description == "" {
		return closing
	}
	if !strings.ContainsAny(description[len(description)-1:], ".!?") {
		description += "."
	}
	if full := description + " " + closing; len([]rune(full)) <= maxSearchDescription {
		return full
	}
	runes := []rune(description)
	if len(runes) <= maxSearchDescription {
		return description
	}
	cut := string(runes[:maxSearchDescription-1])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:-") + "…"
}
