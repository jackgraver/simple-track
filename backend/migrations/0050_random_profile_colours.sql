-- Gives accounts still on the gray default one of ProfileColours (internal/core/auth/models), dealt
-- out in random order rather than drawn per row so the first eight accounts all differ.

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
-- Which accounts were on the default isn't recorded, and their new colours stay valid.
SELECT 1;
