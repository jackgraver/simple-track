-- When a catalog entry's metadata came from its source (lookup details answer from entries that are
-- recent enough). NULL for entries typed in by hand.

-- migrate:up
ALTER TABLE public.media_items ADD COLUMN fetched_at timestamptz;
UPDATE public.media_items SET fetched_at = created_at WHERE source <> '' AND external_id <> '';

-- migrate:down
ALTER TABLE public.media_items DROP COLUMN fetched_at;
