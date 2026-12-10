package service

import (
	"context"
	"database/sql"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/loganlanou/logans3d-v4/storage"
	"github.com/loganlanou/logans3d-v4/storage/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seoGet(e *echo.Echo, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func seoProduct(t *testing.T, q *db.Queries, id, name, slug string) {
	t.Helper()
	_, err := q.CreateProduct(context.Background(), db.CreateProductParams{
		ID: id, Name: name, Slug: slug, PriceCents: 500,
		IsActive:   sql.NullBool{Bool: true, Valid: true},
		IsFeatured: sql.NullBool{Valid: true}, IsPremium: sql.NullBool{Valid: true},
		HasVariants: sql.NullBool{Valid: true}, StockQuantity: sql.NullInt64{Int64: 1, Valid: true},
	})
	require.NoError(t, err)
}

func TestSEO_OldProductLinksRedirect(t *testing.T) {
	e, svc := setupTestEcho(t)
	q := svc.storage.Queries
	seoProduct(t, q, "p1", "Octopus (Large)", "octopus-(large)")
	seoProduct(t, q, "p2", "Dinosaur Baby's", "dinosaur-baby's")
	seoProduct(t, q, "p3", "Octopus Large", "octopus-large")

	require.NoError(t, storage.NormalizeSlugs(context.Background(), q))
	require.NoError(t, storage.NormalizeSlugs(context.Background(), q), "must be safe to repeat")

	// The name was already taken, so a number is added rather than failing.
	for old, want := range map[string]string{
		"/shop/product/octopus-(large)":           "/shop/product/octopus-large-2",
		"/shop/product/octopus-%28large%29":       "/shop/product/octopus-large-2",
		"/shop/product/dinosaur-baby's":           "/shop/product/dinosaur-babys",
		"/shop/product/dinosaur-baby%27s?color=1": "/shop/product/dinosaur-babys?color=1",
	} {
		rec := seoGet(e, http.MethodGet, old)
		assert.Equal(t, http.StatusMovedPermanently, rec.Code, old)
		assert.Equal(t, want, rec.Header().Get("Location"), old)
	}
	assert.Equal(t, http.StatusOK, seoGet(e, http.MethodGet, "/shop/product/octopus-large-2").Code)
	assert.Equal(t, http.StatusNotFound, seoGet(e, http.MethodGet, "/shop/product/never-existed").Code)
}

func TestSEO_SitemapAndRobots(t *testing.T) {
	e, svc := setupTestEcho(t)
	seoProduct(t, svc.storage.Queries, "p1", "Owl", "owl")

	rec := seoGet(e, http.MethodGet, "/sitemap.xml")
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), new(struct{})))
	assert.Contains(t, rec.Body.String(), "<loc>https://www.logans3dcreations.com/shop/product/owl</loc>")
	assert.NotContains(t, rec.Body.String(), "/cart")

	rec = seoGet(e, http.MethodGet, "/robots.txt")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Sitemap: https://www.logans3dcreations.com/sitemap.xml")
	assert.Equal(t, http.StatusOK, seoGet(e, http.MethodHead, "/robots.txt").Code)

	assert.Contains(t, seoGet(e, http.MethodGet, "/cart").Body.String(), `content="noindex"`)
	assert.NotContains(t, seoGet(e, http.MethodGet, "/shop").Body.String(), `content="noindex"`)
}
