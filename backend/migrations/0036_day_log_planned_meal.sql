-- A day log remembers the planned meal it was logged from, including a planned meal logged with
-- changes (its log points at a new meal row), so /diet can tick it and un-logging can put it back
-- (simple-track-150). Older logs of an edited planned meal can't be matched and stay unlinked.

-- migrate:up
ALTER TABLE public.planned_meals ADD CONSTRAINT uq_planned_meals_id_user UNIQUE (id, user_id);
ALTER TABLE public.day_logs ADD COLUMN planned_meal_id bigint;
ALTER TABLE public.day_logs ADD CONSTRAINT fk_day_logs_planned_meal FOREIGN KEY (planned_meal_id, user_id)
  REFERENCES public.planned_meals (id, user_id) ON DELETE SET NULL (planned_meal_id);
CREATE INDEX idx_day_logs_planned_meal ON public.day_logs USING btree (planned_meal_id) WHERE planned_meal_id IS NOT NULL;
UPDATE public.day_logs d SET planned_meal_id = p.id
  FROM public.planned_meals p
  WHERE p.day_id = d.day_id AND p.meal_id = d.meal_id AND p.user_id = d.user_id
    AND p.logged AND p.deleted_at IS NULL AND d.deleted_at IS NULL AND d.planned_meal_id IS NULL;

-- migrate:down
DROP INDEX public.idx_day_logs_planned_meal;
ALTER TABLE public.day_logs DROP CONSTRAINT fk_day_logs_planned_meal;
ALTER TABLE public.day_logs DROP COLUMN planned_meal_id;
ALTER TABLE public.planned_meals DROP CONSTRAINT uq_planned_meals_id_user;
