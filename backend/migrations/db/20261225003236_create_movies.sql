-- +goose Up
CREATE TABLE movies (
    id               uuid PRIMARY KEY,
    title            text NOT NULL CHECK (btrim(title) <> ''),
    synopsis         text NOT NULL,
    duration_minutes integer NOT NULL CHECK (duration_minutes > 0),
    release_date     date NOT NULL,
    age_rating       text NOT NULL CHECK (age_rating IN ('G', 'PG', 'PG-13', 'R', 'NC-17')),
    poster_url       text,
    status           text NOT NULL CHECK (status IN ('draft', 'coming_soon', 'now_showing', 'ended')),
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL
);

CREATE UNIQUE INDEX movies_title_release_date_key ON movies (lower(title), release_date);
CREATE INDEX movies_status_idx ON movies (status);

CREATE TABLE movie_genres (
    movie_id uuid NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    genre_id uuid NOT NULL REFERENCES genres (id) ON DELETE RESTRICT,
    PRIMARY KEY (movie_id, genre_id)
);

CREATE INDEX movie_genres_genre_id_idx ON movie_genres (genre_id);

-- +goose Down
DROP TABLE movie_genres;
DROP TABLE movies;
