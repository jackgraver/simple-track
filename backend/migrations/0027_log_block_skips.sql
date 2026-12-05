-- Skip marks on a day's blocks (simple-track-6): skipped_at marks a whole block "won't do today",
-- skipped_exercise_ids (lifts blocks only) marks single exercises. Marks are visual and settle the
-- block or exercise for "what's next"; anything logged still counts as done, and nothing is locked.

-- migrate:up
ALTER TABLE public.workout_log_blocks ADD COLUMN skipped_at timestamp with time zone;
ALTER TABLE public.workout_log_blocks ADD COLUMN skipped_exercise_ids jsonb;
ALTER TABLE public.workout_log_blocks ADD CONSTRAINT ck_workout_log_blocks_skipped_exercises CHECK (
    skipped_exercise_ids IS NULL OR (type = 'lifts' AND jsonb_typeof(skipped_exercise_ids) = 'array'));

-- migrate:down
ALTER TABLE public.workout_log_blocks DROP CONSTRAINT ck_workout_log_blocks_skipped_exercises;
ALTER TABLE public.workout_log_blocks DROP COLUMN skipped_exercise_ids;
ALTER TABLE public.workout_log_blocks DROP COLUMN skipped_at;
