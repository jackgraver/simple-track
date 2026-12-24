-- A planned meal the user chose not to eat today. It stays on the day's plan but is not "up next".

-- migrate:up
ALTER TABLE public.planned_meals ADD COLUMN skipped boolean NOT NULL DEFAULT false;

-- migrate:down
ALTER TABLE public.planned_meals DROP COLUMN skipped;
