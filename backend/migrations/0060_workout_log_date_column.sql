-- A workout day is a calendar date, not a moment (simple-track-142). Each live row holds midnight in
-- America/Edmonton, the zone of the server that wrote it. One that doesn't stops the migration, so
-- no day can shift unnoticed. Soft-deleted rows weren't repaired by repair_utc_midnight_days, so the
-- ones at midnight UTC take their UTC date.

-- migrate:up
DO $$
DECLARE
  off_midnight bigint;
BEGIN
  SELECT count(*) INTO off_midnight FROM public.workout_logs
  WHERE deleted_at IS NULL AND (date AT TIME ZONE 'America/Edmonton')::time IS DISTINCT FROM '00:00';
  IF off_midnight > 0 THEN
    RAISE EXCEPTION 'workout_logs: % live rows are not at midnight in America/Edmonton; fix their day before this migration', off_midnight;
  END IF;
END $$;

ALTER TABLE public.workout_logs ALTER COLUMN date TYPE date USING (
  CASE WHEN deleted_at IS NOT NULL AND (date AT TIME ZONE 'UTC')::time = '00:00'
    THEN (date AT TIME ZONE 'UTC')::date
    ELSE (date AT TIME ZONE 'America/Edmonton')::date
  END);

-- migrate:down
ALTER TABLE public.workout_logs ALTER COLUMN date TYPE timestamp with time zone
  USING (date::timestamp AT TIME ZONE 'America/Edmonton');
