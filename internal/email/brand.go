package email

import (
	"html/template"
	"strings"
	"time"

	"github.com/loganlanou/logans3d-v4/internal/brand"
)

// brandFuncs gives email templates the current brand's name, links and contact details.
func brandFuncs() template.FuncMap {
	b := brand.Current()
	return template.FuncMap{
		"brandName":    func() string { return b.Name },
		"brandLine":    func() string { return b.EmailLine },
		"brandAddress": func() string { return b.Address },
		"siteURL":      func() string { return b.SiteURL },
		"siteHost":     func() string { return strings.TrimPrefix(b.SiteURL, "https://") },
		"year":         func() int { return time.Now().Year() },
		"logoURL": func() string {
			if b.LogoURL == "" {
				return ""
			}
			return b.URL(b.LogoURL)
		},
		"contactLink": func() template.HTML { return contactLink(b) },
	}
}

// contactLink is the brand's email address, or its contact page when it has none.
func contactLink(b brand.Brand) template.HTML {
	href, text := b.URL("/contact"), "Contact us"
	if b.Email != "" {
		href, text = "mailto:"+b.Email, b.Email
	}
	return template.HTML(`<a href="` + template.HTMLEscapeString(href) +
		`" style="color: #E85D5D; text-decoration: none; font-weight: 600;">` +
		template.HTMLEscapeString(text) + `</a>`)
}
