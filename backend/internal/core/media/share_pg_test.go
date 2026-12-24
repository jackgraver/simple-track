package media

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

// Media shared with a grant (simple-track-173.8): Bob acts on Alice's library with X-Owner.

func TestMediaShared(t *testing.T) {
	h, api := mediaAPI(t)
	A, B := h.Alice, h.Bob
	carol := h.NewUser("carol", false)
	grant := func(a sharing.Access) {
		h.Share(A, B, sharing.Media, map[sharing.Node]sharing.Access{sharing.Media: a})
	}
	refused := func(rec *twousers.Response, need string) {
		t.Helper()
		var body struct{ Code, Node, Access string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Node+":"+body.Access != need {
			t.Fatalf("%d %s, want 403 not_shared needing %q", rec.Code, rec.Body, need)
		}
	}
	listFor := func(u twousers.User) []entryJSON {
		t.Helper()
		var out struct{ Items []entryJSON }
		api.DoFor(u, A, http.MethodGet, "/media", nil).Status(t, http.StatusOK).JSON(t, &out)
		return out.Items
	}
	book := func(title string) uint {
		return save(t, api, A, map[string]any{"type": "book", "title": title, "status": "completed"}, http.StatusCreated).ID
	}
	heatSave := save(t, api, A, heat, http.StatusCreated)
	dune, emma := book("Dune"), book("Emma")
	item := fmt.Sprintf("/media/%d", heatSave.ID)
	compare := map[string]any{"left_id": dune, "right_id": emma, "outcome": "right"}

	refused(api.DoFor(B, A, http.MethodGet, "/media", nil), "media:read")
	refused(api.DoFor(carol, A, http.MethodGet, item, nil), "media:read")

	grant(sharing.Read)
	if got := listFor(B); len(got) != 3 {
		t.Fatalf("bob reads %d of alice's saves, want 3", len(got))
	}
	var one struct{ Item entryJSON }
	api.DoFor(B, A, http.MethodGet, item, nil).Status(t, http.StatusOK).JSON(t, &one)
	if one.Item.Review != "Alice's private take" {
		t.Fatalf("bob's read of alice's heat: %+v", one.Item)
	}
	var cat struct{ Items []catalogJSON }
	api.DoFor(B, A, http.MethodGet, "/media/catalog?q=heat", nil).Status(t, http.StatusOK).JSON(t, &cat)
	if len(cat.Items) != 1 || cat.Items[0].SavedID == nil || *cat.Items[0].SavedID != heatSave.ID {
		t.Fatalf("catalog for alice should mark her save: %+v", cat.Items)
	}
	for _, path := range []string{"/media/stats", "/media/meta", "/media/ranking?type=book", "/media/comparisons", "/media/compare/next?type=book"} {
		api.DoFor(B, A, http.MethodGet, path, nil).Status(t, http.StatusOK)
	}
	refused(api.DoFor(carol, A, http.MethodGet, "/media", nil), "media:read")

	refused(api.DoFor(B, A, http.MethodPatch, item, map[string]any{"review": "Bob's take"}), "media:write")
	refused(api.DoFor(B, A, http.MethodPost, "/media", map[string]any{"type": "movie", "title": "Alien"}), "media:write")
	refused(api.DoFor(B, A, http.MethodPost, "/media/comparisons", compare), "media:write")
	refused(api.DoFor(B, A, http.MethodPut, "/media/planned/order", map[string]any{"ids": []uint{}}), "media:write")
	refused(api.DoFor(B, A, http.MethodDelete, item, nil), "media:write")

	// Lookups and catalog edits never act for someone else, whatever the grant.
	refused(api.DoFor(B, A, http.MethodGet, "/media/lookup?type=movie&q=heat", nil), ":")
	refused(api.DoFor(B, A, http.MethodPatch, fmt.Sprintf("/media/catalog/%d", heatSave.MediaItemID), map[string]any{"title": "Heat!"}), ":")

	// Row-level security holds on its own: with the app's checks skipped, a read grant still can't
	// change Alice's library.
	ctx, end := h.Ctx(B)
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	if res := database.From(ctx).Model(&UserMedia{}).Where("user_id = ?", A.ID).Update("review", "sneaky"); res.Error != nil || res.RowsAffected != 0 {
		t.Fatalf("bob changed %d of alice's saves with a read grant (%v)", res.RowsAffected, res.Error)
	}
	if err := database.From(ctx).Create(&MediaComparison{LeftID: dune, RightID: emma, Outcome: "left"}).Error; err == nil ||
		!strings.Contains(err.Error(), "row-level security") {
		t.Fatalf("bob compared alice's books with a read grant: %v", err)
	}
	_ = end(false)

	grant(sharing.Write)
	api.DoFor(B, A, http.MethodPatch, item, map[string]any{"review": "Bob's take"}).Status(t, http.StatusOK)
	var added struct{ Item entryJSON }
	api.DoFor(B, A, http.MethodPost, "/media", map[string]any{"type": "movie", "title": "Alien"}).Status(t, http.StatusCreated).JSON(t, &added)
	if added.Item.CreatedBy != B.ID {
		t.Fatalf("the catalog entry bob added is by %d, want bob", added.Item.CreatedBy)
	}
	api.DoFor(B, A, http.MethodPost, "/media/comparisons", compare).Status(t, http.StatusCreated)
	api.DoFor(B, A, http.MethodPost, "/media/ranking/moves", map[string]any{"id": dune, "below_id": emma}).Status(t, http.StatusOK)
	got := list(t, api, A)
	if len(got) != 4 {
		t.Fatalf("alice has %d saves, want bob's alien added", len(got))
	}
	for _, e := range got {
		if e.ID == heatSave.ID && e.Review != "Bob's take" {
			t.Fatalf("alice's heat after bob's edit: %+v", e)
		}
	}
	if n := countRows(t, h, `SELECT count(*) FROM media_comparisons WHERE user_id = ?`, A.ID); n != 1 {
		t.Fatalf("alice has %d comparisons, want bob's", n)
	}
	api.DoFor(B, A, http.MethodDelete, fmt.Sprintf("/media/%d", added.Item.ID), nil).Status(t, http.StatusOK)
	if got := list(t, api, B); len(got) != 0 {
		t.Fatalf("bob's own library picked up %d saves", len(got))
	}
	refused(api.DoFor(carol, A, http.MethodPatch, item, map[string]any{"review": "Carol's take"}), "media:write")

	// Feature off on either side: dormant, not gone.
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{"media": false}' WHERE id = ?`, A.ID)
	refused(api.DoFor(B, A, http.MethodGet, "/media", nil), "media:read")
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{"media": true}' WHERE id = ?`, A.ID)
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{"media": false}' WHERE id = ?`, B.ID)
	refused(api.DoFor(B, A, http.MethodGet, "/media", nil), "media:read")
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{"media": true}' WHERE id = ?`, B.ID)
	listFor(B)

	// Revoked: refused, and row-level security shows Bob nothing of Alice's.
	h.Share(A, B, sharing.Media, nil)
	refused(api.DoFor(B, A, http.MethodGet, "/media", nil), "media:read")
	ctx, end = h.Ctx(B)
	defer func() { _ = end(false) }()
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	var visible int64
	database.From(ctx).Raw(`SELECT (SELECT count(*) FROM user_media WHERE user_id = @a) + (SELECT count(*) FROM media_comparisons WHERE user_id = @a)
		+ (SELECT count(*) FROM media_rank_moves WHERE user_id = @a)`, map[string]any{"a": A.ID}).Scan(&visible)
	if visible != 0 {
		t.Fatalf("bob still sees %d of alice's media rows after the revoke", visible)
	}
}

func countRows(t *testing.T, h *twousers.Harness, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := h.Owner.Raw(query, args...).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}
