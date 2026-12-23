-- Opens the media library to access grants (simple-track-173.8), like 0045 did diet and gym. The
-- user's saves, comparisons and ranking moves are on the media node: read sees them, write
-- changes them. The shared catalog (media_items) keeps its own policies.

-- migrate:up
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['user_media', 'media_comparisons', 'media_rank_moves'] LOOP
    EXECUTE format('DROP POLICY owner ON public.%I', t);
    EXECUTE format('CREATE POLICY share_read ON public.%I FOR SELECT
      USING (user_id = ANY ((SELECT public.app_owners(''media'', ''read''))::bigint[]))', t);
    EXECUTE format('CREATE POLICY share_write ON public.%I
      USING (user_id = ANY ((SELECT public.app_owners(''media'', ''write''))::bigint[]))
      WITH CHECK (user_id = ANY ((SELECT public.app_owners(''media'', ''write''))::bigint[]))', t);
  END LOOP;
END $$;

-- migrate:down
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['user_media', 'media_comparisons', 'media_rank_moves'] LOOP
    EXECUTE format('DROP POLICY share_read ON public.%I', t);
    EXECUTE format('DROP POLICY share_write ON public.%I', t);
    EXECUTE format('CREATE POLICY owner ON public.%I
      USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id())', t);
  END LOOP;
END $$;
