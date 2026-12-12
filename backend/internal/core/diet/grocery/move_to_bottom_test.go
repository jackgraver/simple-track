package grocery

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
)

func TestMoveItemToBottom_reordersActiveList(t *testing.T) {
	t.Cleanup(clock.Reset)
	db := groceryTestDB(t)
	ctx := asUser(db, 1)
	at := func(h int) { clock.Set(time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC)) }

	at(10)
	milk, err := CreateItem(ctx, "Milk", "")
	if err != nil {
		t.Fatal(err)
	}
	at(11)
	if _, err := CreateItem(ctx, "Eggs", ""); err != nil {
		t.Fatal(err)
	}
	at(12)
	if _, err := MoveItemToBottom(ctx, itemRef{id: milk.ID}); err != nil {
		t.Fatal(err)
	}

	rows, err := ListActiveItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Name != "Eggs" || rows[1].Name != "Milk" {
		t.Fatalf("want Eggs then Milk, got %+v", rows)
	}
}

func TestMoveItemToBottom_byClientIDAndUnknown(t *testing.T) {
	r, post := groceryRouter(t)
	const cid = "88888888-8888-4888-8888-888888888888"
	if w := post(`{"name": "bread", "client_id": "` + cid + `"}`); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	patch := func(id string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/grocery/items/"+id+"/move-to-bottom", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := patch(cid); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"bread"`) {
		t.Fatalf("move by client_id: %d %s", w.Code, w.Body.String())
	}
	if w := patch("99999999-9999-4999-8999-999999999999"); w.Code != http.StatusNotFound {
		t.Fatalf("unknown client_id: %d %s", w.Code, w.Body.String())
	}
}
