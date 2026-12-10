package storage

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/loganlanou/logans3d-v4/internal/slug"
	"github.com/loganlanou/logans3d-v4/storage/db"
)

// NormalizeSlugs rewrites product and category slugs that contain characters
// that don't belong in a link, such as "octopus-(large)". Old slugs are saved
// to slug_redirects by database triggers, so existing links redirect.
// It is safe to run on every startup: clean slugs are left alone.
func NormalizeSlugs(ctx context.Context, queries *db.Queries) error {
	products, err := queries.ListAllProducts(ctx)
	if err != nil {
		slog.Error("failed to list products for slug cleanup", "error", err)
		return fmt.Errorf("list products: %w", err)
	}

	taken := make(map[string]bool, len(products))
	for _, p := range products {
		taken[p.Slug] = true
	}
	for _, p := range products {
		clean, changed := cleanSlug(p.Slug, taken)
		if !changed {
			continue
		}
		if err := queries.UpdateProductSlug(ctx, db.UpdateProductSlugParams{Slug: clean, ID: p.ID}); err != nil {
			slog.Error("failed to clean product slug", "error", err, "product_id", p.ID, "slug", p.Slug)
			return fmt.Errorf("update product slug: %w", err)
		}
		slog.Info("cleaned product link", "old", p.Slug, "new", clean)
	}

	categories, err := queries.ListCategories(ctx)
	if err != nil {
		slog.Error("failed to list categories for slug cleanup", "error", err)
		return fmt.Errorf("list categories: %w", err)
	}

	taken = make(map[string]bool, len(categories))
	for _, cat := range categories {
		taken[cat.Slug] = true
	}
	for _, cat := range categories {
		clean, changed := cleanSlug(cat.Slug, taken)
		if !changed {
			continue
		}
		if err := queries.UpdateCategorySlug(ctx, db.UpdateCategorySlugParams{Slug: clean, ID: cat.ID}); err != nil {
			slog.Error("failed to clean category slug", "error", err, "category_id", cat.ID, "slug", cat.Slug)
			return fmt.Errorf("update category slug: %w", err)
		}
		slog.Info("cleaned category link", "old", cat.Slug, "new", clean)
	}

	return nil
}

// cleanSlug returns the normalized slug, adding a number if it is already taken.
func cleanSlug(current string, taken map[string]bool) (string, bool) {
	base := slug.Make(current)
	if base == "" || base == current {
		return current, false
	}
	candidate := base
	for i := 2; taken[candidate]; i++ {
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	taken[candidate] = true
	return candidate, true
}
