-- +goose Up
CREATE TABLE genres (
    id   uuid PRIMARY KEY,
    slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) <= 50),
    name text NOT NULL CHECK (btrim(name) <> '')
);

-- +goose Down
DROP TABLE genres;
