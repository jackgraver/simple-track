-- migrate:up
-- Plans and logs read only their blocks now (0020, 0021); the per-day slots they replaced go.
ALTER TABLE public.workout_plans
  DROP COLUMN planned_cardio_type,
  DROP COLUMN planned_cardio_minutes,
  DROP COLUMN pre_mobility_items,
  DROP COLUMN post_mobility_items;
ALTER TABLE public.workout_logs
  DROP COLUMN pre_mobility_checked,
  DROP COLUMN post_mobility_checked;

-- migrate:down
-- Refills the slots from blocks: first cardio block, first mobility block as pre, last (if another) as post.
ALTER TABLE public.workout_plans
  ADD COLUMN planned_cardio_type text,
  ADD COLUMN planned_cardio_minutes bigint,
  ADD COLUMN pre_mobility_items jsonb,
  ADD COLUMN post_mobility_items jsonb;
ALTER TABLE public.workout_logs
  ADD COLUMN pre_mobility_checked jsonb,
  ADD COLUMN post_mobility_checked jsonb;

UPDATE public.workout_plans p SET planned_cardio_type = b.cardio_type, planned_cardio_minutes = COALESCE(b.cardio_minutes, 0)
  FROM (SELECT DISTINCT ON (workout_plan_id) workout_plan_id, cardio_type, cardio_minutes
          FROM public.workout_plan_blocks WHERE type = 'cardio' ORDER BY workout_plan_id, position) b
  WHERE b.workout_plan_id = p.id;
UPDATE public.workout_plans p SET pre_mobility_items = b.mobility_items
  FROM (SELECT DISTINCT ON (workout_plan_id) workout_plan_id, mobility_items
          FROM public.workout_plan_blocks WHERE type = 'mobility' ORDER BY workout_plan_id, position) b
  WHERE b.workout_plan_id = p.id;
UPDATE public.workout_plans p SET post_mobility_items = b.mobility_items
  FROM (SELECT DISTINCT ON (workout_plan_id) workout_plan_id, mobility_items
          FROM public.workout_plan_blocks WHERE type = 'mobility' ORDER BY workout_plan_id, position DESC) b
  WHERE b.workout_plan_id = p.id
    AND (SELECT count(*) FROM public.workout_plan_blocks c WHERE c.workout_plan_id = p.id AND c.type = 'mobility') > 1;

UPDATE public.workout_logs w SET pre_mobility_checked = b.mobility_checked
  FROM (SELECT DISTINCT ON (workout_log_id) workout_log_id, mobility_checked
          FROM public.workout_log_blocks WHERE type = 'mobility' ORDER BY workout_log_id, position) b
  WHERE b.workout_log_id = w.id;
UPDATE public.workout_logs w SET post_mobility_checked = b.mobility_checked
  FROM (SELECT DISTINCT ON (workout_log_id) workout_log_id, mobility_checked
          FROM public.workout_log_blocks WHERE type = 'mobility' ORDER BY workout_log_id, position DESC) b
  WHERE b.workout_log_id = w.id
    AND (SELECT count(*) FROM public.workout_log_blocks c WHERE c.workout_log_id = w.id AND c.type = 'mobility') > 1;
