-- Opens diet (water included) to access grants (simple-track-173.4). Each owned table's owner
-- policy becomes a read policy at view (1) and write policies at the level that changes it:
--   log (2):    meals, meal_items, day_logs, water_logs, and checking off planned meals
--   manage (3): plans, planned meals, saved meals, recipes, drink presets
-- app_owners() includes the caller, so owners keep full access.
--
-- Reads materialize rows: opening a day creates its days row, and an owner with no plan yet gets
-- an undated default plan. Both carry nothing the owner entered, so a viewer may insert them
-- (days at view, plans only when undated). Changing them needs manage.
--
-- A quick-entry food (the hidden catalog row behind a quick-logged meal) stays private to its
-- creator unless a meal the caller can see uses it: someone logging for you creates it as
-- themselves, and you and your viewers still need to read it.
--
-- logged_by records who logged a row for someone else (NULL when the owner did). A trigger sets
-- it from app_user_id() on insert and keeps it on update, so the server can't forge it.

-- migrate:up
CREATE FUNCTION public.stamp_logged_by() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    NEW.logged_by := NULLIF(public.app_user_id(), NEW.user_id);
  ELSE
    NEW.logged_by := OLD.logged_by;
  END IF;
  RETURN NEW;
END
$$;

ALTER TABLE public.day_logs ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL;
CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.day_logs
  FOR EACH ROW EXECUTE FUNCTION public.stamp_logged_by();
ALTER TABLE public.water_logs ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL;
CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.water_logs
  FOR EACH ROW EXECUTE FUNCTION public.stamp_logged_by();

DO $$
DECLARE
  t record;
BEGIN
  FOR t IN SELECT * FROM (VALUES
      ('meals', 2), ('meal_items', 2), ('day_logs', 2), ('water_logs', 2),
      ('saved_meals', 3), ('saved_meal_items', 3), ('composite_foods', 3),
      ('composite_food_items', 3), ('drink_size_presets', 3)) AS v(tbl, lvl) LOOP
    EXECUTE format('DROP POLICY owner ON public.%I', t.tbl);
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY (public.app_owners(''diet'', 1::smallint)))', t.tbl);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY (public.app_owners(''diet'', %s::smallint)))
      WITH CHECK (user_id = ANY (public.app_owners(''diet'', %s::smallint)))', t.tbl, t.lvl, t.lvl);
  END LOOP;
END $$;

DROP POLICY owner ON public.planned_meals;
CREATE POLICY share_read ON public.planned_meals FOR SELECT
  USING (user_id = ANY (public.app_owners('diet', 1::smallint)));
CREATE POLICY share_check_off ON public.planned_meals FOR UPDATE
  USING (user_id = ANY (public.app_owners('diet', 2::smallint)))
  WITH CHECK (user_id = ANY (public.app_owners('diet', 2::smallint)));
CREATE POLICY share_write ON public.planned_meals
  USING (user_id = ANY (public.app_owners('diet', 3::smallint)))
  WITH CHECK (user_id = ANY (public.app_owners('diet', 3::smallint)));

DROP POLICY owner ON public.days;
CREATE POLICY share_read ON public.days FOR SELECT
  USING (user_id = ANY (public.app_owners('diet', 1::smallint)));
CREATE POLICY share_open ON public.days FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('diet', 1::smallint)));
CREATE POLICY share_write ON public.days
  USING (user_id = ANY (public.app_owners('diet', 3::smallint)))
  WITH CHECK (user_id = ANY (public.app_owners('diet', 3::smallint)));

DROP POLICY owner ON public.plans;
CREATE POLICY share_read ON public.plans FOR SELECT
  USING (user_id = ANY (public.app_owners('diet', 1::smallint)));
CREATE POLICY share_default ON public.plans FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('diet', 1::smallint)) AND effective_from IS NULL);
CREATE POLICY share_write ON public.plans
  USING (user_id = ANY (public.app_owners('diet', 3::smallint)))
  WITH CHECK (user_id = ANY (public.app_owners('diet', 3::smallint)));

DROP POLICY catalog_read ON public.foods;
CREATE POLICY catalog_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (COALESCE(quick_entry, false) = false OR created_by = public.app_user_id()
              OR EXISTS (SELECT 1 FROM public.meal_items mi WHERE mi.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.saved_meal_items si WHERE si.food_id = foods.id)));

-- migrate:down
DROP POLICY catalog_read ON public.foods;
CREATE POLICY catalog_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (COALESCE(quick_entry, false) = false OR created_by = public.app_user_id()));

DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['meals', 'meal_items', 'day_logs', 'water_logs', 'saved_meals',
      'saved_meal_items', 'composite_foods', 'composite_food_items', 'drink_size_presets',
      'planned_meals', 'days', 'plans'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
    EXECUTE format('CREATE POLICY owner ON public.%I
      USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id())', t);
  END LOOP;
END $$;
DROP POLICY share_check_off ON public.planned_meals;
DROP POLICY share_open ON public.days;
DROP POLICY share_default ON public.plans;

DROP TRIGGER stamp_logged_by ON public.water_logs;
ALTER TABLE public.water_logs DROP COLUMN logged_by;
DROP TRIGGER stamp_logged_by ON public.day_logs;
ALTER TABLE public.day_logs DROP COLUMN logged_by;
DROP FUNCTION public.stamp_logged_by();
