-- Short-word typos for internal/search (simple-track-16): fuzzystrmatch's levenshtein_less_equal
-- lets "sqat" find "Squat" and "alen" find "Alien", where trigram similarity is too coarse for
-- 4-5 letter words.
--
-- fuzzystrmatch is a trusted extension (Postgres 13+), like pg_trgm and unaccent in 0025, so the
-- schema owner can create it without superuser. Its functions are executable by PUBLIC, so the
-- app role needs no grants.

-- migrate:up
CREATE EXTENSION IF NOT EXISTS fuzzystrmatch WITH SCHEMA public;

-- migrate:down
DROP EXTENSION IF EXISTS fuzzystrmatch;
