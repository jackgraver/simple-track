-- A quick-entry food is also readable through a recipe the caller can see, as it already is through
-- a meal or saved meal (0043). composite_food_items has its own row-level security, so only recipes
-- the caller owns or was given count; its policies must never read foods, or the two would recurse.

-- migrate:up
DROP POLICY catalog_read ON public.foods;
CREATE POLICY catalog_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (COALESCE(quick_entry, false) = false OR created_by = public.app_user_id()
              OR EXISTS (SELECT 1 FROM public.meal_items mi WHERE mi.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.saved_meal_items si WHERE si.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.composite_food_items ci WHERE ci.food_id = foods.id)));

-- migrate:down
DROP POLICY catalog_read ON public.foods;
CREATE POLICY catalog_read ON public.foods FOR SELECT
  USING (public.app_user_id() IS NOT NULL
         AND (COALESCE(quick_entry, false) = false OR created_by = public.app_user_id()
              OR EXISTS (SELECT 1 FROM public.meal_items mi WHERE mi.food_id = foods.id)
              OR EXISTS (SELECT 1 FROM public.saved_meal_items si WHERE si.food_id = foods.id)));
