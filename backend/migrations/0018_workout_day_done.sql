-- A workout day can be stamped done, and steps can be marked skipped on purpose.
-- completed_at: when the lifter finished the day (NULL = still open). Set by POST /workout/logs/complete,
-- cleared by DELETE /workout/logs/complete (reopen to amend).
-- skipped_steps: step keys ("lift-<exercise id>", "cardio", "warmup", "cooldown") chosen as "won't do today".
-- A step with anything logged is done, whatever this says.

-- migrate:up
ALTER TABLE public.workout_logs ADD COLUMN completed_at timestamp with time zone;
ALTER TABLE public.workout_logs ADD COLUMN skipped_steps jsonb;

-- migrate:down
ALTER TABLE public.workout_logs DROP COLUMN skipped_steps;
ALTER TABLE public.workout_logs DROP COLUMN completed_at;
