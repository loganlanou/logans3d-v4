package email

import (
	"testing"

	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderAll(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	add := func(name, html string, err error) {
		require.NoError(t, err, name)
		out[name] = html
	}
	html, err := RenderCustomerOrderEmail(&OrderData{OrderID: "1"})
	add("order", html, err)
	html, err = RenderAdminOrderEmail(&OrderData{OrderID: "1"})
	add("admin order", html, err)
	html, err = RenderContactRequestEmail(&ContactRequestData{ID: "1"})
	add("contact", html, err)
	html, err = RenderAbandonedCartRecovery1Hr(&AbandonedCartData{})
	add("cart 1hr", html, err)
	html, err = RenderAbandonedCartRecovery24Hr(&AbandonedCartData{})
	add("cart 24hr", html, err)
	html, err = RenderAbandonedCartRecovery72Hr(&AbandonedCartData{})
	add("cart 72hr", html, err)
	html, err = RenderWelcomeCouponEmailWithToken(&WelcomeCouponData{PromoCode: "X"}, "tok")
	add("welcome", html, err)
	html, err = RenderQuoteRequestCustomerConfirmation(&QuoteRequestData{ID: "1"})
	add("quote", html, err)
	html, err = RenderQuoteDraftRecoveryEmail(&QuoteDraftRecoveryData{})
	add("draft", html, err)
	return out
}

func TestEmailsUseIronPineBrand(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })

	for name, html := range renderAll(t) {
		assert.Contains(t, html, "Iron Pine Precision", name)
		assert.Contains(t, html, `href="https://www.ironpineprecision.com/contact"`, name)
		assert.NotContains(t, html, "logans3dcreations", name)
		assert.NotContains(t, html, "Logan", name)
		assert.NotContains(t, html, "ZgotmplZ", name)
	}
}

func TestEmailsUseHubBrand(t *testing.T) {
	for name, html := range renderAll(t) {
		assert.Contains(t, html, "Logan&#39;s 3D Creations", name)
		assert.Contains(t, html, `href="mailto:prints@logans3dcreations.com"`, name)
		assert.Contains(t, html, `src="https://www.logans3dcreations.com/public/images/favicon.png"`, name)
		assert.Contains(t, html, "25892 County Highway S, Cadott WI 54727", name)
		assert.NotContains(t, html, "ZgotmplZ", name)
	}
}
