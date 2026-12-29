-- Opens tracking (weight and steps) to access grants (simple-track-173.6), like 0043 and 0044 did
-- diet and gym. Both tables are logs on the tracking node: read to see them, write to log or
-- import. logged_by (stamp_logged_by(), from 0043) marks a day logged for someone else.

-- migrate:up
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['body_weight_logs', 'step_logs'] LOOP
    EXECUTE format('ALTER TABLE public.%I ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL', t);
    EXECUTE format('CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.%I
      FOR EACH ROW EXECUTE FUNCTION public.stamp_logged_by()', t);
    EXECUTE format('DROP POLICY owner ON public.%I', t);
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY ((SELECT public.app_owners(''tracking'', ''read''))::bigint[]))', t);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY ((SELECT public.app_owners(''tracking'', ''write''))::bigint[]))
      WITH CHECK (user_id = ANY ((SELECT public.app_owners(''tracking'', ''write''))::bigint[]))', t);
  END LOOP;
END $$;

-- migrate:down
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['body_weight_logs', 'step_logs'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
    EXECUTE format('CREATE POLICY owner ON public.%I
      USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id())', t);
    EXECUTE format('DROP TRIGGER stamp_logged_by ON public.%I', t);
    EXECUTE format('ALTER TABLE public.%I DROP COLUMN logged_by', t);
  END LOOP;
END $$;
