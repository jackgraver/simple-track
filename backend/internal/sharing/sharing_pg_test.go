package sharing_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

func exec(h *twousers.Harness, u twousers.User, sql string, args ...any) (int64, error) {
	var n int64
	err := h.Run(u, func(ctx context.Context) error {
		res := database.From(ctx).Exec(sql, args...)
		n = res.RowsAffected
		return res.Error
	})
	return n, err
}

func mustExec(t *testing.T, h *twousers.Harness, u twousers.User, want int64, sql string, args ...any) {
	t.Helper()
	n, err := exec(h, u, sql, args...)
	if err != nil {
		t.Fatalf("%s as %s: %v", sql, u.Username, err)
	}
	if n != want {
		t.Fatalf("%s as %s: %d rows, want %d", sql, u.Username, n, want)
	}
}

func mustFail(t *testing.T, h *twousers.Harness, u twousers.User, sql string, args ...any) {
	t.Helper()
	if _, err := exec(h, u, sql, args...); err == nil {
		t.Fatalf("%s as %s: succeeded, want an error", sql, u.Username)
	}
}

func scalar[T any](t *testing.T, h *twousers.Harness, u twousers.User, sql string, args ...any) T {
	t.Helper()
	var v T
	if err := h.Run(u, func(ctx context.Context) error {
		return database.From(ctx).Raw(sql, args...).Row().Scan(&v)
	}); err != nil {
		t.Fatalf("%s as %s: %v", sql, u.Username, err)
	}
	return v
}

// ids returns the elements of the bigint[] expression expr, evaluated as u, sorted.
func ids(t *testing.T, h *twousers.Harness, u twousers.User, expr string, args ...any) []int64 {
	t.Helper()
	var got []int64
	if err := h.Run(u, func(ctx context.Context) error {
		return database.From(ctx).Raw(`SELECT x FROM unnest(`+expr+`) x ORDER BY 1`, args...).Scan(&got).Error
	}); err != nil {
		t.Fatalf("%s as %s: %v", expr, u.Username, err)
	}
	return got
}

func want(users ...twousers.User) []int64 {
	out := make([]int64, len(users))
	for i, u := range users {
		out[i] = int64(u.ID)
	}
	slices.Sort(out)
	return out
}

func assertIDs(t *testing.T, label string, got, want []int64) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", label, got, want)
	}
}

// sharing_nodes and the share_access enum hold exactly the registry's nodes and accesses.
func TestRegistryMatchesSchema(t *testing.T) {
	h := twousers.New(t)
	var nodes []string
	if err := h.Owner.Raw(`SELECT node::text FROM sharing_nodes ORDER BY 1`).Scan(&nodes).Error; err != nil {
		t.Fatal(err)
	}
	var registered []string
	for _, p := range sharing.All {
		registered = append(registered, string(p.Node))
	}
	slices.Sort(registered)
	if !slices.Equal(nodes, registered) {
		t.Errorf("sharing_nodes %v, registry %v: add a migration that changes sharing_nodes", nodes, registered)
	}
	var accesses []string
	if err := h.Owner.Raw(`SELECT unnest(enum_range(NULL::share_access))::text`).Scan(&accesses).Error; err != nil {
		t.Fatal(err)
	}
	if want := []string{sharing.Read.String(), sharing.Write.String()}; !slices.Equal(accesses, want) {
		t.Errorf("share_access %v, want %v in that order", accesses, want)
	}
}

// A bare call to a helper that doesn't depend on the row (app_owners() and the grocery list
// helpers) runs once per row; as a scalar subquery it runs once per statement.
func TestPoliciesCallHelpersOnce(t *testing.T) {
	h := twousers.New(t)
	for _, fn := range []string{"app_owners", "app_grocery_members", "app_grocery_list_ids", "app_grocery_list_id"} {
		var bare []string
		err := h.Owner.Raw(`SELECT tablename || '.' || policyname FROM pg_policies
			WHERE schemaname = 'public'
			  AND (regexp_count(coalesce(qual, ''), @call) > regexp_count(coalesce(qual, ''), 'SELECT ' || @call)
			    OR regexp_count(coalesce(with_check, ''), @call) > regexp_count(coalesce(with_check, ''), 'SELECT ' || @call))
			ORDER BY 1`, sql.Named("call", `\m`+fn+`\(`)).Scan(&bare).Error
		if err != nil {
			t.Fatal(err)
		}
		if len(bare) > 0 {
			t.Errorf("policies call %s() outside a subquery, write e.g. user_id = ANY ((SELECT public.%s(...))::bigint[]): %v", fn, fn, bare)
		}
	}
}

func TestAccessGrants(t *testing.T) {
	h := twousers.New(t)
	A, B, admin := h.Alice, h.Bob, h.Admin
	carol := h.NewUser("carol", false)
	grant := `INSERT INTO access_grants (owner_id, grantee_id, node, access) VALUES (?, ?, ?, ?)`

	mustExec(t, h, A, 1, grant, A.ID, B.ID, "diet", "write")
	mustExec(t, h, A, 1, grant, A.ID, carol.ID, "media", "read")
	mustFail(t, h, B, grant, A.ID, B.ID, "finances", "write") // only the owner grants
	mustFail(t, h, A, grant, A.ID, A.ID, "gym", "read")
	mustFail(t, h, A, grant, A.ID, B.ID, "diet.water", "read") // not a registered node

	countGrants := `SELECT count(*) FROM access_grants`
	for _, c := range []struct {
		u    twousers.User
		want int64
	}{{A, 2}, {B, 1}, {carol, 1}, {admin, 0}} {
		if got := scalar[int64](t, h, c.u, countGrants); got != c.want {
			t.Errorf("%s sees %d grants, want %d", c.u.Username, got, c.want)
		}
	}

	mustExec(t, h, B, 0, `UPDATE access_grants SET access = 'read' WHERE grantee_id = ?`, B.ID)
	mustExec(t, h, B, 0, `DELETE FROM access_grants WHERE grantee_id = ?`, B.ID)
	mustExec(t, h, A, 1, grant, A.ID, B.ID, "diet.plans", "read")

	owners := `app_owners(?, ?)`
	assertIDs(t, "bob diet read", ids(t, h, B, owners, "diet", "read"), want(A, B))
	assertIDs(t, "bob diet write", ids(t, h, B, owners, "diet", "write"), want(A, B))
	assertIDs(t, "bob diet.plans read", ids(t, h, B, owners, "diet.plans", "read"), want(A, B))
	assertIDs(t, "bob diet.plans write", ids(t, h, B, owners, "diet.plans", "write"), want(B))
	assertIDs(t, "bob media read", ids(t, h, B, owners, "media", "read"), want(B))
	assertIDs(t, "carol media write", ids(t, h, carol, owners, "media", "write"), want(carol))
	assertIDs(t, "alice diet read", ids(t, h, A, owners, "diet", "read"), want(A))
	assertIDs(t, "no identity", ids(t, h, twousers.Anonymous, owners, "diet", "read"), nil)

	mustExec(t, h, A, 1, `DELETE FROM access_grants WHERE grantee_id = ? AND node = 'diet'`, B.ID)
	assertIDs(t, "bob diet.plans read with only the plans grant", ids(t, h, B, owners, "diet.plans", "read"), want(B))
}

// app_owners() and sharing.Resolve are one rule written twice: they agree on every combination of
// grants on the diet tree.
func TestResolveMatchesSQL(t *testing.T) {
	h := twousers.New(t)
	A, B := h.Alice, h.Bob
	accesses := []sharing.Access{sharing.None, sharing.Read, sharing.Write}
	for _, onDiet := range accesses {
		for _, onPlans := range accesses {
			grants := map[sharing.Node]sharing.Access{}
			if onDiet != sharing.None {
				grants[sharing.Diet] = onDiet
			}
			if onPlans != sharing.None {
				grants[sharing.DietPlans] = onPlans
			}
			h.Share(A, B, sharing.Diet, grants)
			for _, node := range []sharing.Node{sharing.Diet, sharing.DietPlans} {
				for _, need := range []sharing.Access{sharing.Read, sharing.Write} {
					inSQL := slices.Contains(ids(t, h, B, `app_owners(?, ?)`, node, need), int64(A.ID))
					if inGo := sharing.Resolve(grants, node) >= need; inSQL != inGo {
						t.Errorf("grants %v, %s %s: SQL says %v, Resolve says %v", grants, node, need, inSQL, inGo)
					}
				}
			}
		}
	}
}

// A shared grocery list is everyone who accepted an invite to it, invited by any member.
func TestGroceryLists(t *testing.T) {
	h := twousers.New(t)
	A, B := h.Alice, h.Bob
	carol := h.NewUser("carol", false)

	newList := func(u twousers.User) int64 {
		t.Helper()
		id := scalar[int64](t, h, u, `INSERT INTO grocery_lists (created_by) VALUES (?) RETURNING id`, u.ID)
		mustExec(t, h, u, 1, `INSERT INTO grocery_list_members (list_id, user_id, status, accepted_at) VALUES (?, ?, 'accepted', now())`, id, u.ID)
		return id
	}
	invite := `INSERT INTO grocery_list_members (list_id, user_id, status, invited_by) VALUES (?, ?, 'pending', ?)`
	accept := `UPDATE grocery_list_members SET status = 'accepted', accepted_at = now() WHERE list_id = ? AND user_id = ?`
	leave := `DELETE FROM grocery_list_members WHERE list_id = ? AND user_id = ?`
	members := `app_grocery_members()`
	lists := func() int64 { return scalarOwner(t, h, `SELECT count(*) FROM grocery_lists`) }

	l1 := newList(A)
	mustFail(t, h, B, `INSERT INTO grocery_list_members (list_id, user_id, status, accepted_at) VALUES (?, ?, 'accepted', now())`, l1, B.ID)
	mustFail(t, h, B, invite, l1, carol.ID, B.ID) // not a member

	mustExec(t, h, A, 1, invite, l1, B.ID, A.ID)
	if n := scalar[int64](t, h, B, `SELECT count(*) FROM grocery_list_members WHERE list_id = ?`, l1); n != 2 {
		t.Errorf("bob (invited) sees %d members, want 2", n)
	}
	if n := scalar[int64](t, h, carol, `SELECT count(*) FROM grocery_list_members`); n != 0 {
		t.Errorf("carol sees %d member rows, want 0", n)
	}
	assertIDs(t, "alice before bob accepts", ids(t, h, A, members), want(A))
	mustExec(t, h, A, 0, accept, l1, B.ID) // only the invitee accepts

	l2 := newList(carol)
	mustFail(t, h, B, `UPDATE grocery_list_members SET status = 'accepted', accepted_at = now(), list_id = ? WHERE list_id = ? AND user_id = ?`, l2, l1, B.ID)
	mustExec(t, h, B, 1, accept, l1, B.ID)
	assertIDs(t, "alice", ids(t, h, A, members), want(A, B))
	assertIDs(t, "bob", ids(t, h, B, members), want(A, B))
	assertIDs(t, "carol in her own list", ids(t, h, carol, members), want(carol))

	// Bob invites Carol: she has to leave her list first, which dissolves it.
	mustExec(t, h, B, 1, invite, l1, carol.ID, B.ID)
	mustFail(t, h, carol, accept, l1, carol.ID)
	mustExec(t, h, carol, 1, leave, l2, carol.ID)
	if n := lists(); n != 1 {
		t.Fatalf("%d lists after carol left hers, want 1", n)
	}
	mustExec(t, h, carol, 1, accept, l1, carol.ID)
	for _, u := range []twousers.User{A, B, carol} {
		assertIDs(t, u.Username, ids(t, h, u, members), want(A, B, carol))
	}

	mustExec(t, h, A, 0, leave, l1, carol.ID) // can't remove another member
	mustExec(t, h, B, 1, leave, l1, B.ID)
	assertIDs(t, "alice after bob left", ids(t, h, A, members), want(A, carol))
	assertIDs(t, "bob after leaving", ids(t, h, B, members), want(B))
	mustExec(t, h, A, 1, leave, l1, A.ID)
	if n := lists(); n != 0 {
		t.Fatalf("%d lists with only carol left, want 0", n)
	}
	assertIDs(t, "carol alone", ids(t, h, carol, members), want(carol))

	// A declined or cancelled invite to a list nobody else joined dissolves it.
	l3 := newList(A)
	mustExec(t, h, A, 1, invite, l3, B.ID, A.ID)
	mustExec(t, h, B, 1, leave, l3, B.ID)
	l4 := newList(A)
	mustExec(t, h, A, 1, invite, l4, carol.ID, A.ID)
	mustExec(t, h, B, 0, leave, l4, carol.ID)
	mustExec(t, h, A, 1, leave, l4, carol.ID)
	if n := lists(); n != 0 {
		t.Fatalf("%d lists after a decline and a cancel, want 0", n)
	}
}

func scalarOwner(t *testing.T, h *twousers.Harness, sql string) int64 {
	t.Helper()
	var n int64
	if err := h.Owner.Raw(sql).Row().Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
