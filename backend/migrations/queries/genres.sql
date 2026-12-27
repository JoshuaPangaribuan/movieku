-- name: ListGenres :many
SELECT id, slug, name
FROM genres
ORDER BY name;

-- name: ListGenresBySlugs :many
SELECT id, slug, name
FROM genres
WHERE slug = ANY(@slugs::text[])
ORDER BY name;

-- name: ListGenresOfMovies :many
SELECT mg.movie_id, g.id, g.slug, g.name
FROM movie_genres mg
JOIN genres g ON g.id = mg.genre_id
WHERE mg.movie_id = ANY(@movie_ids::uuid[])
ORDER BY g.name;
