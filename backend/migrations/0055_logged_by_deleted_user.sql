-- Deleting a user clears logged_by on the rows they logged for others (simple-track-176). The
-- foreign key's ON DELETE SET NULL is an UPDATE that fires stamp_logged_by(), which put the
-- deleted id back. While that user exists, logged_by still can't be changed or cleared.

-- migrate:up
CREATE OR REPLACE FUNCTION public.stamp_logged_by() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    NEW.logged_by := NULLIF(public.app_user_id(), NEW.user_id);
  ELSIF NEW.logged_by IS NOT NULL OR EXISTS (SELECT 1 FROM public.users WHERE id = OLD.logged_by) THEN
    NEW.logged_by := OLD.logged_by;
  END IF;
  RETURN NEW;
END
$$;

-- migrate:down
CREATE OR REPLACE FUNCTION public.stamp_logged_by() RETURNS trigger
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
