-- +goose Up
INSERT INTO genres (id, slug, name) VALUES
    (gen_random_uuid(), 'action', 'Action'),
    (gen_random_uuid(), 'adventure', 'Adventure'),
    (gen_random_uuid(), 'animation', 'Animation'),
    (gen_random_uuid(), 'comedy', 'Comedy'),
    (gen_random_uuid(), 'crime', 'Crime'),
    (gen_random_uuid(), 'documentary', 'Documentary'),
    (gen_random_uuid(), 'drama', 'Drama'),
    (gen_random_uuid(), 'family', 'Family'),
    (gen_random_uuid(), 'fantasy', 'Fantasy'),
    (gen_random_uuid(), 'horror', 'Horror'),
    (gen_random_uuid(), 'musical', 'Musical'),
    (gen_random_uuid(), 'mystery', 'Mystery'),
    (gen_random_uuid(), 'romance', 'Romance'),
    (gen_random_uuid(), 'sci-fi', 'Sci-Fi'),
    (gen_random_uuid(), 'thriller', 'Thriller'),
    (gen_random_uuid(), 'war', 'War');

-- +goose Down
DELETE FROM genres
WHERE slug IN (
    'action',
    'adventure',
    'animation',
    'comedy',
    'crime',
    'documentary',
    'drama',
    'family',
    'fantasy',
    'horror',
    'musical',
    'mystery',
    'romance',
    'sci-fi',
    'thriller',
    'war'
);
