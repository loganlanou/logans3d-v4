package utils

import "github.com/loganlanou/logans3d-v4/internal/brand"

// Shipping time messages for items in stock, the same for every brand
const (
	// ShippingTimeInStock is displayed when stock > 0
	ShippingTimeInStock = "Ships in 1-3 days"

	// ShippingTimeInStockShort is the short version for compact displays
	ShippingTimeInStockShort = "1-3 days"
)

// ShippingTimeOutOfStock is displayed when stock = 0 (needs printing). The
// time is set per brand.
func ShippingTimeOutOfStock() string {
	return "Ships in " + ShippingTimeOutOfStockShort()
}

// ShippingTimeOutOfStockShort is the short version for compact displays.
func ShippingTimeOutOfStockShort() string {
	return brand.Current().PrintTime
}

// ShippingTimeMessage returns the appropriate shipping message based on stock
func ShippingTimeMessage(stockQuantity int64) string {
	if stockQuantity > 0 {
		return ShippingTimeInStock
	}
	return ShippingTimeOutOfStock()
}

// ShippingTimeShort returns the short version of shipping time
func ShippingTimeShort(stockQuantity int64) string {
	if stockQuantity > 0 {
		return ShippingTimeInStockShort
	}
	return ShippingTimeOutOfStockShort()
}

// NeedsPrinting returns true if the item needs to be printed (no stock)
func NeedsPrinting(stockQuantity int64) bool {
	return stockQuantity <= 0
}
