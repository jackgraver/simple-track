-- Sharing between users (simple-track-173, docs/ARCHITECTURE.md "Sharing"). Schema only: no
-- existing policy changes here; each module opens up in its own migration.
--
-- access_grants: the owner lets grantee reach their data in one module, up to a level (the rank in
-- internal/sharing's registry; the check below must match it). Only the owner writes their grants;
-- the grantee can read the grants made to them, which is what app_owners() needs.
--
-- grocery_lists / grocery_list_members: a shared grocery list is everyone who accepted an invite
-- to it, and shows all their items. Any accepted member may invite; only the invitee accepts.
-- A user is an accepted member of at most one list. A list dissolves when nobody would be left
-- sharing it (dissolve trigger).
--
-- The grocery helpers are SECURITY DEFINER: the member policies need "which lists am I in",
-- and asking grocery_list_members from its own policy would recurse. They run as the schema
-- owner, which RLS doesn't apply to, and return only the caller's own memberships.

-- migrate:up
CREATE TABLE public.access_grants (
  owner_id    bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
  grantee_id  bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
  module      text NOT NULL,
  level       smallint NOT NULL,
  created_at  timestamp with time zone NOT NULL DEFAULT now(),
  updated_at  timestamp with time zone NOT NULL DEFAULT now(),
  PRIMARY KEY (owner_id, grantee_id, module),
  CONSTRAINT access_grants_not_self CHECK (owner_id <> grantee_id),
  CONSTRAINT access_grants_module_level CHECK (
    (module IN ('diet', 'gym') AND level BETWEEN 1 AND 3) OR
    (module IN ('tracking', 'finances', 'media') AND level BETWEEN 1 AND 2))
);
CREATE INDEX idx_access_grants_grantee ON public.access_grants (grantee_id, module, level);

ALTER TABLE public.access_grants ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.access_grants
  USING (owner_id = public.app_user_id())
  WITH CHECK (owner_id = public.app_user_id());
CREATE POLICY grantee_read ON public.access_grants FOR SELECT
  USING (grantee_id = public.app_user_id());

-- The users whose data in module the caller may reach at min_level or above: the caller plus
-- everyone who granted them that much. Policies compare with user_id = ANY (...), so the array is
-- computed once per statement and the user_id index still applies. Empty without an identity.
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

CREATE TABLE public.grocery_lists (
  id          bigserial PRIMARY KEY,
  created_by  bigint NOT NULL REFERENCES public.users (id),
  created_at  timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX idx_grocery_lists_created_by ON public.grocery_lists (created_by);

CREATE TABLE public.grocery_list_members (
  list_id     bigint NOT NULL REFERENCES public.grocery_lists (id) ON DELETE CASCADE,
  user_id     bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
  status      text NOT NULL CHECK (status IN ('pending', 'accepted')),
  invited_by  bigint REFERENCES public.users (id) ON DELETE SET NULL,
  created_at  timestamp with time zone NOT NULL DEFAULT now(),
  accepted_at timestamp with time zone,
  PRIMARY KEY (list_id, user_id),
  CONSTRAINT grocery_list_members_accepted_at CHECK ((status = 'accepted') = (accepted_at IS NOT NULL))
);
CREATE UNIQUE INDEX uq_grocery_list_members_one_list ON public.grocery_list_members (user_id)
  WHERE status = 'accepted';

-- The list the caller has accepted, or NULL.
CREATE FUNCTION public.app_grocery_list_id() RETURNS bigint
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp
  AS $$
    SELECT list_id FROM grocery_list_members WHERE user_id = app_user_id() AND status = 'accepted'
  $$;

-- Every list the caller is in, invited or accepted.
CREATE FUNCTION public.app_grocery_list_ids() RETURNS bigint[]
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp
  AS $$
    SELECT COALESCE(array_agg(list_id), '{}') FROM grocery_list_members WHERE user_id = app_user_id()
  $$;

-- Whose grocery items the caller sees: the accepted members of their list, or just themselves.
-- Empty without an identity.
CREATE FUNCTION public.app_grocery_members() RETURNS bigint[]
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp
  AS $$
    SELECT COALESCE(array_agg(id), '{}') FROM (
      SELECT app_user_id() AS id WHERE app_user_id() IS NOT NULL
      UNION
      SELECT m.user_id FROM grocery_list_members m
        WHERE m.status = 'accepted' AND m.list_id = app_grocery_list_id()
    ) o
  $$;

-- True when the caller created list_id and nobody is in it yet: the one moment the creator may
-- add themselves as an accepted member.
CREATE FUNCTION public.app_grocery_list_is_new(list_id bigint) RETURNS boolean
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp
  AS $$
    SELECT EXISTS (SELECT 1 FROM grocery_lists l WHERE l.id = $1 AND l.created_by = app_user_id())
       AND NOT EXISTS (SELECT 1 FROM grocery_list_members m WHERE m.list_id = $1)
  $$;

ALTER TABLE public.grocery_lists ENABLE ROW LEVEL SECURITY;
CREATE POLICY member_read ON public.grocery_lists FOR SELECT
  USING (created_by = public.app_user_id() OR id = ANY (public.app_grocery_list_ids()));
CREATE POLICY create_own ON public.grocery_lists FOR INSERT
  WITH CHECK (created_by = public.app_user_id());

ALTER TABLE public.grocery_list_members ENABLE ROW LEVEL SECURITY;
-- Members and invitees see who else is in the list.
CREATE POLICY member_read ON public.grocery_list_members FOR SELECT
  USING (list_id = ANY (public.app_grocery_list_ids()));
-- The creator joins their new list; an accepted member invites someone.
CREATE POLICY join_or_invite ON public.grocery_list_members FOR INSERT
  WITH CHECK (
    (status = 'accepted' AND user_id = public.app_user_id() AND invited_by IS NULL
      AND public.app_grocery_list_is_new(list_id))
    OR
    (status = 'pending' AND invited_by = public.app_user_id()
      AND list_id = public.app_grocery_list_id()));
-- The invitee accepts. grocery_member_guard keeps the other columns fixed.
CREATE POLICY accept ON public.grocery_list_members FOR UPDATE
  USING (user_id = public.app_user_id() AND status = 'pending')
  WITH CHECK (user_id = public.app_user_id() AND status = 'accepted');
-- Leave or decline yourself; members cancel pending invites to their list.
CREATE POLICY leave_or_cancel ON public.grocery_list_members FOR DELETE
  USING (user_id = public.app_user_id()
    OR (status = 'pending' AND list_id = public.app_grocery_list_id()));

-- Accepting changes status and accepted_at only. Policies can't compare old and new rows, so
-- without this an invitee could move their row to another list while accepting.
CREATE FUNCTION public.grocery_member_guard() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  IF row_security_active(TG_RELID) AND (NEW.list_id, NEW.user_id, NEW.invited_by, NEW.created_at)
      IS DISTINCT FROM (OLD.list_id, OLD.user_id, OLD.invited_by, OLD.created_at) THEN
    RAISE EXCEPTION 'grocery_list_members: only status and accepted_at change' USING ERRCODE = 'insufficient_privilege';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER grocery_member_guard BEFORE UPDATE ON public.grocery_list_members
  FOR EACH ROW EXECUTE FUNCTION public.grocery_member_guard();

-- After someone leaves, declines or has their invite cancelled, drop the list once nobody would be left
-- sharing it: no accepted members, or one with no pending invite. Definer, since the caller
-- can't delete the remaining rows.
CREATE FUNCTION public.grocery_list_dissolve() RETURNS trigger
  LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp
  AS $$
DECLARE
  accepted bigint;
  pending bigint;
BEGIN
  SELECT count(*) FILTER (WHERE status = 'accepted'), count(*) FILTER (WHERE status = 'pending')
    INTO accepted, pending FROM grocery_list_members WHERE list_id = OLD.list_id;
  IF accepted = 0 OR (accepted = 1 AND pending = 0) THEN
    DELETE FROM grocery_lists WHERE id = OLD.list_id;
  END IF;
  RETURN NULL;
END $$;
CREATE TRIGGER grocery_list_dissolve AFTER DELETE ON public.grocery_list_members
  FOR EACH ROW EXECUTE FUNCTION public.grocery_list_dissolve();

-- migrate:down
DROP TABLE public.grocery_list_members;
DROP TABLE public.grocery_lists;
DROP FUNCTION public.grocery_list_dissolve();
DROP FUNCTION public.grocery_member_guard();
DROP FUNCTION public.app_grocery_list_is_new(bigint);
DROP FUNCTION public.app_grocery_members();
DROP FUNCTION public.app_grocery_list_ids();
DROP FUNCTION public.app_grocery_list_id();
DROP FUNCTION public.app_owners(text, smallint);
DROP TABLE public.access_grants;
