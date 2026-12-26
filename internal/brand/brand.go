// Package brand describes the storefront brands that run on this codebase.
//
// Each brand runs as its own deployment with its own database. The brand a
// deployment serves is stored in site_config under the "brand" key. The first
// time a database starts without that key, it is set from the SITE_BRAND
// environment variable (default "logans3d").
package brand

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/loganlanou/logans3d-v4/storage/db"
)

const (
	KeyLogans3D  = "logans3d"
	KeyIronPine  = "ironpine"
	KeyFireworks = "fireworks"
)

// Link is a navigation or footer link.
type Link struct {
	Label string
	URL   string
}

// LinkGroup is a titled column of footer links.
type LinkGroup struct {
	Title string
	Links []Link
}

// Social is a social media profile link.
type Social struct {
	Name string // "facebook" or "instagram"
	URL  string
}

// Brand holds everything that differs between the storefront brands.
type Brand struct {
	Key         string
	Name        string
	Blurb       string // short text under the name in the footer
	Description string // default meta description
	SiteURL     string
	Keywords    []string

	// Public contact details. Brands without an email or phone send
	// customers to the contact form instead.
	Email      string
	Phone      string
	Address    string // mailing address in email footers
	EmailLine  string // short line under the name in email headers
	FaviconURL string
	LogoURL    string // image for email headers and search results
	OGImageURL string // default picture when a page is shared

	// Endorsement ties a brand back to the parent company in the footer.
	Endorsement    string
	EndorsementURL string

	// ThemeClass is added to <body> so CSS can restyle the shared pages.
	ThemeClass string
	// FontsURL is an extra stylesheet for the brand's fonts.
	FontsURL string
	// Notice is a short bar shown under the header on every page.
	Notice string

	Nav          []Link
	FooterGroups []LinkGroup
	Socials      []Social

	GoogleAnalyticsID string
	MetaPixelID       string

	EmailPopup         bool
	CheckoutEnabled    bool
	ShipsInternational bool

	// PrintTime is how long an item with no stock takes to print and ship.
	PrintTime string
	// MadeToOrder sells items with no stock as made to order, not out of stock.
	MadeToOrder bool

	// Hidden keeps search engines away from a brand that isn't ready.
	Hidden bool

	// DisabledPaths are pages this brand doesn't have. A path matches when it
	// equals an entry or starts with the entry followed by "/".
	DisabledPaths []string
}

// Pages that only make sense for the Logan's 3D Creations hub.
var hubOnlyPaths = []string{
	"/custom",
	"/api/custom",
	"/capabilities",
	"/wholesale",
	"/brands",
	"/portfolio",
	"/events",
	"/custom-policy",
	"/shop/premium",
}

// Paths that need online checkout.
var checkoutPaths = []string{
	"/cart",
	"/checkout",
	"/api/cart",
	"/api/payment",
}

var profiles = map[string]Brand{
	KeyLogans3D: {
		Key:         KeyLogans3D,
		Name:        "Logan's 3D Creations",
		Blurb:       "Custom 3D printing solutions, educational workshops, and innovative design services.",
		Description: "Custom 3D printed collectibles, dinosaurs, and more",
		SiteURL:     "https://www.logans3dcreations.com",
		Keywords:    []string{"3D printing", "collectibles", "custom", "dinosaurs"},
		Email:       "prints@logans3dcreations.com",
		Phone:       "715-703-3768",
		Address:     "25892 County Highway S, Cadott WI 54727",
		EmailLine:   "Quality 3D Prints & Designs",
		FaviconURL:  "/public/images/favicon.png",
		LogoURL:     "/public/images/favicon.png",
		OGImageURL:  "/public/images/social/default-og.jpg",
		ThemeClass:  "brand-logans3d",
		Nav: []Link{
			{"Shop", "/shop"},
			{"Custom Orders", "/custom"},
			{"Capabilities", "/capabilities"},
			{"Wholesale", "/wholesale"},
			{"Portfolio", "/portfolio"},
			{"About", "/about"},
			{"Contact", "/contact"},
		},
		FooterGroups: []LinkGroup{
			{"Services", []Link{
				{"3D Printed Products", "/shop"},
				{"Custom Orders", "/custom"},
				{"Capabilities", "/capabilities"},
				{"Wholesale", "/wholesale"},
				{"Portfolio", "/portfolio"},
			}},
			{"Support", []Link{
				{"About Us", "/about"},
				{"Our Brands", "/brands"},
				{"FAQ", "/faq"},
				{"Contact", "/contact"},
				{"Shipping & Returns", "/shipping"},
				{"Custom Work Policy", "/custom-policy"},
			}},
			{"Legal", []Link{
				{"Privacy Policy", "/privacy"},
				{"Terms of Service", "/terms"},
			}},
		},
		Socials: []Social{
			{"facebook", "https://www.facebook.com/Logans3D"},
			{"instagram", "https://www.instagram.com/logans3dcreations/"},
		},
		GoogleAnalyticsID:  "G-0DMM8W9JY7",
		MetaPixelID:        "1913191856215416",
		EmailPopup:         true,
		CheckoutEnabled:    true,
		ShipsInternational: true,
		PrintTime:          "4-5 days",
	},
	KeyIronPine: {
		Key:            KeyIronPine,
		Name:           "Iron Pine Precision",
		Blurb:          "3D-printed firearm accessories, designed and made in Wisconsin. No FFL items. Ships within the United States only.",
		Description:    "3D-printed firearm accessories made in Wisconsin: rail covers, magazine releases, grips and more. No FFL items. US shipping only.",
		SiteURL:        "https://www.ironpineprecision.com",
		Keywords:       []string{"firearm accessories", "3D printed", "picatinny rail covers", "magazine release", "foregrip", "made in Wisconsin"},
		EmailLine:      "3D-Printed Firearm Accessories",
		FaviconURL:     "/public/images/ironpine-favicon.svg",
		Endorsement:    "A Logan's 3D Creations company",
		EndorsementURL: "https://www.logans3dcreations.com",
		ThemeClass:     "brand-ironpine",
		FontsURL:       "https://fonts.googleapis.com/css2?family=Oswald:wght@500;600;700&display=swap",
		Notice:         "Online ordering opens soon. Questions or bulk orders? Contact us.",
		Nav: []Link{
			{"Shop", "/shop"},
			{"About", "/about"},
			{"Contact", "/contact"},
		},
		FooterGroups: []LinkGroup{
			{"Shop", []Link{
				{"All Products", "/shop"},
			}},
			{"Support", []Link{
				{"About Us", "/about"},
				{"FAQ", "/faq"},
				{"Contact", "/contact"},
				{"Shipping & Returns", "/shipping"},
			}},
			{"Legal", []Link{
				{"Privacy Policy", "/privacy"},
				{"Terms of Service", "/terms"},
			}},
		},
		CheckoutEnabled:    false,
		ShipsInternational: false,
		PrintTime:          "4-5 days",
		DisabledPaths:      hubOnlyPaths,
	},
	// The fireworks brand has no name yet. Name and SiteURL are placeholders:
	// replace them, and turn off Hidden, before this site goes live.
	KeyFireworks: {
		Key:            KeyFireworks,
		Name:           "Fireworks Accessories",
		Blurb:          "3D-printed fireworks accessories, designed and made in Wisconsin. We don't sell fireworks.",
		Description:    "3D-printed fireworks accessories designed and made in Wisconsin. Accessories only, no fireworks.",
		SiteURL:        "https://fireworks.example.com",
		Keywords:       []string{"fireworks accessories", "3D printed fireworks accessories", "made in Wisconsin"},
		EmailLine:      "3D-Printed Fireworks Accessories",
		FaviconURL:     "/public/images/fireworks-favicon.svg",
		Endorsement:    "A Logan's 3D Creations company",
		EndorsementURL: "https://www.logans3dcreations.com",
		ThemeClass:     "brand-fireworks",
		FontsURL:       "https://fonts.googleapis.com/css2?family=Archivo:wght@400;500;600;700&display=swap",
		Notice:         "Launching in 2027. Questions or bulk orders? Contact us.",
		Nav: []Link{
			{"Shop", "/shop"},
			{"About", "/about"},
			{"Contact", "/contact"},
		},
		FooterGroups: []LinkGroup{
			{"Shop", []Link{
				{"All Products", "/shop"},
			}},
			{"Support", []Link{
				{"About Us", "/about"},
				{"FAQ", "/faq"},
				{"Contact", "/contact"},
				{"Shipping & Returns", "/shipping"},
			}},
			{"Legal", []Link{
				{"Privacy Policy", "/privacy"},
				{"Terms of Service", "/terms"},
			}},
		},
		CheckoutEnabled:    false,
		ShipsInternational: true,
		PrintTime:          "3-5 days",
		MadeToOrder:        true,
		Hidden:             true,
		DisabledPaths:      hubOnlyPaths,
	},
}

var (
	mu      sync.RWMutex
	current = profiles[KeyLogans3D]
)

// Current returns the brand this deployment serves.
func Current() Brand {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// Set makes the given brand key current. Unknown keys fall back to Logan's 3D Creations.
func Set(key string) Brand {
	b, ok := profiles[key]
	if !ok {
		slog.Error("unknown brand, using logans3d", "brand", key)
		b = profiles[KeyLogans3D]
	}
	mu.Lock()
	current = b
	mu.Unlock()
	return b
}

// Load reads the brand from site_config, setting it up from envKey the first
// time a database is started.
func Load(ctx context.Context, q *db.Queries, envKey string) Brand {
	key, err := q.GetSiteConfig(ctx, "brand")
	if err == nil && key != "" {
		return Set(key)
	}

	key = strings.TrimSpace(envKey)
	if key == "" {
		key = KeyLogans3D
	}
	b := Set(key)

	if err := q.SetSiteConfig(ctx, db.SetSiteConfigParams{Key: "brand", Value: b.Key}); err != nil {
		slog.Error("failed to save brand to site_config", "error", err, "brand", b.Key)
		return b
	}

	// A new database starts with Logan's 3D Creations site settings. Replace
	// them with this brand's own.
	if b.Key != KeyLogans3D {
		for k, v := range map[string]string{
			"site_name":        b.Name,
			"site_url":         b.SiteURL,
			"site_description": b.Description,
			"default_og_image": b.OGImageURL,
		} {
			if err := q.SetSiteConfig(ctx, db.SetSiteConfigParams{Key: k, Value: v}); err != nil {
				slog.Error("failed to save brand site setting", "error", err, "key", k)
			}
		}
	}

	slog.Info("brand set up for this database", "brand", b.Key)
	return b
}

// Disabled reports whether path is a page this brand doesn't have.
func (b Brand) Disabled(path string) bool {
	paths := b.DisabledPaths
	if !b.CheckoutEnabled {
		paths = append(append([]string{}, paths...), checkoutPaths...)
	}
	for _, p := range paths {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// BodyClass returns the classes the brand adds to <body>.
func (b Brand) BodyClass() string {
	classes := b.ThemeClass
	if !b.CheckoutEnabled {
		classes = strings.TrimSpace(classes + " checkout-off")
	}
	return classes
}

// URL returns the full public address for a path on this brand's site.
func (b Brand) URL(path string) string {
	return b.SiteURL + path
}

// IsHub reports whether this is the Logan's 3D Creations parent site.
func (b Brand) IsHub() bool {
	return b.Key == KeyLogans3D
}
