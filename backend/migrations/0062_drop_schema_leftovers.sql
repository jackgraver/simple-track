-- Removes schema only production has, left from before migrations existed and read by no code
-- (simple-track-196). The leftover finance tables and foreign keys stay, by the owner's choice.
-- On other databases only the days.date and exercise foreign key changes do anything.

-- migrate:up
-- Deletes the rows in these tables. No CASCADE: anything unexpected that uses them stops the migration.
DROP TABLE IF EXISTS public.group_members, public.groups, public.migrations;

ALTER TABLE public.users DROP COLUMN IF EXISTS user_id;

ALTER TABLE public.days ALTER COLUMN date SET NOT NULL;

-- fk_workout_plan_exercises_plan already covers this column.
ALTER TABLE public.workout_plan_exercises DROP CONSTRAINT IF EXISTS fk_workout_plan_exercises_workout_plan;

DO $$
BEGIN
  -- Production's only foreign key from plan exercises to exercises, so the others gain it.
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conrelid = 'public.workout_plan_exercises'::regclass AND conname = 'fk_workout_plan_exercises_exercise'
  ) THEN
    ALTER TABLE public.workout_plan_exercises
      ADD CONSTRAINT fk_workout_plan_exercises_exercise FOREIGN KEY (exercise_id) REFERENCES public.exercises (id);
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conrelid = 'public.workout_plan_exercises'::regclass AND contype = 'p'
      AND pg_get_constraintdef(oid) = 'PRIMARY KEY (exercise_id, workout_plan_id)'
  ) THEN
    ALTER TABLE public.workout_plan_exercises
      DROP CONSTRAINT workout_plan_exercises_pkey,
      ADD CONSTRAINT workout_plan_exercises_pkey PRIMARY KEY (workout_plan_id, exercise_id);
  END IF;
END $$;

-- migrate:down
-- Nothing to undo: older code works with this schema, and the dropped rows only exist in the backup.
SELECT 1;
