package service

import (
	"strings"
	"testing"
)

func TestCleanQuoteServices(t *testing.T) {
	got := cleanQuoteServices([]string{"assembly", "painting", "branding", "assembly", ""})
	if strings.Join(got, ",") != "branding,assembly" {
		t.Fatalf("cleanQuoteServices = %v, want [branding assembly]", got)
	}
	if got := cleanQuoteServices(nil); len(got) != 0 {
		t.Fatalf("cleanQuoteServices(nil) = %v, want empty", got)
	}
}

func TestLimitText(t *testing.T) {
	if got := limitText("  hello  ", 10); got != "hello" {
		t.Errorf("limitText trim = %q", got)
	}
	if got := limitText("ééééé", 3); got != "ééé" {
		t.Errorf("limitText runes = %q", got)
	}
}

func TestQuoteLabels(t *testing.T) {
	if got := quoteProjectTypeLabel("prototype"); got != "Part or replacement" {
		t.Errorf("legacy project type = %q", got)
	}
	if got := quoteMaterialLabel(""); got != "Not sure, recommend one" {
		t.Errorf("empty material = %q", got)
	}
	if got := formatNeededBy("2027-03-04"); got != "March 4, 2027" {
		t.Errorf("formatNeededBy = %q", got)
	}
	if got := formatNeededBy("soon"); got != "soon" {
		t.Errorf("formatNeededBy invalid = %q", got)
	}
}

func TestBuildQuoteSummary(t *testing.T) {
	got := buildQuoteSummary(quoteSummary{
		ProjectType: "Branded or promotional",
		Quantity:    500,
		Material:    "PLA",
		Extras:      quoteServiceLabels([]string{"branding"}, true),
		NeededBy:    "2027-03-04",
		ShipTo:      "54727",
		Details:     "Keychains with our logo",
	})
	for _, want := range []string{
		"Project Type: Branded or promotional",
		"Quantity: 500",
		"Extras: Logo or text, Design help",
		"Needed By: March 4, 2027",
		"Ship To: 54727",
		"Details: Keychains with our logo",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Budget") || strings.Contains(got, "Size") {
		t.Errorf("summary should leave out empty fields:\n%s", got)
	}
}
