-- Fuzzy, ranked search (internal/search, simple-track-16): pg_trgm for trigram similarity and
-- unaccent for accent-insensitive matching ("creme brulee" finds "Crème brûlée").
--
-- unaccent() is only STABLE (its dictionary could change), so it can't be used in an index.
-- st_unaccent pins the dictionary and is declared IMMUTABLE. Every searchable column gets a GIN
-- trigram index on st_unaccent(lower(col)); internal/search builds exactly that expression, so
-- LIKE '%x%' and the <% (word similarity) operator can use these indexes.
--
-- Both extensions are trusted (Postgres 13+) and this runs as the schema owner. Their functions
-- are executable by PUBLIC, so the app role needs no grants.

-- migrate:up
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS unaccent WITH SCHEMA public;

CREATE FUNCTION public.st_unaccent(text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
    AS $$ SELECT public.unaccent('public.unaccent'::regdictionary, $1) $$;

CREATE INDEX idx_exercises_name_trgm ON public.exercises USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops);
CREATE INDEX idx_foods_name_trgm ON public.foods USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops);
CREATE INDEX idx_composite_foods_name_trgm ON public.composite_foods USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops);
CREATE INDEX idx_saved_meals_name_trgm ON public.saved_meals USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops);
CREATE INDEX idx_media_items_title_trgm ON public.media_items USING gin (public.st_unaccent(lower(title)) public.gin_trgm_ops);
CREATE INDEX idx_media_items_creator_trgm ON public.media_items USING gin (public.st_unaccent(lower(creator)) public.gin_trgm_ops);
CREATE INDEX idx_grocery_items_name_trgm ON public.grocery_items USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops);

-- migrate:down
DROP INDEX public.idx_grocery_items_name_trgm;
DROP INDEX public.idx_media_items_creator_trgm;
DROP INDEX public.idx_media_items_title_trgm;
DROP INDEX public.idx_saved_meals_name_trgm;
DROP INDEX public.idx_composite_foods_name_trgm;
DROP INDEX public.idx_foods_name_trgm;
DROP INDEX public.idx_exercises_name_trgm;
DROP FUNCTION public.st_unaccent(text);
DROP EXTENSION IF EXISTS unaccent;
DROP EXTENSION IF EXISTS pg_trgm;
