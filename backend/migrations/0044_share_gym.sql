-- Opens gym to access grants (simple-track-173.5), like 0043 did diet. Each owned table's owner
-- policy becomes a read policy at view (1) and write policies at the level that changes it:
--   log (2):    workout logs and what's in them (log plans, log blocks, exercises, sets, cardio),
--               and exercise settings
--   manage (3): programs, routines (workout_plans) and their days, blocks and exercises
--
-- Opening a day's workout creates its log, the routines it follows and the blocks copied from
-- them, so a viewer may insert those (blocks only when copied from a plan block). Changing them
-- needs log.
--
-- logged_by (stamp_logged_by(), from 0043) marks exercises, sets and cardio logged for someone
-- else.

-- migrate:up
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['logged_exercises', 'logged_sets', 'cardios'] LOOP
    EXECUTE format('ALTER TABLE public.%I ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL', t);
    EXECUTE format('CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.%I
      FOR EACH ROW EXECUTE FUNCTION public.stamp_logged_by()', t);
  END LOOP;
END $$;

DO $$
DECLARE
  t record;
BEGIN
  FOR t IN SELECT * FROM (VALUES
      ('workout_logs', 2), ('workout_log_plans', 2), ('workout_log_blocks', 2),
      ('logged_exercises', 2), ('logged_sets', 2), ('cardios', 2), ('exercise_settings', 2),
      ('workout_programs', 3), ('workout_plans', 3), ('workout_plan_days', 3),
      ('workout_plan_exercises', 3), ('workout_plan_blocks', 3)) AS v(tbl, lvl) LOOP
    EXECUTE format('DROP POLICY owner ON public.%I', t.tbl);
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY (public.app_owners(''gym'', 1::smallint)))', t.tbl);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY (public.app_owners(''gym'', %s::smallint)))
      WITH CHECK (user_id = ANY (public.app_owners(''gym'', %s::smallint)))', t.tbl, t.lvl, t.lvl);
  END LOOP;
END $$;

CREATE POLICY share_open ON public.workout_logs FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)));
CREATE POLICY share_open ON public.workout_log_plans FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)));
CREATE POLICY share_open ON public.workout_log_blocks FOR INSERT
  WITH CHECK (user_id = ANY (public.app_owners('gym', 1::smallint)) AND plan_block_id IS NOT NULL);

-- migrate:down
DROP POLICY share_open ON public.workout_log_blocks;
DROP POLICY share_open ON public.workout_log_plans;
DROP POLICY share_open ON public.workout_logs;

DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['workout_logs', 'workout_log_plans', 'workout_log_blocks',
      'logged_exercises', 'logged_sets', 'cardios', 'exercise_settings', 'workout_programs',
      'workout_plans', 'workout_plan_days', 'workout_plan_exercises', 'workout_plan_blocks'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
    EXECUTE format('CREATE POLICY owner ON public.%I
      USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id())', t);
  END LOOP;
  FOREACH t IN ARRAY ARRAY['cardios', 'logged_sets', 'logged_exercises'] LOOP
    EXECUTE format('DROP TRIGGER stamp_logged_by ON public.%I', t);
    EXECUTE format('ALTER TABLE public.%I DROP COLUMN logged_by', t);
  END LOOP;
END $$;
