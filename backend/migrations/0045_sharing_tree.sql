-- Grants on a tree of parts instead of ranked levels (simple-track-173.14, docs/ARCHITECTURE.md
-- "Sharing"). A grant is read or write on one node (an ltree path such as diet.plans) and covers
-- everything under it. A module is shared only while its root has a grant, and a grant lower in
-- the tree narrows it: the access to a node is the lowest grant on its path. sharing_nodes holds
-- the registry's nodes (internal/sharing), and grants reference it.
--
-- Old levels become: view = read on the module; log = write on the module and read on its plans;
-- manage, and edit = write on the module. Tables keep their split: log tables are on the module
-- node and plan tables on <module>.plans, so the policies match what each level allowed before.

-- migrate:up
CREATE EXTENSION IF NOT EXISTS ltree WITH SCHEMA public;

CREATE TYPE public.share_access AS ENUM ('read', 'write');

CREATE TABLE public.sharing_nodes (
  node ltree PRIMARY KEY
);
INSERT INTO public.sharing_nodes (node) VALUES
  ('diet'), ('diet.plans'), ('gym'), ('gym.plans'), ('tracking'), ('finances'), ('media');
ALTER TABLE public.sharing_nodes ENABLE ROW LEVEL SECURITY;
CREATE POLICY read ON public.sharing_nodes FOR SELECT USING (true);
REVOKE INSERT, UPDATE, DELETE ON public.sharing_nodes FROM simpletrack_app;

ALTER TABLE public.access_grants
  DROP CONSTRAINT access_grants_pkey,
  DROP CONSTRAINT access_grants_module_level,
  ADD COLUMN node ltree,
  ADD COLUMN access public.share_access;
UPDATE public.access_grants
  SET node = text2ltree(module), access = CASE WHEN level = 1 THEN 'read' ELSE 'write' END::public.share_access;
INSERT INTO public.access_grants (owner_id, grantee_id, module, level, node, access, created_at, updated_at)
  SELECT owner_id, grantee_id, module, level, text2ltree(module || '.plans'), 'read', created_at, updated_at
  FROM public.access_grants WHERE module IN ('diet', 'gym') AND level = 2;
ALTER TABLE public.access_grants
  DROP COLUMN module,
  DROP COLUMN level,
  ALTER COLUMN node SET NOT NULL,
  ALTER COLUMN access SET NOT NULL,
  ADD PRIMARY KEY (owner_id, grantee_id, node),
  ADD CONSTRAINT access_grants_node_fkey FOREIGN KEY (node) REFERENCES public.sharing_nodes (node);
CREATE INDEX idx_access_grants_grantee ON public.access_grants (grantee_id, owner_id);

DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['meals', 'meal_items', 'day_logs', 'water_logs', 'saved_meals',
      'saved_meal_items', 'composite_foods', 'composite_food_items', 'drink_size_presets',
      'planned_meals', 'days', 'plans', 'workout_logs', 'workout_log_plans', 'workout_log_blocks',
      'logged_exercises', 'logged_sets', 'cardios', 'exercise_settings', 'workout_programs',
      'workout_plans', 'workout_plan_days', 'workout_plan_exercises', 'workout_plan_blocks'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
  END LOOP;
END $$;
DROP POLICY share_check_off ON public.planned_meals;
DROP POLICY share_open ON public.days;
DROP POLICY share_default ON public.plans;
DROP POLICY share_open ON public.workout_logs;
DROP POLICY share_open ON public.workout_log_plans;
DROP POLICY share_open ON public.workout_log_blocks;
DROP FUNCTION public.app_owners(text, smallint);

-- The users whose data at node the caller may reach with at least need: the caller plus every
-- owner whose grants give them that much. sharing.Resolve is the same rule in Go. Policies call it
-- as user_id = ANY ((SELECT app_owners(...))::bigint[]): the subquery runs once per statement, where a bare
-- call next to the query's own user_id filter runs once per row.
CREATE FUNCTION public.app_owners(node ltree, need public.share_access) RETURNS bigint[]
  LANGUAGE sql STABLE PARALLEL SAFE
  AS $$
    SELECT COALESCE(array_agg(id), '{}') FROM (
      SELECT public.app_user_id() AS id WHERE public.app_user_id() IS NOT NULL
      UNION
      SELECT g.owner_id FROM public.access_grants g
        WHERE g.grantee_id = public.app_user_id() AND g.node @> $1
        GROUP BY g.owner_id
        HAVING bool_or(g.node = subpath($1, 0, 1)) AND min(g.access) >= $2
    ) o
  $$;

DO $$
DECLARE
  t record;
BEGIN
  FOR t IN SELECT * FROM (VALUES
      ('meals', 'diet'), ('meal_items', 'diet'), ('day_logs', 'diet'), ('water_logs', 'diet'),
      ('saved_meals', 'diet.plans'), ('saved_meal_items', 'diet.plans'),
      ('composite_foods', 'diet.plans'), ('composite_food_items', 'diet.plans'),
      ('drink_size_presets', 'diet.plans'), ('planned_meals', 'diet.plans'), ('plans', 'diet.plans'),
      ('workout_logs', 'gym'), ('workout_log_plans', 'gym'), ('workout_log_blocks', 'gym'),
      ('logged_exercises', 'gym'), ('logged_sets', 'gym'), ('cardios', 'gym'),
      ('exercise_settings', 'gym'), ('workout_programs', 'gym.plans'), ('workout_plans', 'gym.plans'),
      ('workout_plan_days', 'gym.plans'), ('workout_plan_exercises', 'gym.plans'),
      ('workout_plan_blocks', 'gym.plans')) AS v(tbl, node) LOOP
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY ((SELECT public.app_owners(%L, ''read''))::bigint[]))', t.tbl, t.node);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY ((SELECT public.app_owners(%L, ''write''))::bigint[]))
      WITH CHECK (user_id = ANY ((SELECT public.app_owners(%L, ''write''))::bigint[]))', t.tbl, t.node, t.node);
  END LOOP;
END $$;

-- Opening a day materializes rows that carry nothing the owner entered (see 0043 and 0044), so
-- reading is enough; changing them is plan work, except checking off a planned meal.
CREATE POLICY share_read ON public.days FOR SELECT
  USING (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]));
CREATE POLICY share_open ON public.days FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]));
CREATE POLICY share_write ON public.days
  USING (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]))
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]));
CREATE POLICY share_default ON public.plans FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]) AND effective_from IS NULL);
CREATE POLICY share_check_off ON public.planned_meals FOR UPDATE
  USING (user_id = ANY ((SELECT public.app_owners('diet', 'write'))::bigint[]))
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet', 'write'))::bigint[]));
CREATE POLICY share_open ON public.workout_logs FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('gym', 'read'))::bigint[]));
CREATE POLICY share_open ON public.workout_log_plans FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('gym', 'read'))::bigint[]));
CREATE POLICY share_open ON public.workout_log_blocks FOR INSERT
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('gym', 'read'))::bigint[]) AND plan_block_id IS NOT NULL);

-- migrate:down
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['meals', 'meal_items', 'day_logs', 'water_logs', 'saved_meals',
      'saved_meal_items', 'composite_foods', 'composite_food_items', 'drink_size_presets',
      'planned_meals', 'days', 'plans', 'workout_logs', 'workout_log_plans', 'workout_log_blocks',
      'logged_exercises', 'logged_sets', 'cardios', 'exercise_settings', 'workout_programs',
      'workout_plans', 'workout_plan_days', 'workout_plan_exercises', 'workout_plan_blocks'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
  END LOOP;
END $$;
DROP POLICY share_check_off ON public.planned_meals;
DROP POLICY share_open ON public.days;
DROP POLICY share_default ON public.plans;
DROP POLICY share_open ON public.workout_logs;
DROP POLICY share_open ON public.workout_log_plans;
DROP POLICY share_open ON public.workout_log_blocks;
DROP FUNCTION public.app_owners(ltree, public.share_access);

ALTER TABLE public.access_grants
  DROP CONSTRAINT access_grants_pkey,
  DROP CONSTRAINT access_grants_node_fkey,
  ADD COLUMN module text,
  ADD COLUMN level smallint;
UPDATE public.access_grants g SET module = ltree2text(g.node), level = CASE
    WHEN g.access = 'read' THEN 1
    WHEN ltree2text(g.node) NOT IN ('diet', 'gym') THEN 2
    WHEN EXISTS (SELECT 1 FROM public.access_grants p WHERE p.owner_id = g.owner_id
      AND p.grantee_id = g.grantee_id AND p.node = g.node || 'plans') THEN 2
    ELSE 3 END
  WHERE nlevel(g.node) = 1;
DELETE FROM public.access_grants WHERE nlevel(node) > 1;
DROP INDEX public.idx_access_grants_grantee;
ALTER TABLE public.access_grants
  DROP COLUMN node,
  DROP COLUMN access,
  ALTER COLUMN module SET NOT NULL,
  ALTER COLUMN level SET NOT NULL,
  ADD PRIMARY KEY (owner_id, grantee_id, module),
  ADD CONSTRAINT access_grants_module_level CHECK (
    (module IN ('diet', 'gym') AND level BETWEEN 1 AND 3) OR
    (module IN ('tracking', 'finances', 'media') AND level BETWEEN 1 AND 2));
CREATE INDEX idx_access_grants_grantee ON public.access_grants (grantee_id, module, level);

DROP TABLE public.sharing_nodes;
DROP TYPE public.share_access;
DROP EXTENSION IF EXISTS ltree;

CREATE FUNCTION public.app_owners(module text, min_level smallint) RETURNS bigint[]
  LANGUAGE sql STABLE PARALLEL SAFE
  AS $$
    SELECT COALESCE(array_agg(id), '{}') FROM (
      SELECT public.app_user_id() AS id WHERE public.app_user_id() IS NOT NULL
      UNION
      SELECT g.owner_id FROM public.access_grants g
        WHERE g.grantee_id = public.app_user_id() AND g.module = $1 AND g.level >= $2
    ) o
  $$;

DO $$
DECLARE
  t record;
BEGIN
  FOR t IN SELECT * FROM (VALUES
      ('meals', 'diet', 2), ('meal_items', 'diet', 2), ('day_logs', 'diet', 2),
      ('water_logs', 'diet', 2), ('saved_meals', 'diet', 3), ('saved_meal_items', 'diet', 3),
      ('composite_foods', 'diet', 3), ('composite_food_items', 'diet', 3),
      ('drink_size_presets', 'diet', 3), ('planned_meals', 'diet', 3), ('days', 'diet', 3),
      ('plans', 'diet', 3), ('workout_logs', 'gym', 2), ('workout_log_plans', 'gym', 2),
      ('workout_log_blocks', 'gym', 2), ('logged_exercises', 'gym', 2), ('logged_sets', 'gym', 2),
      ('cardios', 'gym', 2), ('exercise_settings', 'gym', 2), ('workout_programs', 'gym', 3),
      ('workout_plans', 'gym', 3), ('workout_plan_days', 'gym', 3),
      ('workout_plan_exercises', 'gym', 3), ('workout_plan_blocks', 'gym', 3)) AS v(tbl, module, lvl) LOOP
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY (public.app_owners(%L, 1::smallint)))', t.tbl, t.module);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY (public.app_owners(%L, %s::smallint)))
      WITH CHECK (user_id = ANY (public.app_owners(%L, %s::smallint)))', t.tbl, t.module, t.lvl, t.module, t.lvl);
  END LOOP;
END $$;
CREATE POLICY share_check_off ON public.planned_meals FOR UPDATE
  USING (user_id = ANY (public.app_owners('diet', 2::smallint)))
  WITH CHECK (user_id = ANY (public.app_owners('diet', 2::smallint)));
CREATE POLICY share_open ON public.days FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('diet', 1::smallint)));
CREATE POLICY share_default ON public.plans FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('diet', 1::smallint)) AND effective_from IS NULL);
CREATE POLICY share_open ON public.workout_logs FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)));
CREATE POLICY share_open ON public.workout_log_plans FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)));
CREATE POLICY share_open ON public.workout_log_blocks FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)) AND plan_block_id IS NOT NULL);
