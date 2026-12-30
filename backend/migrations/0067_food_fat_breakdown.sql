-- Kinds of fat in a food (simple-track-163), in grams per serving like the other macros. NULL means
-- not known, which is not the same as 0. foods.fat stays the total, and the kinds needn't add up to it.

-- migrate:up
ALTER TABLE public.foods
  ADD COLUMN saturated_fat numeric CHECK (saturated_fat >= 0),
  ADD COLUMN trans_fat numeric CHECK (trans_fat >= 0),
  ADD COLUMN mono_fat numeric CHECK (mono_fat >= 0),
  ADD COLUMN poly_fat numeric CHECK (poly_fat >= 0);

-- migrate:down
ALTER TABLE public.foods
  DROP COLUMN poly_fat,
  DROP COLUMN mono_fat,
  DROP COLUMN trans_fat,
  DROP COLUMN saturated_fat;
