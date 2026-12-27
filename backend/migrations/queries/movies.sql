-- name: CreateMovie :exec
INSERT INTO movies (
    id, title, synopsis, duration_minutes, release_date,
    age_rating, poster_url, status, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetMovie :one
SELECT *
FROM movies
WHERE id = $1;

-- name: GetMovieForUpdate :one
SELECT *
FROM movies
WHERE id = $1
FOR UPDATE;

-- name: ListMovies :many
SELECT *
FROM movies
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('search')::text IS NULL OR strpos(lower(title), lower(sqlc.narg('search')::text)) > 0)
  AND (sqlc.narg('genre_slug')::text IS NULL OR EXISTS (
      SELECT 1
      FROM movie_genres mg
      JOIN genres g ON g.id = mg.genre_id
      WHERE mg.movie_id = movies.id AND g.slug = sqlc.narg('genre_slug')::text
  ))
ORDER BY release_date DESC, id DESC
LIMIT @row_limit::bigint OFFSET @row_offset::bigint;

-- name: CountMovies :one
SELECT count(*)
FROM movies
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('search')::text IS NULL OR strpos(lower(title), lower(sqlc.narg('search')::text)) > 0)
  AND (sqlc.narg('genre_slug')::text IS NULL OR EXISTS (
      SELECT 1
      FROM movie_genres mg
      JOIN genres g ON g.id = mg.genre_id
      WHERE mg.movie_id = movies.id AND g.slug = sqlc.narg('genre_slug')::text
  ));

-- name: UpdateMovie :exec
UPDATE movies
SET title = $2,
    synopsis = $3,
    duration_minutes = $4,
    release_date = $5,
    age_rating = $6,
    poster_url = $7,
    status = $8,
    updated_at = $9
WHERE id = $1;

-- name: DeleteMovie :execrows
DELETE FROM movies
WHERE id = $1;

-- name: AddGenresToMovie :exec
INSERT INTO movie_genres (movie_id, genre_id)
SELECT @movie_id::uuid, unnest(@genre_ids::uuid[]);

-- name: RemoveGenresFromMovie :exec
DELETE FROM movie_genres
WHERE movie_id = $1;
