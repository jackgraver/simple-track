-- Weight, step and water days become calendar dates. They were stored as midnight in the server's
-- zone (America/Edmonton); any other time stops the migration, because casting it could move the
-- entry to a different day (simple-track-142).

-- migrate:up
LOCK TABLE public.body_weight_logs, public.step_logs, public.water_logs IN ACCESS EXCLUSIVE MODE;

DO $$
DECLARE
  tbl text;
  n   bigint;
BEGIN
  FOREACH tbl IN ARRAY ARRAY['body_weight_logs', 'step_logs', 'water_logs'] LOOP
    EXECUTE format(
      'SELECT count(*) FROM public.%I WHERE (date AT TIME ZONE ''America/Edmonton'')::time IS DISTINCT FROM ''00:00''', tbl)
      INTO n;
    IF n > 0 THEN
      RAISE EXCEPTION '%: % rows are not at midnight in America/Edmonton', tbl, n
        USING HINT = 'Move each one to midnight on the day it was meant for, then migrate again.';
    END IF;
  END LOOP;
END $$;

ALTER TABLE public.body_weight_logs ALTER COLUMN date TYPE date USING (date AT TIME ZONE 'America/Edmonton')::date;
ALTER TABLE public.step_logs        ALTER COLUMN date TYPE date USING (date AT TIME ZONE 'America/Edmonton')::date;
ALTER TABLE public.water_logs       ALTER COLUMN date TYPE date USING (date AT TIME ZONE 'America/Edmonton')::date;

-- migrate:down
ALTER TABLE public.water_logs       ALTER COLUMN date TYPE timestamptz USING date::timestamp AT TIME ZONE 'America/Edmonton';
ALTER TABLE public.step_logs        ALTER COLUMN date TYPE timestamptz USING date::timestamp AT TIME ZONE 'America/Edmonton';
ALTER TABLE public.body_weight_logs ALTER COLUMN date TYPE timestamptz USING date::timestamp AT TIME ZONE 'America/Edmonton';
