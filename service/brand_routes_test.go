package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/stretchr/testify/assert"
)

func TestIronPineRoutes(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, _ := setupTestEcho(t)

	tests := []struct {
		path       string
		wantStatus int
		wantText   string
	}{
		{"/", http.StatusOK, "Firearm accessories, printed tough."},
		{"/about", http.StatusOK, "Built in a Wisconsin print shop"},
		{"/shop", http.StatusOK, "Shop Firearm Accessories | Iron Pine Precision"},
		{"/contact", http.StatusOK, "Bulk or Dealer Order"},
		{"/shipping", http.StatusOK, "within the United States only"},
		{"/terms", http.StatusOK, "legally requires an FFL"},
		{"/privacy", http.StatusOK, "sell your personal information"},
		{"/data-deletion", http.StatusOK, "delete your data"},
		{"/custom", http.StatusNotFound, ""},
		{"/capabilities", http.StatusNotFound, ""},
		{"/wholesale", http.StatusNotFound, ""},
		{"/brands", http.StatusNotFound, ""},
		{"/faq", http.StatusOK, "Do I need an FFL to buy from you?"},
		{"/cart", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantText != "" {
				assert.Contains(t, rec.Body.String(), tt.wantText)
			}
			if rec.Code == http.StatusOK {
				body := rec.Body.String()
				assert.Contains(t, body, "brand-ironpine")
				assert.NotContains(t, body, "G-0DMM8W9JY7", "Logan's analytics must not load on Iron Pine")
				assert.NotContains(t, body, `href="/custom"`)
				assert.NotContains(t, body, "prints@logans3dcreations.com")
				assert.NotContains(t, body, "715-703-3768")
				assert.False(t, strings.Contains(body, "/public/js/cart.js"))
			}
		})
	}
}

func TestIronPineSitemap(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, _ := setupTestEcho(t)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "/wholesale")
	assert.NotContains(t, rec.Body.String(), "/custom")
}

func TestSignupPixelFollowsBrand(t *testing.T) {
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, _ := setupTestEcho(t)

	for key, want := range map[string]bool{brand.KeyLogans3D: true, brand.KeyIronPine: false} {
		brand.Set(key)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sign-up", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, want, strings.Contains(rec.Body.String(), "fbq('init'"), key)
		assert.Equal(t, want, strings.Contains(rec.Body.String(), "1913191856215416"), key)
	}
}

func TestHubContactFormSubjects(t *testing.T) {
	e, _ := setupTestEcho(t)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/contact?subject=wholesale", nil))
	body := rec.Body.String()
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, body, "Workshop Booking")
	assert.Contains(t, body, "Your business name, what you need")
	assert.Regexp(t, `<option value="wholesale"[^>]* selected`, body)
}

func TestFireworksRoutes(t *testing.T) {
	brand.Set(brand.KeyFireworks)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })
	e, _ := setupTestEcho(t)

	tests := []struct {
		path       string
		wantStatus int
		wantText   string
	}{
		{"/", http.StatusOK, "3D-printed gear for fireworks fans."},
		{"/about", http.StatusOK, "Fireworks gear from a Wisconsin print shop"},
		{"/shop", http.StatusOK, "Shop 3D-Printed Fireworks Accessories"},
		{"/contact", http.StatusOK, "Bulk or Store Order"},
		{"/shipping", http.StatusOK, "Customs duties"},
		{"/terms", http.StatusOK, "Fireworks safety"},
		{"/faq", http.StatusOK, "Do you sell fireworks?"},
		{"/privacy", http.StatusOK, "sell your personal information"},
		{"/data-deletion", http.StatusOK, "delete your data"},
		{"/custom", http.StatusNotFound, ""},
		{"/cart", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus != http.StatusOK {
				return
			}
			body := rec.Body.String()
			assert.Contains(t, body, tt.wantText)
			assert.Contains(t, body, "brand-fireworks")
			assert.Contains(t, body, `name="robots" content="noindex"`, "unnamed brand must stay out of search")
			assert.NotContains(t, body, "Iron Pine")
			assert.NotContains(t, body, "irearm")
			assert.NotContains(t, body, "prints@logans3dcreations.com")
			assert.NotContains(t, body, "G-0DMM8W9JY7")
		})
	}
}
