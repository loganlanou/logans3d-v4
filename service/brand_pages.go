package service

import (
	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/loganlanou/logans3d-v4/views/fireworks"
	"github.com/loganlanou/logans3d-v4/views/home"
	"github.com/loganlanou/logans3d-v4/views/ironpine"
	"github.com/loganlanou/logans3d-v4/views/layout"
	"github.com/loganlanou/logans3d-v4/views/policy"
)

// brandPage is a brand's own version of a page the hub also has.
type brandPage struct {
	title       string
	description string
	view        func(echo.Context, layout.PageMeta) templ.Component
}

type brandHome struct {
	title string
	view  func(echo.Context, layout.PageMeta, []home.ProductWithImage) templ.Component
}

var brandHomes = map[string]brandHome{
	brand.KeyIronPine:  {"Iron Pine Precision | 3D-Printed Firearm Accessories Made in Wisconsin", ironpine.Home},
	brand.KeyFireworks: {"3D-Printed Fireworks Accessories Made in Wisconsin", fireworks.Home},
}

var brandShopTitles = map[string]string{
	brand.KeyIronPine:  "Shop Firearm Accessories | Iron Pine Precision",
	brand.KeyFireworks: "Shop 3D-Printed Fireworks Accessories",
}

func privacyPage(c echo.Context, meta layout.PageMeta) templ.Component {
	return policy.Page(c, meta, "Privacy Policy", policy.PrivacySections())
}

func deletionPage(c echo.Context, meta layout.PageMeta) templ.Component {
	return policy.Page(c, meta, "Data Deletion Request", policy.DeletionSections())
}

var brandPages = map[string]map[string]brandPage{
	brand.KeyIronPine: {
		"about": {"About | Iron Pine Precision",
			"Iron Pine Precision designs and 3D prints firearm accessories in Wisconsin. No FFL items. US shipping only.", ironpine.About},
		"contact": {"Contact Us | Iron Pine Precision",
			"Questions about a product, an order or a bulk purchase? Contact Iron Pine Precision.", ironpine.Contact},
		"faq": {"FAQ | Iron Pine Precision",
			"Answers about Iron Pine Precision firearm accessories: FFL rules, materials, shipping and returns.", ironpine.FAQ},
		"shipping": {"Shipping & Returns | Iron Pine Precision",
			"Iron Pine Precision ships within the United States only. Read about shipping times and returns.", ironpine.Shipping},
		"terms": {"Terms of Service | Iron Pine Precision",
			"Terms for using the Iron Pine Precision website and buying our firearm accessories.", ironpine.Terms},
		"privacy": {"Privacy Policy | Iron Pine Precision",
			"How Iron Pine Precision collects, uses and protects your information.", privacyPage},
		"data-deletion": {"Data Deletion Request | Iron Pine Precision",
			"How to ask Iron Pine Precision to delete your personal information.", deletionPage},
	},
	brand.KeyFireworks: {
		"about": {"About | Fireworks Accessories",
			"We design and 3D print fireworks accessories in Wisconsin. Accessories only, no fireworks.", fireworks.About},
		"contact": {"Contact Us | Fireworks Accessories",
			"Questions about a fireworks accessory or a bulk order? Contact us.", fireworks.Contact},
		"faq": {"FAQ | Fireworks Accessories",
			"Answers about our 3D-printed fireworks accessories, safety, shipping and returns.", fireworks.FAQ},
		"shipping": {"Shipping & Returns | Fireworks Accessories",
			"Shipping times, shipping outside the United States, and returns.", fireworks.Shipping},
		"terms": {"Terms of Service | Fireworks Accessories",
			"Terms for using this website and buying our fireworks accessories.", fireworks.Terms},
		"privacy": {"Privacy Policy | Fireworks Accessories",
			"How we collect, use and protect your information.", privacyPage},
		"data-deletion": {"Data Deletion Request | Fireworks Accessories",
			"How to ask us to delete your personal information.", deletionPage},
	},
}

// currentBrandPage returns the current brand's own version of a page, if it has one.
func currentBrandPage(name string) (brandPage, bool) {
	page, ok := brandPages[brand.Current().Key][name]
	return page, ok
}
