package service

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/labstack/echo/v4"
	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/loganlanou/logans3d-v4/views/layout"
)

type sitemapImage struct {
	Loc string `xml:"image:loc"`
}

type sitemapURL struct {
	Loc     string        `xml:"loc"`
	LastMod string        `xml:"lastmod,omitempty"`
	Image   *sitemapImage `xml:"image:image,omitempty"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	NS      string       `xml:"xmlns,attr"`
	ImageNS string       `xml:"xmlns:image,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// sitemapStaticPaths are the public pages that search engines should index.
var sitemapStaticPaths = []string{
	"/", "/shop", "/capabilities", "/wholesale", "/brands", "/faq", "/custom", "/portfolio",
	"/about", "/contact",
	"/shipping", "/custom-policy", "/privacy", "/terms",
}

// handleSitemap lists every public page, category and active product.
func (s *Service) handleSitemap(c echo.Context) error {
	ctx := c.Request().Context()
	siteURL := s.siteURL(ctx)

	set := sitemapURLSet{
		NS:      "http://www.sitemaps.org/schemas/sitemap/0.9",
		ImageNS: "http://www.google.com/schemas/sitemap-image/1.1",
	}
	b := brand.Current()
	for _, path := range sitemapStaticPaths {
		if b.Disabled(path) {
			continue
		}
		set.URLs = append(set.URLs, sitemapURL{Loc: layout.BuildAbsoluteURL(siteURL, path)})
	}

	categories, err := s.storage.Queries.ListCategories(ctx)
	if err != nil {
		slog.Error("failed to list categories for sitemap", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to build sitemap")
	}
	for _, category := range categories {
		set.URLs = append(set.URLs, sitemapURL{
			Loc: layout.BuildAbsoluteURL(siteURL, "/shop/category/"+url.PathEscape(category.Slug)),
		})
	}

	products, err := s.storage.Queries.ListProducts(ctx)
	if err != nil {
		slog.Error("failed to list products for sitemap", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to build sitemap")
	}
	for _, product := range products {
		entry := sitemapURL{
			Loc: layout.BuildAbsoluteURL(siteURL, "/shop/product/"+url.PathEscape(product.Slug)),
		}
		if product.UpdatedAt.Valid {
			entry.LastMod = product.UpdatedAt.Time.UTC().Format("2006-01-02")
		}
		if image := s.getProductImageURL(ctx, product); image != "" {
			entry.Image = &sitemapImage{Loc: layout.BuildAbsoluteURL(siteURL, image)}
		}
		set.URLs = append(set.URLs, entry)
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		slog.Error("failed to encode sitemap", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to build sitemap")
	}
	return c.Blob(http.StatusOK, "application/xml; charset=utf-8", append([]byte(xml.Header), body...))
}

// handleRobots tells search engines what to skip and where the sitemap is.
// Cart and account pages stay crawlable so their noindex tag can be seen.
func (s *Service) handleRobots(c echo.Context) error {
	siteURL := s.siteURL(c.Request().Context())
	return c.String(http.StatusOK, fmt.Sprintf(`User-agent: *
Allow: /
Allow: /api/og-image/
Disallow: /admin
Disallow: /api/
Disallow: /checkout/

Sitemap: %s
`, layout.BuildAbsoluteURL(siteURL, "/sitemap.xml")))
}

// siteURL returns the public address of the site from site_config.
func (s *Service) siteURL(ctx context.Context) string {
	value, err := s.storage.Queries.GetSiteConfig(ctx, "site_url")
	if err != nil || value == "" {
		return brand.Current().SiteURL
	}
	return value
}

// redirectOldSlug sends a retired product or category link to its new address.
// It reports false when the slug was never in use.
func (s *Service) redirectOldSlug(c echo.Context, pathPrefix, oldSlug string, lookup func(context.Context, string) (string, error)) (bool, error) {
	if decoded, err := url.PathUnescape(oldSlug); err == nil {
		oldSlug = decoded
	}
	newSlug, err := lookup(c.Request().Context(), oldSlug)
	if err != nil {
		if err != sql.ErrNoRows {
			slog.Error("failed to look up old link", "error", err, "slug", oldSlug)
		}
		return false, nil
	}
	if newSlug == oldSlug {
		return false, nil
	}
	target := pathPrefix + url.PathEscape(newSlug)
	if query := c.Request().URL.RawQuery; query != "" {
		target += "?" + query
	}
	return true, c.Redirect(http.StatusMovedPermanently, target)
}
