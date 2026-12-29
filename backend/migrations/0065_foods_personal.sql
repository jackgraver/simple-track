-- Personal foods (simple-track-1). A food is either global (the catalog the admin keeps, visible to
-- everyone) or private to its creator. Every existing food becomes global: all of them are visible
-- to everyone today and may sit in other users' meals. Quick-entry foods stay private.
--
-- * Only the admin creates global foods or flips is_global. Global -> private is refused while
--   another user's meal, saved meal or recipe uses the food (food_used_by_others), since they may
--   rely on it. Deleted meals don't count.
-- * A private food is edited and soft-deleted by its creator; a global one only by the admin.
-- * Someone else's private food is readable through a meal, saved meal or recipe the reader can see
--   (shared diaries, 0043); the picker leaves those out.
-- * Names are unique among live global foods and among each user's live private foods, instead of
--   across every food ever created.
-- * A variant group is numbered by the id of the food that started it. MAX + 1 would only see the
--   groups the caller can read, so two users could start the same one.

-- migrate:up
ALTER TABLE public.foods ADD COLUMN is_global boolean DEFAULT false NOT NULL;
UPDATE public.foods SET is_global = true WHERE NOT COALESCE(quick_entry, false);

UPDATE public.foods f SET variant_group_id = g.first_food
  FROM (SELECT variant_group_id, min(id) AS first_food FROM public.foods
        WHERE variant_group_id IS NOT NULL GROUP BY variant_group_id) g
  WHERE f.variant_group_id = g.variant_group_id;

DROP INDEX public.idx_foods_name;
CREATE UNIQUE INDEX uq_foods_global_name ON public.foods USING btree (name)
  WHERE is_global AND deleted_at IS NULL;
CREATE UNIQUE INDEX uq_foods_private_name ON public.foods USING btree (created_by, name)
  WHERE NOT is_global AND deleted_at IS NULL;

-- Runs as the schema owner, so it sees every user's rows. Deleting a logged, planned or saved meal
-- leaves its items behind, so those only count while the meal itself is still there.
CREATE FUNCTION public.food_used_by_others(food bigint, creator bigint) RETURNS boolean
  LANGUAGE sql STABLE SECURITY DEFINER
  SET search_path = public, pg_temp
  AS $$
    SELECT EXISTS (SELECT 1 FROM public.meal_items i
                   WHERE i.food_id = food AND i.user_id <> creator AND i.deleted_at IS NULL
                     AND (EXISTS (SELECT 1 FROM public.day_logs l WHERE l.meal_id = i.meal_id AND l.deleted_at IS NULL)
                          OR EXISTS (SELECT 1 FROM public.planned_meals p WHERE p.meal_id = i.meal_id AND p.deleted_at IS NULL)))
        OR EXISTS (SELECT 1 FROM public.saved_meal_items i JOIN public.saved_meals s ON s.id = i.saved_meal_id
                   WHERE i.food_id = food AND i.user_id <> creator AND i.deleted_at IS NULL AND s.deleted_at IS NULL)
        OR EXISTS (SELECT 1 FROM public.composite_food_items i JOIN public.composite_foods c ON c.id = i.composite_food_id
                   WHERE i.food_id = food AND i.user_id <> creator AND i.deleted_at IS NULL AND c.deleted_at IS NULL)
  $$;

CREATE FUNCTION public.foods_guard() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  IF NOT row_security_active(TG_RELID) THEN
    RETURN NEW;
  END IF;
  IF NEW.created_by IS DISTINCT FROM OLD.created_by THEN
    RAISE EXCEPTION 'foods: created_by can''t change' USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF NEW.is_global IS DISTINCT FROM OLD.is_global THEN
    IF NOT public.app_is_admin() THEN
      RAISE EXCEPTION 'foods: only an admin makes a food global or private' USING ERRCODE = 'insufficient_privilege';
    END IF;
    IF OLD.is_global AND public.food_used_by_others(OLD.id, OLD.created_by) THEN
      RAISE EXCEPTION 'foods: % is used by other users and stays global', OLD.id;
    END IF;
  END IF;
  IF NEW.deleted_at IS DISTINCT FROM OLD.deleted_at
     AND NOT public.app_is_admin()
     AND NOT (NOT OLD.is_global AND OLD.created_by = public.app_user_id()) THEN
    RAISE EXCEPTION 'foods: only an admin deletes global foods' USING ERRCODE = 'insufficient_privilege';
  END IF;
  RETURN NEW;
END $$;

DROP TRIGGER catalog_guard ON public.foods;
CREATE TRIGGER foods_guard BEFORE UPDATE ON public.foods
  FOR EACH ROW EXECUTE FUNCTION public.foods_guard();

DROP POLICY catalog_read ON public.foods;
DROP POLICY catalog_add ON public.foods;
DROP POLICY catalog_edit ON public.foods;
DROP POLICY catalog_delete ON public.foods;
CREATE POLICY foods_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (is_global OR created_by = public.app_user_id()
              OR EXISTS (SELECT 1 FROM public.meal_items mi WHERE mi.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.saved_meal_items si WHERE si.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.composite_food_items ci WHERE ci.food_id = foods.id)));
CREATE POLICY foods_add ON public.foods FOR INSERT
  WITH CHECK (created_by = public.app_user_id() AND (NOT is_global OR public.app_is_admin()));
CREATE POLICY foods_edit ON public.foods FOR UPDATE
  USING ((is_global AND public.app_is_admin()) OR created_by = public.app_user_id())
  WITH CHECK (public.app_is_admin() OR (created_by = public.app_user_id() AND NOT is_global));
CREATE POLICY foods_delete ON public.foods FOR DELETE
  USING ((is_global AND public.app_is_admin()) OR (created_by = public.app_user_id() AND NOT is_global));

-- migrate:down
-- Fails if two live foods now share a name (two users' private ones, or a private and a global one).
DROP POLICY foods_delete ON public.foods;
DROP POLICY foods_edit ON public.foods;
DROP POLICY foods_add ON public.foods;
DROP POLICY foods_read ON public.foods;
CREATE POLICY catalog_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (COALESCE(quick_entry, false) = false OR created_by = public.app_user_id()
              OR EXISTS (SELECT 1 FROM public.meal_items mi WHERE mi.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.saved_meal_items si WHERE si.food_id = foods.id)));
CREATE POLICY catalog_add ON public.foods FOR INSERT
  WITH CHECK (created_by = public.app_user_id());
CREATE POLICY catalog_edit ON public.foods FOR UPDATE
  USING (created_by = public.app_user_id() OR public.app_is_admin())
  WITH CHECK (created_by = public.app_user_id() OR public.app_is_admin());
CREATE POLICY catalog_delete ON public.foods FOR DELETE
  USING (public.app_is_admin());

DROP TRIGGER foods_guard ON public.foods;
CREATE TRIGGER catalog_guard BEFORE UPDATE ON public.foods
  FOR EACH ROW EXECUTE FUNCTION public.catalog_guard();
DROP FUNCTION public.foods_guard();
DROP FUNCTION public.food_used_by_others(bigint, bigint);

DROP INDEX public.uq_foods_private_name;
DROP INDEX public.uq_foods_global_name;
CREATE UNIQUE INDEX idx_foods_name ON public.foods USING btree (name);
ALTER TABLE public.foods DROP COLUMN is_global;
