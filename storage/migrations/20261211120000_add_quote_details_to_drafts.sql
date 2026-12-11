-- +goose Up
-- Extra details collected by the expanded custom quote form
ALTER TABLE custom_quote_drafts ADD COLUMN phone TEXT;
ALTER TABLE custom_quote_drafts ADD COLUMN business_name TEXT;
ALTER TABLE custom_quote_drafts ADD COLUMN quantity INTEGER;
ALTER TABLE custom_quote_drafts ADD COLUMN needed_by TEXT;
ALTER TABLE custom_quote_drafts ADD COLUMN ship_to TEXT;
ALTER TABLE custom_quote_drafts ADD COLUMN services TEXT;

-- +goose Down
ALTER TABLE custom_quote_drafts DROP COLUMN services;
ALTER TABLE custom_quote_drafts DROP COLUMN ship_to;
ALTER TABLE custom_quote_drafts DROP COLUMN needed_by;
ALTER TABLE custom_quote_drafts DROP COLUMN quantity;
ALTER TABLE custom_quote_drafts DROP COLUMN business_name;
ALTER TABLE custom_quote_drafts DROP COLUMN phone;
