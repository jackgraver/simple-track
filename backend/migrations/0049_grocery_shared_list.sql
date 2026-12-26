-- Shared grocery lists (simple-track-173.9, docs/ARCHITECTURE.md "Sharing"): every accepted member
-- of a list reads, ticks, edits and deletes every member's items. Rows keep their adder's
-- user_id, and an insert is always the caller's own, so a member who leaves takes their items.
--
-- The grocery helpers are wrapped in scalar subqueries: a bare call in a policy runs once per row.
-- The membership policies from 0042 are rewritten the same way.

-- migrate:up
DROP POLICY owner ON public.grocery_items;
CREATE POLICY member_read ON public.grocery_items FOR SELECT
  USING (user_id = ANY ((SELECT public.app_grocery_members())::bigint[]));
CREATE POLICY add_own ON public.grocery_items FOR INSERT
  WITH CHECK (user_id = public.app_user_id());
CREATE POLICY member_update ON public.grocery_items FOR UPDATE
  USING (user_id = ANY ((SELECT public.app_grocery_members())::bigint[]))
  WITH CHECK (user_id = ANY ((SELECT public.app_grocery_members())::bigint[]));
CREATE POLICY member_delete ON public.grocery_items FOR DELETE
  USING (user_id = ANY ((SELECT public.app_grocery_members())::bigint[]));

-- The update policy can't compare old and new rows, so without this a member could take over
-- another member's item, and it would leave the list with them.
CREATE FUNCTION public.grocery_item_guard() RETURNS trigger
  LANGUAGE plpgsql
  AS $$
BEGIN
  IF row_security_active(TG_RELID) AND NEW.user_id IS DISTINCT FROM OLD.user_id THEN
    RAISE EXCEPTION 'grocery_items: user_id does not change' USING ERRCODE = 'insufficient_privilege';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER grocery_item_guard BEFORE UPDATE ON public.grocery_items
  FOR EACH ROW EXECUTE FUNCTION public.grocery_item_guard();

DROP POLICY member_read ON public.grocery_lists;
CREATE POLICY member_read ON public.grocery_lists FOR SELECT
  USING (created_by = public.app_user_id() OR id = ANY ((SELECT public.app_grocery_list_ids())::bigint[]));

DROP POLICY member_read ON public.grocery_list_members;
CREATE POLICY member_read ON public.grocery_list_members FOR SELECT
  USING (list_id = ANY ((SELECT public.app_grocery_list_ids())::bigint[]));
DROP POLICY join_or_invite ON public.grocery_list_members;
CREATE POLICY join_or_invite ON public.grocery_list_members FOR INSERT
  WITH CHECK (
    (status = 'accepted' AND user_id = public.app_user_id() AND invited_by IS NULL
      AND public.app_grocery_list_is_new(list_id))
    OR
    (status = 'pending' AND invited_by = public.app_user_id()
      AND list_id = (SELECT public.app_grocery_list_id())));
DROP POLICY leave_or_cancel ON public.grocery_list_members;
CREATE POLICY leave_or_cancel ON public.grocery_list_members FOR DELETE
  USING (user_id = public.app_user_id()
    OR (status = 'pending' AND list_id = (SELECT public.app_grocery_list_id())));

-- migrate:down
DROP POLICY leave_or_cancel ON public.grocery_list_members;
CREATE POLICY leave_or_cancel ON public.grocery_list_members FOR DELETE
  USING (user_id = public.app_user_id()
    OR (status = 'pending' AND list_id = public.app_grocery_list_id()));
DROP POLICY join_or_invite ON public.grocery_list_members;
CREATE POLICY join_or_invite ON public.grocery_list_members FOR INSERT
  WITH CHECK (
    (status = 'accepted' AND user_id = public.app_user_id() AND invited_by IS NULL
      AND public.app_grocery_list_is_new(list_id))
    OR
    (status = 'pending' AND invited_by = public.app_user_id()
      AND list_id = public.app_grocery_list_id()));
DROP POLICY member_read ON public.grocery_list_members;
CREATE POLICY member_read ON public.grocery_list_members FOR SELECT
  USING (list_id = ANY (public.app_grocery_list_ids()));
DROP POLICY member_read ON public.grocery_lists;
CREATE POLICY member_read ON public.grocery_lists FOR SELECT
  USING (created_by = public.app_user_id() OR id = ANY (public.app_grocery_list_ids()));

DROP TRIGGER grocery_item_guard ON public.grocery_items;
DROP FUNCTION public.grocery_item_guard();
DROP POLICY member_delete ON public.grocery_items;
DROP POLICY member_update ON public.grocery_items;
DROP POLICY add_own ON public.grocery_items;
DROP POLICY member_read ON public.grocery_items;
CREATE POLICY owner ON public.grocery_items
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());
