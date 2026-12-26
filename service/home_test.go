package service

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/loganlanou/logans3d-v4/storage/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHomeShopFirst(t *testing.T) {
	e, svc := setupTestEcho(t)
	ctx := context.Background()
	q := svc.storage.Queries

	for _, id := range []string{"test-full", "test-empty"} {
		_, err := q.CreateCategory(ctx, db.CreateCategoryParams{ID: id, Name: id, Slug: id})
		require.NoError(t, err)
	}
	for i := range maxHomeFeatured + 2 {
		_, err := q.CreateProduct(ctx, db.CreateProductParams{
			ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Test Print %d", i), Slug: fmt.Sprintf("test-print-%d", i), PriceCents: 500,
			CategoryID:  sql.NullString{String: "test-full", Valid: true},
			IsActive:    sql.NullBool{Bool: true, Valid: true},
			IsFeatured:  sql.NullBool{Bool: true, Valid: true},
			IsPremium:   sql.NullBool{Valid: true},
			HasVariants: sql.NullBool{Valid: true},
		})
		require.NoError(t, err)
	}

	rec := seoGet(e, http.MethodGet, "/")
	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, `href="/shop/category/test-full"`)
	assert.NotContains(t, body, "test-empty", "categories without products are hidden")
	assert.Equal(t, maxHomeFeatured, strings.Count(body, `href="/shop/product/`))
}

func TestHomeWithoutProducts(t *testing.T) {
	e, _ := setupTestEcho(t)
	rec := seoGet(e, http.MethodGet, "/")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "Featured products")
}

func TestShippingPageHasNoFixedPrices(t *testing.T) {
	e, _ := setupTestEcho(t)
	rec := seoGet(e, http.MethodGet, "/shipping")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "calculated at checkout")
	assert.NotRegexp(t, `\$\d+\.\d{2} - \$`, rec.Body.String())
}
