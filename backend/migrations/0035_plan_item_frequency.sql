-- A plan block or exercise can come up only every every_n-th session of its routine, on the
-- sessions where (session - 1) % every_n = every_offset (simple-track-132).

-- migrate:up
ALTER TABLE public.workout_plan_blocks
  ADD COLUMN every_n integer NOT NULL DEFAULT 1,
  ADD COLUMN every_offset integer NOT NULL DEFAULT 0,
  ADD CONSTRAINT ck_workout_plan_blocks_every CHECK (every_n BETWEEN 1 AND 52 AND every_offset >= 0 AND every_offset < every_n);
ALTER TABLE public.workout_plan_exercises
  ADD COLUMN every_n integer NOT NULL DEFAULT 1,
  ADD COLUMN every_offset integer NOT NULL DEFAULT 0,
  ADD CONSTRAINT ck_workout_plan_exercises_every CHECK (every_n BETWEEN 1 AND 52 AND every_offset >= 0 AND every_offset < every_n);

-- migrate:down
ALTER TABLE public.workout_plan_exercises DROP COLUMN every_offset, DROP COLUMN every_n;
ALTER TABLE public.workout_plan_blocks DROP COLUMN every_offset, DROP COLUMN every_n;
