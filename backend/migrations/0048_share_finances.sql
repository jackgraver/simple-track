-- Opens finances to access grants (simple-track-173.7), like 0043 and 0044 did diet and gym. Every
-- owned money table is on the finances node: read shows it all, write changes it all. Contribution
-- types and their limits stay a catalog under their own policies.
--
-- logged_by marks deposits and balances entered for someone else. A day's balance is replaced in
-- place by whoever sets it again, so account_balances restamps it on every write
-- (restamp_logged_by()) instead of keeping the first writer like stamp_logged_by() does.

-- migrate:up
CREATE FUNCTION public.restamp_logged_by() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  NEW.logged_by := NULLIF(public.app_user_id(), NEW.user_id);
  RETURN NEW;
END
$$;

ALTER TABLE public.investment_deposits ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL;
CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.investment_deposits
  FOR EACH ROW EXECUTE FUNCTION public.stamp_logged_by();
ALTER TABLE public.account_balances ADD COLUMN logged_by bigint REFERENCES public.users (id) ON DELETE SET NULL;
CREATE TRIGGER stamp_logged_by BEFORE INSERT OR UPDATE ON public.account_balances
  FOR EACH ROW EXECUTE FUNCTION public.restamp_logged_by();

DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['investment_accounts', 'account_balances', 'investment_deposits',
      'investment_contribution_room'] LOOP
    EXECUTE format('DROP POLICY owner ON public.%I', t);
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY ((SELECT public.app_owners(''finances'', ''read''))::bigint[]))', t);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY ((SELECT public.app_owners(''finances'', ''write''))::bigint[]))
      WITH CHECK (user_id = ANY ((SELECT public.app_owners(''finances'', ''write''))::bigint[]))', t);
  END LOOP;
END $$;

-- migrate:down
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['investment_accounts', 'account_balances', 'investment_deposits',
      'investment_contribution_room'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
    EXECUTE format('CREATE POLICY owner ON public.%I
      USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id())', t);
  END LOOP;
END $$;

DROP TRIGGER stamp_logged_by ON public.account_balances;
ALTER TABLE public.account_balances DROP COLUMN logged_by;
DROP TRIGGER stamp_logged_by ON public.investment_deposits;
ALTER TABLE public.investment_deposits DROP COLUMN logged_by;
DROP FUNCTION public.restamp_logged_by();
