package share_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/share"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

func setOverrides(t *testing.T, h *twousers.Harness, u twousers.User, json string) {
	t.Helper()
	if err := h.Owner.Exec(`UPDATE users SET feature_overrides = ?::jsonb WHERE id = ?`, json, u.ID).Error; err != nil {
		t.Fatal(err)
	}
}

func events(t *testing.T, h *twousers.Harness, event string) int64 {
	t.Helper()
	var n int64
	if err := h.Owner.Raw(`SELECT count(*) FROM auth_events WHERE event = ?`, event).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPeople(t *testing.T) {
	h := twousers.New(t)
	gone := h.NewUser("gone", false)
	h.Owner.Exec(`UPDATE users SET disabled_at = now() WHERE id = ?`, gone.ID)
	api := h.RouterAt("/sharing", share.Register)

	var people []share.Person
	api.Do(h.Alice, "GET", "/people", nil).Status(t, http.StatusOK).JSON(t, &people)
	var names []string
	for _, p := range people {
		names = append(names, p.Username)
	}
	if fmt.Sprint(names) != "[admin bob]" {
		t.Fatalf("people %v, want [admin bob] (not herself, not disabled accounts)", names)
	}
	if len(people[1].Features) == 0 {
		t.Fatal("people carry their features, for the 'off for them' hints")
	}
}

func TestGrants(t *testing.T) {
	h := twousers.New(t)
	A, B := h.Alice, h.Bob
	api := h.RouterAt("/sharing", share.Register)
	put := func(u twousers.User, grantee uint, node, access string) *twousers.Response {
		return api.Do(u, "PUT", "/grants", map[string]any{"grantee_id": grantee, "node": node, "access": access})
	}
	outgoing := func() string {
		t.Helper()
		var g share.Grants
		api.Do(A, "GET", "/grants", nil).Status(t, http.StatusOK).JSON(t, &g)
		var out []string
		for _, o := range g.Outgoing {
			if o.GranteeID != B.ID {
				t.Fatalf("outgoing to %d, want only bob", o.GranteeID)
			}
			out = append(out, fmt.Sprintf("%s:%s", o.Node, o.Access))
		}
		return fmt.Sprint(out)
	}
	wantOutgoing := func(want string) {
		t.Helper()
		if got := outgoing(); got != want {
			t.Fatalf("alice's grants %s, want %s", got, want)
		}
	}

	put(A, A.ID, "diet", "read").Status(t, http.StatusBadRequest)
	put(A, B.ID, "grocery", "read").Status(t, http.StatusBadRequest)
	put(A, B.ID, "diet", "edit").Status(t, http.StatusBadRequest)
	put(A, B.ID, "diet.plans", "none").Status(t, http.StatusBadRequest) // parts can't be hidden
	put(A, 999999, "diet", "read").Status(t, http.StatusNotFound)
	put(A, B.ID, "diet.plans", "read").Status(t, http.StatusConflict) // diet isn't shared yet

	put(A, B.ID, "diet", "write").Status(t, http.StatusOK)
	wantOutgoing("[diet:write]")
	put(A, B.ID, "diet.plans", "read").Status(t, http.StatusOK)
	wantOutgoing("[diet:write diet.plans:read]")
	put(A, B.ID, "diet.plans", "write").Status(t, http.StatusOK) // same as diet: no grant of its own
	wantOutgoing("[diet:write]")
	put(A, B.ID, "diet.plans", "read").Status(t, http.StatusOK)
	put(A, B.ID, "diet", "read").Status(t, http.StatusOK) // the plans grant no longer narrows anything
	wantOutgoing("[diet:read]")
	put(A, B.ID, "diet.plans", "write").Status(t, http.StatusBadRequest) // a part can't widen
	put(A, B.ID, "diet", "write").Status(t, http.StatusOK)
	put(A, B.ID, "diet.plans", "read").Status(t, http.StatusOK)
	put(A, B.ID, "media", "write").Status(t, http.StatusOK)
	wantOutgoing("[diet:write diet.plans:read media:write]")

	incoming := func() map[string]share.IncomingGrant {
		t.Helper()
		var g share.Grants
		api.Do(B, "GET", "/grants", nil).Status(t, http.StatusOK).JSON(t, &g)
		out := map[string]share.IncomingGrant{}
		for _, in := range g.Incoming {
			if in.OwnerID != A.ID {
				t.Fatalf("incoming from %d, want only alice", in.OwnerID)
			}
			out[string(in.Node)] = in
		}
		return out
	}
	got := incoming()
	if got["diet"].Access != sharing.Write || !got["diet"].Active || got["diet.plans"].Access != sharing.Read ||
		got["media"].Access != sharing.Write || !got["media"].Active {
		t.Fatalf("bob's incoming %+v", got)
	}

	setOverrides(t, h, A, `{"media": false}`)
	setOverrides(t, h, B, `{"diet": false, "media": true}`)
	got = incoming()
	if got["diet"].Active || got["diet.plans"].Active || got["media"].Active {
		t.Fatalf("with diet off for bob and media off for alice, every grant should be dormant: %+v", got)
	}

	put(A, B.ID, "diet", "inherit").Status(t, http.StatusOK)
	put(A, B.ID, "diet", "none").Status(t, http.StatusOK)
	wantOutgoing("[media:write]")
	if n := events(t, h, "grant_changed"); n != 9 {
		t.Fatalf("%d grant_changed events, want 9 (one per change; the second removal changed nothing)", n)
	}
}

func TestRevokeFromDisabledAccount(t *testing.T) {
	h := twousers.New(t)
	A, B := h.Alice, h.Bob
	api := h.RouterAt("/sharing", share.Register)
	put := func(access string) *twousers.Response {
		return api.Do(A, "PUT", "/grants", map[string]any{"grantee_id": B.ID, "node": "diet", "access": access})
	}

	put("write").Status(t, http.StatusOK)
	if err := h.Owner.Exec(`UPDATE users SET disabled_at = now() WHERE id = ?`, B.ID).Error; err != nil {
		t.Fatal(err)
	}
	put("read").Status(t, http.StatusNotFound)

	var g share.Grants
	put("inherit").Status(t, http.StatusOK).JSON(t, &g)
	if len(g.Outgoing) != 0 {
		t.Fatalf("alice still shares %+v with a disabled account", g.Outgoing)
	}
}

func TestGroceryList(t *testing.T) {
	h := twousers.New(t)
	A, B, admin := h.Alice, h.Bob, h.Admin
	carol := h.NewUser("carol", false)
	api := h.RouterAt("/sharing", share.Register)

	get := func(u twousers.User) share.Grocery {
		t.Helper()
		var g share.Grocery
		api.Do(u, "GET", "/grocery", nil).Status(t, http.StatusOK).JSON(t, &g)
		return g
	}
	members := func(u twousers.User) string {
		t.Helper()
		g := get(u)
		if g.List == nil {
			return "none"
		}
		s := ""
		for _, m := range g.List.Members {
			s += m.Username + ":" + m.Status + " "
		}
		return s
	}
	expect := func(u twousers.User, want string) {
		t.Helper()
		if got := members(u); got != want {
			t.Fatalf("%s's list: %q, want %q", u.Username, got, want)
		}
	}
	invite := func(u, them twousers.User) *twousers.Response {
		return api.Do(u, "POST", "/grocery/invites", map[string]any{"user_id": them.ID})
	}
	inviteFrom := func(u twousers.User) uint {
		t.Helper()
		g := get(u)
		if len(g.Invites) != 1 {
			t.Fatalf("%s has %d invites, want 1", u.Username, len(g.Invites))
		}
		return g.Invites[0].ID
	}

	expect(A, "none")
	invite(A, A).Status(t, http.StatusBadRequest)
	invite(A, B).Status(t, http.StatusOK)
	expect(A, "alice:accepted bob:pending ")
	expect(B, "none")
	invite(A, B).Status(t, http.StatusConflict)
	l1 := inviteFrom(B)
	api.Do(B, "POST", fmt.Sprintf("/grocery/invites/%d/accept", l1), nil).Status(t, http.StatusOK)
	expect(B, "alice:accepted bob:accepted ")

	// Carol has her own list with the admin; joining Bob's leaves it, which dissolves it.
	invite(carol, admin).Status(t, http.StatusOK)
	api.Do(admin, "POST", fmt.Sprintf("/grocery/invites/%d/accept", inviteFrom(admin)), nil).Status(t, http.StatusOK)
	expect(admin, "carol:accepted admin:accepted ")
	invite(B, carol).Status(t, http.StatusOK)
	api.Do(carol, "POST", fmt.Sprintf("/grocery/invites/%d/accept", inviteFrom(carol)), nil).Status(t, http.StatusOK)
	expect(A, "alice:accepted bob:accepted carol:accepted ")
	expect(admin, "none")

	invite(A, admin).Status(t, http.StatusOK)
	api.Do(B, "DELETE", fmt.Sprintf("/grocery/members/%d", admin.ID), nil).Status(t, http.StatusOK)
	if len(get(admin).Invites) != 0 {
		t.Fatal("cancelled invite still there")
	}
	api.Do(B, "DELETE", fmt.Sprintf("/grocery/members/%d", carol.ID), nil).Status(t, http.StatusNotFound) // accepted, not an invite
	invite(A, admin).Status(t, http.StatusOK)
	api.Do(admin, "DELETE", fmt.Sprintf("/grocery/invites/%d", inviteFrom(admin)), nil).Status(t, http.StatusOK)
	api.Do(admin, "DELETE", fmt.Sprintf("/grocery/invites/%d", l1), nil).Status(t, http.StatusNotFound)
	api.Do(admin, "POST", fmt.Sprintf("/grocery/invites/%d/accept", l1), nil).Status(t, http.StatusNotFound)

	api.Do(B, "POST", "/grocery/leave", nil).Status(t, http.StatusOK)
	expect(A, "alice:accepted carol:accepted ")
	expect(B, "none")
	api.Do(B, "POST", "/grocery/leave", nil).Status(t, http.StatusNotFound)

	setOverrides(t, h, admin, `{"diet": false}`)
	h.Owner.Exec(`UPDATE users SET is_admin = false WHERE id = ?`, admin.ID) // admins have every feature
	invite(A, admin).Status(t, http.StatusConflict)
	setOverrides(t, h, B, `{"diet": false}`)
	invite(B, A).Status(t, http.StatusForbidden)

	for event, want := range map[string]int64{"grocery_invited": 5, "grocery_joined": 3, "grocery_left": 2, "grocery_declined": 1, "grocery_invite_cancelled": 1} {
		if n := events(t, h, event); n != want {
			t.Errorf("%d %s events, want %d", n, event, want)
		}
	}
}
