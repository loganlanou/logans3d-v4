package service

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"

	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/loganlanou/logans3d-v4/storage/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Items with no stock are made to order on the fireworks site, with its own
// turnaround. Logan's 3D Creations keeps its wording.
func TestNoStockWordingPerBrand(t *testing.T) {
	e, svc := setupTestEcho(t)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	ctx := context.Background()
	_, err := svc.storage.Queries.CreateCategory(ctx, db.CreateCategoryParams{ID: "trays", Name: "Trays", Slug: "trays"})
	require.NoError(t, err)
	_, err = svc.storage.Queries.CreateProduct(ctx, db.CreateProductParams{
		ID: "tray", Name: "Test Tray", Slug: "test-tray", PriceCents: 1500,
		CategoryID:    sql.NullString{String: "trays", Valid: true},
		StockQuantity: sql.NullInt64{Int64: 0, Valid: true},
		IsActive:      sql.NullBool{Bool: true, Valid: true},
		IsPremium:     sql.NullBool{Valid: true},
		HasVariants:   sql.NullBool{Valid: true},
	})
	require.NoError(t, err)

	_, err = svc.storage.Queries.CreateProductImage(ctx, db.CreateProductImageParams{ID: "img", ProductID: "tray", ImageUrl: "test-tray.png"})
	require.NoError(t, err)

	for _, tc := range []struct{ key, label, notLabel, days string }{
		{brand.KeyLogans3D, "Out of Stock", "Made to Order", "Ships in 4-5 days"},
		{brand.KeyIronPine, "Out of stock", "Made to order", "Ships in 4-5 days"},
		{brand.KeyFireworks, "Made to order", "Out of stock", "Ships in 3-5 days"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			brand.Set(tc.key)
			shop := seoGet(e, http.MethodGet, "/shop")
			require.Equal(t, http.StatusOK, shop.Code)
			assert.Contains(t, shop.Body.String(), tc.label)
			assert.NotContains(t, shop.Body.String(), tc.notLabel)

			product := seoGet(e, http.MethodGet, "/shop/product/test-tray")
			require.Equal(t, http.StatusOK, product.Code)
			assert.Contains(t, product.Body.String(), tc.days)
			if tc.key != brand.KeyLogans3D {
				assert.Contains(t, product.Body.String(), `src="/public/images/products/test-tray.png"`)
			}

			for _, path := range []string{"/faq", "/shipping"} {
				page := seoGet(e, http.MethodGet, path)
				require.Equal(t, http.StatusOK, page.Code)
				assert.Contains(t, page.Body.String(), strings.TrimPrefix(tc.days, "Ships in "), path)
			}
		})
	}
}

// Products with colors keep stock per color, so the grid doesn't show the
// product's own stock.
func TestVariantTileHidesStock(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, svc := setupTestEcho(t)
	_, err := svc.storage.Queries.CreateProduct(context.Background(), db.CreateProductParams{
		ID: "part", Name: "Test Part", Slug: "test-part", PriceCents: 2000,
		StockQuantity: sql.NullInt64{Int64: 0, Valid: true},
		IsActive:      sql.NullBool{Bool: true, Valid: true},
		IsPremium:     sql.NullBool{Valid: true},
		HasVariants:   sql.NullBool{Bool: true, Valid: true},
	})
	require.NoError(t, err)

	body := seoGet(e, http.MethodGet, "/shop").Body.String()
	assert.Contains(t, body, "Test Part")
	assert.NotContains(t, body, "Out of stock")
}

// The SKU on the page follows the chosen color and size.
func TestVariantProductShowsChosenSku(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, svc := setupTestEcho(t)
	ctx := context.Background()
	q := svc.storage.Queries
	yes := sql.NullBool{Bool: true, Valid: true}
	_, err := q.CreateCategory(ctx, db.CreateCategoryParams{ID: "parts", Name: "Parts", Slug: "parts"})
	require.NoError(t, err)
	_, err = q.CreateProduct(ctx, db.CreateProductParams{
		ID: "part", Name: "Part", Slug: "part", PriceCents: 2000,
		CategoryID:  sql.NullString{String: "parts", Valid: true},
		Sku:         sql.NullString{String: "PARENT", Valid: true},
		IsActive:    yes,
		IsPremium:   sql.NullBool{Valid: true},
		HasVariants: yes,
	})
	require.NoError(t, err)
	_, err = q.CreateProductStyle(ctx, db.CreateProductStyleParams{ID: "style", ProductID: "part", Name: "Black", IsPrimary: yes})
	require.NoError(t, err)
	_, err = q.UpsertProductSizeConfig(ctx, db.UpsertProductSizeConfigParams{ID: "config", ProductID: "part", SizeID: "size_small", IsEnabled: yes})
	require.NoError(t, err)
	_, err = q.CreateProductSku(ctx, db.CreateProductSkuParams{ID: "sku", ProductID: "part", ProductStyleID: "style", SizeID: "size_small", Sku: "PART-BLACK", IsActive: yes})
	require.NoError(t, err)

	body := seoGet(e, http.MethodGet, "/shop/product/part").Body.String()
	assert.Contains(t, body, "PART-BLACK")
	assert.Contains(t, body, "selectedSize.sku")
	assert.Contains(t, body, `data-fallback="PARENT"`)
}
