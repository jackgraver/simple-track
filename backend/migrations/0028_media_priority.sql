-- Ranking for the "Want to" list (simple-track-41): user_media.priority orders a user's planned
-- saves, 1 = next up; NULL for every other status. Existing planned saves are ranked in the order
-- the list showed them by default (most recently updated first).

-- migrate:up
ALTER TABLE public.user_media ADD COLUMN priority integer;

UPDATE public.user_media AS um
SET priority = ranked.rank
FROM (
    SELECT id, row_number() OVER (PARTITION BY user_id ORDER BY updated_at DESC, id DESC) AS rank
    FROM public.user_media
    WHERE status = 'planned' AND deleted_at IS NULL
) AS ranked
WHERE um.id = ranked.id;

-- migrate:down
ALTER TABLE public.user_media DROP COLUMN priority;
