package brand

import (
	"context"
	"testing"

	"github.com/loganlanou/logans3d-v4/storage"
)

func TestDisabled(t *testing.T) {
	hub := profiles[KeyLogans3D]
	ip := profiles[KeyIronPine]

	tests := []struct {
		b    Brand
		path string
		want bool
	}{
		{hub, "/custom", false},
		{hub, "/cart", false},
		{ip, "/custom", true},
		{ip, "/custom/quote", true},
		{ip, "/custom-policy", true},
		{ip, "/customer", false},
		{ip, "/cart", true},
		{ip, "/checkout/success", true},
		{ip, "/api/cart/add", true},
		{ip, "/shop", false},
		{ip, "/shop/product/rail-cover", false},
		{ip, "/shop/premium", true},
		{ip, "/about", false},
	}
	for _, tt := range tests {
		if got := tt.b.Disabled(tt.path); got != tt.want {
			t.Errorf("%s Disabled(%q) = %v, want %v", tt.b.Key, tt.path, got, tt.want)
		}
	}
}

func TestBodyClass(t *testing.T) {
	if got := profiles[KeyLogans3D].BodyClass(); got != "brand-logans3d" {
		t.Errorf("hub BodyClass = %q", got)
	}
	if got := profiles[KeyIronPine].BodyClass(); got != "brand-ironpine checkout-off" {
		t.Errorf("ironpine BodyClass = %q", got)
	}
}

func TestLoad(t *testing.T) {
	t.Cleanup(func() { Set(KeyLogans3D) })
	ctx := context.Background()

	_, q, cleanup, err := storage.NewTestDB()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// A new database takes the brand from the environment and its site settings.
	if b := Load(ctx, q, "ironpine"); b.Key != KeyIronPine {
		t.Fatalf("Load = %q, want ironpine", b.Key)
	}
	if name, _ := q.GetSiteConfig(ctx, "site_name"); name != "Iron Pine Precision" {
		t.Errorf("site_name = %q", name)
	}

	// After that the database wins over the environment.
	if b := Load(ctx, q, "logans3d"); b.Key != KeyIronPine {
		t.Errorf("second Load = %q, want ironpine", b.Key)
	}
	if Current().Key != KeyIronPine {
		t.Errorf("Current = %q", Current().Key)
	}
}

func TestLoadDefaultsToHub(t *testing.T) {
	t.Cleanup(func() { Set(KeyLogans3D) })
	ctx := context.Background()

	_, q, cleanup, err := storage.NewTestDB()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	if b := Load(ctx, q, ""); b.Key != KeyLogans3D {
		t.Fatalf("Load = %q, want logans3d", b.Key)
	}
	if name, _ := q.GetSiteConfig(ctx, "site_name"); name != "Logan's 3D Creations" {
		t.Errorf("site_name = %q", name)
	}
}
