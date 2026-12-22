-- Accounts still on the gray default get a colour from the palette new accounts pick from
-- (ProfileColors in internal/core/auth/models). Dealt out in a random order rather than drawn per
-- row, so the first eight accounts all differ.

-- migrate:up
WITH dealt AS (
  SELECT id, (row_number() OVER (ORDER BY random()) - 1) % 8 + 1 AS n
  FROM public.users
  WHERE profile_color = '#d4d4d8'
)
UPDATE public.users u
SET profile_color = (ARRAY['#fb7185', '#fb923c', '#facc15', '#4ade80', '#2dd4bf', '#60a5fa', '#a78bfa', '#f472b6'])[dealt.n]
FROM dealt
WHERE u.id = dealt.id;

-- migrate:down
-- Nothing to undo: the colours are valid before this migration too, and which ones it set isn't recorded.
SELECT 1;
