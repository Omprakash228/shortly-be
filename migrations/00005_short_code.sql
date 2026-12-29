-- +goose Up
-- Alter urls.short_code to 20 characters long
ALTER TABLE urls 
ALTER COLUMN short_code TYPE VARCHAR(20);

-- +goose Down
ALTER TABLE urls 
ALTER COLUMN short_code TYPE VARCHAR(10);