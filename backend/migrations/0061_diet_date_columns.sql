-- Diet days and plan start dates become calendar dates. They were stored as midnight in the server's
-- zone (America/Edmonton); any other time stops the migration, because casting it could move the row
-- to a different day (simple-track-142). uq_days_user_date covers soft-deleted rows, so they count too.
-- share_default reads effective_from, and Postgres can't change the type of a column a policy uses.

-- migrate:up
LOCK TABLE public.days, public.plans IN ACCESS EXCLUSIVE MODE;

DO $$
DECLARE
  n bigint;
BEGIN
  SELECT count(*) INTO n FROM public.days
  WHERE (date AT TIME ZONE 'America/Edmonton')::time IS DISTINCT FROM '00:00';
  IF n > 0 THEN
    RAISE EXCEPTION 'days: % rows are not at midnight in America/Edmonton', n
      USING HINT = 'Move each one to midnight on the day it was meant for, then migrate again.';
  END IF;
  SELECT count(*) INTO n FROM public.plans
  WHERE effective_from IS NOT NULL AND (effective_from AT TIME ZONE 'America/Edmonton')::time <> '00:00';
  IF n > 0 THEN
    RAISE EXCEPTION 'plans: % rows do not start at midnight in America/Edmonton', n
      USING HINT = 'Move each one to midnight on the day it was meant for, then migrate again.';
  END IF;
END $$;

DROP POLICY share_default ON public.plans;
ALTER TABLE public.days  ALTER COLUMN date TYPE date USING (date AT TIME ZONE 'America/Edmonton')::date;
ALTER TABLE public.plans ALTER COLUMN effective_from TYPE date USING (effective_from AT TIME ZONE 'America/Edmonton')::date;
CREATE POLICY share_default ON public.plans FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]) AND effective_from IS NULL);

-- migrate:down
DROP POLICY share_default ON public.plans;
ALTER TABLE public.plans ALTER COLUMN effective_from TYPE timestamptz USING effective_from::timestamp AT TIME ZONE 'America/Edmonton';
ALTER TABLE public.days  ALTER COLUMN date TYPE timestamptz USING date::timestamp AT TIME ZONE 'America/Edmonton';
CREATE POLICY share_default ON public.plans FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]) AND effective_from IS NULL);
