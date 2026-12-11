package service

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/loganlanou/logans3d-v4/storage/db"
)

// maxQuoteQuantity caps the quantity a customer can request on the custom quote form.
const maxQuoteQuantity = 1_000_000

// draftFields holds everything the custom quote form saves to a draft.
type draftFields struct {
	ProjectType  string   `json:"project_type"`
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	BusinessName string   `json:"business_name"`
	Quantity     int64    `json:"quantity"`
	Material     string   `json:"material"`
	Size         string   `json:"size"`
	Color        string   `json:"color"`
	Budget       string   `json:"budget"`
	NeededBy     string   `json:"needed_by"`
	ShipTo       string   `json:"ship_to"`
	Services     []string `json:"-"`
	ServicesCSV  string   `json:"services"`
	Description  string   `json:"description"`
	NeedDesign   bool     `json:"need_design"`
}

var quoteProjectTypes = map[string]string{
	"file":       "Print my 3D file",
	"part":       "Part or replacement",
	"figurine":   "Figurine or collectible",
	"branded":    "Branded or promotional",
	"decorative": "Gift or home decor",
	"custom":     "Something else",
	// Keys used by earlier versions of the form
	"prototype": "Part or replacement",
}

var quoteMaterials = map[string]string{
	"not-sure":     "Not sure, recommend one",
	"pla":          "PLA",
	"petg":         "PETG",
	"abs-asa":      "ABS or ASA",
	"abs":          "ABS",
	"tpu":          "TPU",
	"carbon-fiber": "Carbon fiber",
}

var quoteServices = map[string]string{
	"branding": "Logo or text",
	"assembly": "Assembly",
}

func quoteProjectTypeLabel(key string) string {
	if label, ok := quoteProjectTypes[key]; ok {
		return label
	}
	return key
}

func quoteMaterialLabel(key string) string {
	if key == "" {
		return quoteMaterials["not-sure"]
	}
	if label, ok := quoteMaterials[key]; ok {
		return label
	}
	return key
}

// limitText trims whitespace and cuts s to at most n characters.
func limitText(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n]))
}

// cleanQuoteServices keeps only known service keys, without duplicates, in a stable order.
func cleanQuoteServices(in []string) []string {
	var out []string
	for _, key := range []string{"branding", "assembly"} {
		for _, s := range in {
			if s == key {
				out = append(out, key)
				break
			}
		}
	}
	return out
}

// quoteServiceLabels returns the readable extras for a quote, including design help.
func quoteServiceLabels(services []string, needDesign bool) []string {
	var labels []string
	for _, s := range services {
		labels = append(labels, quoteServices[s])
	}
	if needDesign {
		labels = append(labels, "Design help")
	}
	return labels
}

// formatNeededBy turns a YYYY-MM-DD date into "January 2, 2006", or returns it unchanged.
func formatNeededBy(date string) string {
	if date == "" {
		return ""
	}
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return d.Format("January 2, 2006")
}

type quoteSummary struct {
	ProjectType  string
	BusinessName string
	Quantity     int64
	Material     string
	Size         string
	Color        string
	Extras       []string
	NeededBy     string
	ShipTo       string
	Budget       string
	Details      string
}

// buildQuoteSummary builds the plain-text project description stored with a quote request.
func buildQuoteSummary(q quoteSummary) string {
	lines := []string{
		"Project Type: " + q.ProjectType,
		fmt.Sprintf("Quantity: %d", q.Quantity),
		"Material: " + q.Material,
	}
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, label+": "+value)
		}
	}
	add("Business", q.BusinessName)
	add("Size", q.Size)
	add("Colors", q.Color)
	add("Extras", strings.Join(q.Extras, ", "))
	add("Needed By", formatNeededBy(q.NeededBy))
	add("Ship To", q.ShipTo)
	add("Budget", q.Budget)
	if q.Details != "" {
		lines = append(lines, "", "Details: "+q.Details)
	}
	return strings.Join(lines, "\n")
}

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// saveDraftFields stores the form's fields on a draft. Contact details, extras and design help
// are always saved; material, size, colors, budget and description are saved once the customer
// has reached the details step (includeDetails), since those queries also move current_step forward.
func (s *Service) saveDraftFields(ctx context.Context, draftID string, f draftFields, includeDetails bool) {
	services := f.Services
	if services == nil && f.ServicesCSV != "" {
		services = strings.Split(f.ServicesCSV, ",")
	}
	services = cleanQuoteServices(services)

	quantity := sql.NullInt64{}
	if f.Quantity >= 1 && f.Quantity <= maxQuoteQuantity {
		quantity = sql.NullInt64{Int64: f.Quantity, Valid: true}
	}
	neededBy := limitText(f.NeededBy, 10)
	if _, err := time.Parse("2006-01-02", neededBy); err != nil {
		neededBy = ""
	}

	if err := s.storage.Queries.UpdateDraftStep2(ctx, db.UpdateDraftStep2Params{
		Name:  nullString(limitText(f.Name, 200)),
		Email: nullString(limitText(f.Email, 254)),
		ID:    draftID,
	}); err != nil {
		slog.Error("failed to save draft contact details", "error", err, "draft_id", draftID)
	}

	if err := s.storage.Queries.UpdateDraftDetails(ctx, db.UpdateDraftDetailsParams{
		Phone:        nullString(limitText(f.Phone, 50)),
		BusinessName: nullString(limitText(f.BusinessName, 200)),
		Quantity:     quantity,
		NeededBy:     nullString(neededBy),
		ShipTo:       nullString(limitText(f.ShipTo, 100)),
		Services:     nullString(strings.Join(services, ",")),
		ID:           draftID,
	}); err != nil {
		slog.Error("failed to save draft details", "error", err, "draft_id", draftID)
	}

	if err := s.storage.Queries.UpdateDraftOptions(ctx, db.UpdateDraftOptionsParams{
		Finishing:  sql.NullInt64{Int64: 0, Valid: true},
		Painting:   sql.NullInt64{Int64: 0, Valid: true},
		Rush:       sql.NullInt64{Int64: 0, Valid: true},
		NeedDesign: sql.NullInt64{Int64: boolToInt64(f.NeedDesign), Valid: true},
		ID:         draftID,
	}); err != nil {
		slog.Error("failed to save draft options", "error", err, "draft_id", draftID)
	}

	if !includeDetails {
		return
	}

	if err := s.storage.Queries.UpdateDraftStep3(ctx, db.UpdateDraftStep3Params{
		Material: nullString(limitText(f.Material, 50)),
		Size:     nullString(limitText(f.Size, 100)),
		Budget:   nullString(limitText(f.Budget, 100)),
		Color:    nullString(limitText(f.Color, 100)),
		ID:       draftID,
	}); err != nil {
		slog.Error("failed to save draft specifications", "error", err, "draft_id", draftID)
	}

	if err := s.storage.Queries.UpdateDraftStep4(ctx, db.UpdateDraftStep4Params{
		Timeline:    sql.NullString{},
		Description: nullString(limitText(f.Description, 5000)),
		ID:          draftID,
	}); err != nil {
		slog.Error("failed to save draft description", "error", err, "draft_id", draftID)
	}
}

// draftResponse is the JSON the custom quote form uses to restore a saved draft.
func draftResponse(draft db.CustomQuoteDraft, files []db.CustomQuoteDraftFile) map[string]interface{} {
	return map[string]interface{}{
		"id":            draft.ID,
		"current_step":  draft.CurrentStep,
		"project_type":  draft.ProjectType.String,
		"name":          draft.Name.String,
		"email":         draft.Email.String,
		"phone":         draft.Phone.String,
		"business_name": draft.BusinessName.String,
		"quantity":      draft.Quantity.Int64,
		"material":      draft.Material.String,
		"size":          draft.Size.String,
		"color":         draft.Color.String,
		"budget":        draft.Budget.String,
		"needed_by":     draft.NeededBy.String,
		"ship_to":       draft.ShipTo.String,
		"services":      draft.Services.String,
		"description":   draft.Description.String,
		"need_design":   draft.NeedDesign.Valid && draft.NeedDesign.Int64 == 1,
		"files":         files,
	}
}
