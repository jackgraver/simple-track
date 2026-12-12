-- How often a routine comes round (simple-track-132). weekly: on its workout_plan_days weekdays,
-- every schedule_every weeks counted from the week holding schedule_anchor. every_n_days: every
-- schedule_every days from schedule_anchor, ignoring workout_plan_days.

-- migrate:up
ALTER TABLE public.workout_plans
  ADD COLUMN schedule_kind text NOT NULL DEFAULT 'weekly',
  ADD COLUMN schedule_every integer NOT NULL DEFAULT 1,
  ADD COLUMN schedule_anchor date,
  ADD CONSTRAINT ck_workout_plans_schedule_kind CHECK (schedule_kind IN ('weekly', 'every_n_days')),
  ADD CONSTRAINT ck_workout_plans_schedule_every CHECK (schedule_every BETWEEN 1 AND 365),
  ADD CONSTRAINT ck_workout_plans_schedule_anchor CHECK (
    schedule_anchor IS NOT NULL OR (schedule_kind = 'weekly' AND schedule_every = 1));

-- migrate:down
ALTER TABLE public.workout_plans
  DROP COLUMN schedule_anchor,
  DROP COLUMN schedule_every,
  DROP COLUMN schedule_kind;
