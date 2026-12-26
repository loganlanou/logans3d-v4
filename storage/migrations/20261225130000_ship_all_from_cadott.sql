-- +goose Up
-- UPS and FedEx packages leave from the Cadott storefront, like USPS. Only
-- the storefront street paired with Eau Claire changes, so an origin edited in
-- the admin is kept.
UPDATE shipping_config
SET config_json = json_set(config_json,
    '$.shipping.ship_from_other.city_locality', 'Cadott',
    '$.shipping.ship_from_other.postal_code', '54727')
WHERE json_extract(config_json, '$.shipping.ship_from_other.postal_code') = '54701'
  AND json_extract(config_json, '$.shipping.ship_from_other.city_locality') = 'Eau Claire'
  AND json_extract(config_json, '$.shipping.ship_from_other.address_line1') = '25892 County Highway S';

UPDATE carrier_accounts SET origin_zip = '54727' WHERE origin_zip = '54701';

-- +goose Down
UPDATE carrier_accounts SET origin_zip = '54701' WHERE carrier_type IN ('UPS', 'FedEx');

UPDATE shipping_config
SET config_json = json_set(config_json,
    '$.shipping.ship_from_other.city_locality', 'Eau Claire',
    '$.shipping.ship_from_other.postal_code', '54701')
WHERE json_extract(config_json, '$.shipping.ship_from_other.postal_code') = '54727'
  AND json_extract(config_json, '$.shipping.ship_from_other.city_locality') = 'Cadott'
  AND json_extract(config_json, '$.shipping.ship_from_other.address_line1') = '25892 County Highway S';
