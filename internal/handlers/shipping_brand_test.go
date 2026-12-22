package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/loganlanou/logans3d-v4/internal/brand"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShippingRatesUSOnlyBrand(t *testing.T) {
	brand.Set(brand.KeyIronPine)
	t.Cleanup(func() { brand.Set(brand.KeyLogans3D) })

	rates := func(country string) string {
		body := `{"ship_to":{"postal_code":"12345","country_code":"` + country + `"}}`
		req := httptest.NewRequest(http.MethodPost, "/api/shipping/rates", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		err := (&ShippingHandler{}).GetShippingRates(echo.New().NewContext(req, httptest.NewRecorder()))
		require.Error(t, err)
		return err.Error()
	}

	assert.Contains(t, rates("CA"), "United States only")
	// US addresses get past the check and fail later, on the missing cart session.
	assert.NotContains(t, rates("US"), "United States only")
}
