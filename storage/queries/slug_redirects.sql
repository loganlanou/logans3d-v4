-- name: GetProductSlugRedirect :one
SELECT p.slug
FROM slug_redirects r
JOIN products p ON p.id = r.entity_id
WHERE r.entity_type = 'product' AND r.old_slug = ? AND p.is_active = TRUE;

-- name: GetCategorySlugRedirect :one
SELECT c.slug
FROM slug_redirects r
JOIN categories c ON c.id = r.entity_id
WHERE r.entity_type = 'category' AND r.old_slug = ?;

-- name: UpdateProductSlug :exec
UPDATE products SET slug = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: UpdateCategorySlug :exec
UPDATE categories SET slug = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;
