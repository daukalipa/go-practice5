-- init.sql
CREATE TABLE IF NOT EXISTS movies (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  year INT NOT NULL
);

CREATE TABLE IF NOT EXISTS actors (
  id SERIAL PRIMARY KEY,
  movie_id INT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
  name TEXT NOT NULL
);

-- seed example data
INSERT INTO movies (title, year) VALUES
  ('Inception', 2010),
  ('The Matrix', 1999),
  ('Interstellar', 2014)
ON CONFLICT DO NOTHING;

-- give actors to Inception (id = 1 typically), etc.
INSERT INTO actors (movie_id, name) VALUES
  (1, 'Leonardo DiCaprio'),
  (1, 'Joseph Gordon-Levitt'),
  (1, 'Elliot Page'),
  (1, 'Tom Hardy'),
  (1, 'Ken Watanabe'),
  (2, 'Keanu Reeves'),
  (2, 'Laurence Fishburne'),
  (3, 'Matthew McConaughey'),
  (3, 'Anne Hathaway')
ON CONFLICT DO NOTHING;
