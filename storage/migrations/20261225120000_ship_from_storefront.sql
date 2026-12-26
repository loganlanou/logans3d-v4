-- +goose Up
-- Packages ship from the storefront. Only rows still holding the old street
-- address change, so an address edited in the admin is kept.
UPDATE shipping_config
SET config_json = replace(config_json, '25580 County Highway S', '25892 County Highway S')
WHERE config_json LIKE '%25580 County Highway S%';

-- +goose Down
UPDATE shipping_config
SET config_json = replace(config_json, '25892 County Highway S', '25580 County Highway S')
WHERE config_json LIKE '%25892 County Highway S%';
