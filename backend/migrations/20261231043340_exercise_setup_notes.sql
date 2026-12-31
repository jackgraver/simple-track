-- migrate:up
ALTER TABLE public.exercise_settings ADD COLUMN setup_notes text NOT NULL DEFAULT '';

-- migrate:down
ALTER TABLE public.exercise_settings DROP COLUMN setup_notes;

