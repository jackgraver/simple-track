-- Fuzzy, ranked search (internal/search, simple-track-16): pg_trgm for trigram similarity and
-- unaccent for accent-insensitive matching ("creme brulee" finds "Crème brûlée").
--
-- unaccent() is only STABLE (its dictionary could change). st_unaccent pins the dictionary and is
-- declared IMMUTABLE, so Postgres folds it once for the query text (internal/search).
--
-- No trigram indexes: every search ORs in rules an index can't serve (abbreviation, edit
-- distance), so the planner always scans; indexes would only slow writes. The benchmark in
-- internal/search/search_bench_test.go shows the scan is fine at these table sizes. Add an
-- index-backed path if a table ever reaches ~100k+ rows.
--
-- Both extensions are trusted (Postgres 13+) and this runs as the schema owner. Their functions
-- are executable by PUBLIC, so the app role needs no grants.

-- migrate:up
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS unaccent WITH SCHEMA public;

CREATE FUNCTION public.st_unaccent(text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
    AS $$ SELECT public.unaccent('public.unaccent'::regdictionary, $1) $$;


-- migrate:down
DROP FUNCTION public.st_unaccent(text);
DROP EXTENSION IF EXISTS unaccent;
DROP EXTENSION IF EXISTS pg_trgm;
