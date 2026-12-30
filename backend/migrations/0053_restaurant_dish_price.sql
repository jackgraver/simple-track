-- What a dish cost, optional (simple-track-172).

-- migrate:up
ALTER TABLE public.restaurant_dishes ADD COLUMN price numeric(8,2),
  ADD CONSTRAINT restaurant_dishes_price CHECK (price >= 0);

-- migrate:down
ALTER TABLE public.restaurant_dishes DROP COLUMN price;
