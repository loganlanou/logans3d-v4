-- +goose Up
-- Remembers every previous product/category slug so old links keep working.
-- Triggers record changes, so every code path that edits a slug is covered.

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS slug_redirects (
    entity_type TEXT NOT NULL CHECK (entity_type IN ('product', 'category')),
    old_slug TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (entity_type, old_slug)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS trg_products_slug_redirect
AFTER UPDATE OF slug ON products
WHEN OLD.slug <> NEW.slug
BEGIN
    INSERT OR REPLACE INTO slug_redirects (entity_type, old_slug, entity_id)
    VALUES ('product', OLD.slug, NEW.id);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS trg_categories_slug_redirect
AFTER UPDATE OF slug ON categories
WHEN OLD.slug <> NEW.slug
BEGIN
    INSERT OR REPLACE INTO slug_redirects (entity_type, old_slug, entity_id)
    VALUES ('category', OLD.slug, NEW.id);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS trg_categories_slug_redirect;
DROP TRIGGER IF EXISTS trg_products_slug_redirect;
DROP TABLE IF EXISTS slug_redirects;
