-- A plan block or exercise can repeat in weeks or months as well as sessions: every_unit 'week' or
-- 'month' puts it on the first session in each period p (counted from the epoch, weeks starting on
-- Sunday) where p % every_n = every_offset (simple-track-132).

-- migrate:up
ALTER TABLE public.workout_plan_blocks
  ADD COLUMN every_unit text NOT NULL DEFAULT 'session',
  ADD CONSTRAINT ck_workout_plan_blocks_every_unit CHECK (every_unit IN ('session', 'week', 'month'));
ALTER TABLE public.workout_plan_exercises
  ADD COLUMN every_unit text NOT NULL DEFAULT 'session',
  ADD CONSTRAINT ck_workout_plan_exercises_every_unit CHECK (every_unit IN ('session', 'week', 'month'));

-- migrate:down
ALTER TABLE public.workout_plan_exercises DROP COLUMN every_unit;
ALTER TABLE public.workout_plan_blocks DROP COLUMN every_unit;
