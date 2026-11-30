-- Grocery list order. Items sort by listed_at (oldest first) instead of created_at, so adding an
-- item that is already on the list can move it to the bottom (PATCH /items/:id/move-to-bottom).
-- Existing rows start at their created_at, so today's order is unchanged.

-- migrate:up
ALTER TABLE public.grocery_items ADD COLUMN listed_at timestamptz;
UPDATE public.grocery_items SET listed_at = created_at;
ALTER TABLE public.grocery_items ALTER COLUMN listed_at SET NOT NULL;
ALTER TABLE public.grocery_items ALTER COLUMN listed_at SET DEFAULT now();

-- migrate:down
ALTER TABLE public.grocery_items DROP COLUMN listed_at;
