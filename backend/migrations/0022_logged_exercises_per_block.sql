-- migrate:up
-- Logged exercises are unique per log block now (idx_logged_exercises_block_exercise, 0021), so the
-- same exercise can be logged in two lifts blocks of one workout.
UPDATE public.logged_exercises e SET log_block_id = b.id
  FROM public.workout_log_blocks b
  WHERE e.log_block_id IS NULL AND e.deleted_at IS NULL
    AND b.workout_log_id = e.workout_log_id AND b.type = 'lifts'
    AND b.position = (SELECT min(b2.position) FROM public.workout_log_blocks b2
                      WHERE b2.workout_log_id = e.workout_log_id AND b2.type = 'lifts');
DROP INDEX public.idx_logged_exercises_workout_exercise;

-- migrate:down
-- Fails if a workout has the same exercise live in two blocks.
CREATE UNIQUE INDEX idx_logged_exercises_workout_exercise ON public.logged_exercises
  USING btree (workout_log_id, exercise_id) WHERE deleted_at IS NULL;
