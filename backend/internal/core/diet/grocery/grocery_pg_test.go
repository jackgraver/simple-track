package grocery

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/share"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
)

// Two-user tests (Postgres only, TEST_DATABASE_URL): Alice's list, Bob's token.

func groceryAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	api := h.RouterAt("/tracking", func(g *gin.RouterGroup) { Register(g.Group("/grocery")) })
	return h, api
}

type itemJSON struct {
	ID          uint    `json:"ID"`
	Name        string  `json:"name"`
	ClientID    string  `json:"client_id"`
	CompletedAt *string `json:"completed_at"`
	UserID      *uint   `json:"user_id"`
}

func addItem(t *testing.T, api *twousers.API, u twousers.User, name, clientID string) itemJSON {
	t.Helper()
	body := map[string]any{"name": name}
	if clientID != "" {
		body["client_id"] = clientID
	}
	var out struct{ Item itemJSON }
	api.Do(u, http.MethodPost, "/grocery/items", body).Status(t, http.StatusOK).JSON(t, &out)
	return out.Item
}

func listItems(t *testing.T, api *twousers.API, u twousers.User) []itemJSON {
	t.Helper()
	var out struct{ Items []itemJSON }
	api.Do(u, http.MethodGet, "/grocery/items", nil).Status(t, http.StatusOK).JSON(t, &out)
	return out.Items
}

func suggestions(t *testing.T, api *twousers.API, u twousers.User) []string {
	t.Helper()
	var out struct{ Suggestions []string }
	api.Do(u, http.MethodGet, "/grocery/suggestions", nil).Status(t, http.StatusOK).JSON(t, &out)
	return out.Suggestions
}

func TestGrocery_eachUserSeesOnlyTheirOwn(t *testing.T) {
	h, api := groceryAPI(t)
	addItem(t, api, h.Alice, "Milk", "")
	if got := listItems(t, api, h.Bob); len(got) != 0 {
		t.Fatalf("Bob sees %+v, want none", got)
	}
	addItem(t, api, h.Bob, "Eggs", "")
	for _, tc := range []struct {
		u    twousers.User
		want string
	}{{h.Alice, "Milk"}, {h.Bob, "Eggs"}} {
		got := listItems(t, api, tc.u)
		if len(got) != 1 || got[0].Name != tc.want || got[0].UserID != nil {
			t.Fatalf("%s sees %+v, want only %q and no user_id", tc.u.Username, got, tc.want)
		}
	}
	api.Do(twousers.Anonymous, http.MethodGet, "/grocery/items", nil).Status(t, http.StatusUnauthorized)
}

func TestGrocery_someoneElsesIsNotFound(t *testing.T) {
	h, api := groceryAPI(t)
	const cid = "11111111-1111-4111-8111-0000000000a1"
	alices := addItem(t, api, h.Alice, "Milk", cid)
	missing := alices.ID + 1000

	// NotFound checks the exact body, so a missing item and Alice's answer the same.
	for _, ref := range []string{
		fmt.Sprint(alices.ID), fmt.Sprint(missing), cid, "11111111-1111-4111-8111-0000000000ff",
	} {
		api.Do(h.Bob, http.MethodPatch, "/grocery/items/"+ref+"/complete", nil).NotFound(t)
		api.Do(h.Bob, http.MethodDelete, "/grocery/items/"+ref, nil).NotFound(t)
	}
	if got := listItems(t, api, h.Alice); len(got) != 1 || got[0].CompletedAt != nil {
		t.Fatalf("Alice's item was changed by Bob: %+v", got)
	}
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", alices.ID), nil).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodDelete, "/grocery/items/"+cid, nil).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodDelete, "/grocery/items/"+cid, nil).NotFound(t)
	if got := listItems(t, api, h.Alice); len(got) != 0 {
		t.Fatalf("deleted item is still listed: %+v", got)
	}
	var kept int64
	h.Owner.Raw(`SELECT count(*) FROM grocery_items WHERE id = ? AND deleted_at IS NOT NULL`, alices.ID).Scan(&kept)
	if kept != 1 {
		t.Fatalf("deleted item's row: got %d soft-deleted, want 1", kept)
	}
}

// The same client_id is two different items for two users, and each user's replay is idempotent.
func TestGrocery_sameClientIDForTwoUsers(t *testing.T) {
	h, api := groceryAPI(t)
	const cid = "11111111-1111-4111-8111-0000000000b2"
	a := addItem(t, api, h.Alice, "Milk", cid)
	b := addItem(t, api, h.Bob, "Eggs", cid)
	if a.ID == b.ID || b.Name != "Eggs" {
		t.Fatalf("Bob's create with Alice's client_id returned %+v (Alice's is %+v)", b, a)
	}
	if again := addItem(t, api, h.Bob, "Eggs", cid); again.ID != b.ID {
		t.Fatalf("Bob's replay created a new row: %d vs %d", again.ID, b.ID)
	}
	api.Do(h.Bob, http.MethodPatch, "/grocery/items/"+cid+"/complete", nil).Status(t, http.StatusOK)
	if got := listItems(t, api, h.Alice); len(got) != 1 || got[0].CompletedAt != nil {
		t.Fatalf("Bob completing by client_id touched Alice's item: %+v", got)
	}
}

// Suggestions (history of completed items), parse matching and bulk add are per user.
func TestGrocery_suggestionsParseAndBulkArePerUser(t *testing.T) {
	h, api := groceryAPI(t)
	milk := addItem(t, api, h.Alice, "Milk", "")
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", milk.ID), nil).Status(t, http.StatusOK)
	addItem(t, api, h.Alice, "Bread", "")

	if got := suggestions(t, api, h.Alice); len(got) != 1 || got[0] != "Milk" {
		t.Fatalf("Alice's suggestions: %v", got)
	}
	if got := suggestions(t, api, h.Bob); len(got) != 0 {
		t.Fatalf("Bob sees Alice's history: %v", got)
	}

	var parsed struct{ Lines []ParsedLine }
	api.Do(h.Bob, http.MethodPost, "/grocery/items/parse", map[string]any{"text": "milk\nbread"}).Status(t, http.StatusOK).JSON(t, &parsed)
	for _, l := range parsed.Lines {
		if l.Matched || l.OnList {
			t.Fatalf("Bob's parse matched Alice's items: %+v", parsed.Lines)
		}
	}

	// Bob adds "Bread" although it is on Alice's list; it isn't skipped.
	var bulk struct {
		Items   []itemJSON
		Skipped []string
	}
	api.Do(h.Bob, http.MethodPost, "/grocery/items/bulk", map[string]any{"names": []string{"Bread", "Bread"}}).
		Status(t, http.StatusOK).JSON(t, &bulk)
	if len(bulk.Items) != 1 || len(bulk.Skipped) != 1 {
		t.Fatalf("bulk: %+v", bulk)
	}
	if got := listItems(t, api, h.Alice); len(got) != 1 || got[0].Name != "Bread" {
		t.Fatalf("Alice's list changed: %+v", got)
	}
}

func TestGrocery_createIgnoresUserIDInBody(t *testing.T) {
	h, api := groceryAPI(t)
	api.Do(h.Bob, http.MethodPost, "/grocery/items", map[string]any{"name": "Eggs", "user_id": h.Alice.ID}).Status(t, http.StatusOK)
	var owner uint
	if err := h.Owner.Raw("SELECT user_id FROM grocery_items").Scan(&owner).Error; err != nil {
		t.Fatal(err)
	}
	if owner != h.Bob.ID {
		t.Fatalf("item owned by %d, want Bob (%d)", owner, h.Bob.ID)
	}
}

func TestGrocery_rlsBackstop(t *testing.T) {
	h, api := groceryAPI(t)
	addItem(t, api, h.Alice, "Milk", "")
	err := h.Run(h.Bob, func(ctx context.Context) error {
		var rows []GroceryItem
		if err := database.From(ctx).Unscoped().Find(&rows).Error; err != nil { // no Owned scope
			return err
		}
		if len(rows) != 0 {
			t.Errorf("unscoped query as Bob returned %d of Alice's rows", len(rows))
		}
		if n := database.From(ctx).Exec("DELETE FROM grocery_items").RowsAffected; n != 0 {
			t.Errorf("unscoped delete as Bob touched %d rows", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = h.Run(h.Bob, func(ctx context.Context) error {
		return database.From(ctx).Exec("INSERT INTO grocery_items (name, user_id) VALUES ('x', ?)", h.Alice.ID).Error
	})
	if err == nil {
		t.Fatal("insert of a row for Alice as Bob succeeded; want a row-level security error")
	}
}

// Suggestions are ranked (internal/search): the ghost text only uses a suggestion that starts with
// what was typed, so prefix matches come first; a typo still finds the name; nothing of Bob's.
func TestGrocery_suggestionsRankPrefixFirst(t *testing.T) {
	h, api := groceryAPI(t)
	for _, name := range []string{"Almond Milk", "Milk", "Oat milk", "Mild Salsa", "Bananas"} {
		it := addItem(t, api, h.Alice, name, "")
		api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", it.ID), nil).Status(t, http.StatusOK)
	}
	bobs := addItem(t, api, h.Bob, "Milkshake", "")
	api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", bobs.ID), nil).Status(t, http.StatusOK)

	get := func(q string) []string {
		var out struct{ Suggestions []string }
		api.Do(h.Alice, http.MethodGet, "/grocery/suggestions?q="+q, nil).Status(t, http.StatusOK).JSON(t, &out)
		return out.Suggestions
	}
	if got := get("mil"); len(got) < 3 || got[0] != "Milk" || got[1] != "Mild Salsa" {
		t.Fatalf("mil: %v, want Milk then Mild Salsa first", got)
	}
	for _, s := range get("mil") {
		if s == "Milkshake" {
			t.Fatalf("Alice sees Bob's suggestion")
		}
	}
	if got := get("banana"); len(got) != 1 || got[0] != "Bananas" {
		t.Fatalf("banana: %v", got)
	}
	if got := get("bananna"); len(got) != 1 || got[0] != "Bananas" {
		t.Fatalf("typo: %v", got)
	}
}

// joinList puts the users in one shared list through the sharing API: each invites the next, so
// later members join through someone other than the creator.
func joinList(t *testing.T, h *twousers.Harness, users ...twousers.User) {
	t.Helper()
	api := h.RouterAt("/sharing", share.Register)
	for i := 1; i < len(users); i++ {
		api.Do(users[i-1], http.MethodPost, "/grocery/invites", map[string]any{"user_id": users[i].ID}).Status(t, http.StatusOK)
		var g share.Grocery
		api.Do(users[i], http.MethodGet, "/grocery", nil).Status(t, http.StatusOK).JSON(t, &g)
		if len(g.Invites) != 1 {
			t.Fatalf("%s has %d invites, want 1", users[i].Username, len(g.Invites))
		}
		api.Do(users[i], http.MethodPost, fmt.Sprintf("/grocery/invites/%d/accept", g.Invites[0].ID), nil).Status(t, http.StatusOK)
	}
}

func leaveList(t *testing.T, h *twousers.Harness, u twousers.User) {
	t.Helper()
	h.RouterAt("/sharing", share.Register).Do(u, http.MethodPost, "/grocery/leave", nil).Status(t, http.StatusOK)
}

// names is the list as u sees it: "name/adder" in list order.
func names(t *testing.T, api *twousers.API, u twousers.User) string {
	t.Helper()
	var out struct {
		Items []struct {
			Name    string `json:"name"`
			AddedBy uint   `json:"added_by"`
		}
	}
	api.Do(u, http.MethodGet, "/grocery/items", nil).Status(t, http.StatusOK).JSON(t, &out)
	s := ""
	for _, it := range out.Items {
		s += fmt.Sprintf("%s/%d ", it.Name, it.AddedBy)
	}
	return s
}

// Alice invites Bob, Bob invites Carol: all three see one list made of everyone's items, and any
// of them ticks, moves or deletes any item. The admin, not in the list, sees only their own.
func TestGrocery_sharedListMergesMembers(t *testing.T) {
	h, api := groceryAPI(t)
	A, B := h.Alice, h.Bob
	C := h.NewUser("carol", false)
	joinList(t, h, A, B, C)

	milk := addItem(t, api, A, "Milk", "")
	addItem(t, api, B, "Eggs", "")
	const breadCID = "11111111-1111-4111-8111-0000000000c1"
	bread := addItem(t, api, C, "Bread", breadCID)
	addItem(t, api, h.Admin, "Coffee", "")

	want := fmt.Sprintf("Milk/%d Eggs/%d Bread/%d ", A.ID, B.ID, C.ID)
	for _, u := range []twousers.User{A, B, C} {
		if got := names(t, api, u); got != want {
			t.Fatalf("%s sees %q, want %q", u.Username, got, want)
		}
	}
	if got := names(t, api, h.Admin); got != fmt.Sprintf("Coffee/%d ", h.Admin.ID) {
		t.Fatalf("admin (not a member) sees %q", got)
	}

	api.Do(B, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/move-to-bottom", milk.ID), nil).Status(t, http.StatusOK)
	if got, want := names(t, api, C), fmt.Sprintf("Eggs/%d Bread/%d Milk/%d ", B.ID, C.ID, A.ID); got != want {
		t.Fatalf("after Bob moved Alice's milk, Carol sees %q, want %q", got, want)
	}
	api.Do(C, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", milk.ID), nil).Status(t, http.StatusOK)
	api.Do(A, http.MethodDelete, "/grocery/items/"+breadCID, nil).Status(t, http.StatusOK)
	api.Do(A, http.MethodDelete, fmt.Sprintf("/grocery/items/%d", bread.ID), nil).NotFound(t)
	if got, want := names(t, api, A), fmt.Sprintf("Eggs/%d ", B.ID); got != want {
		t.Fatalf("Alice sees %q, want %q", got, want)
	}
	if got := names(t, api, C); got != fmt.Sprintf("Eggs/%d ", B.ID) {
		t.Fatalf("Carol sees %q", got)
	}

	// The admin can't reach the list's items by id.
	api.Do(h.Admin, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", bread.ID), nil).NotFound(t)
	api.Do(h.Admin, http.MethodDelete, fmt.Sprintf("/grocery/items/%d", milk.ID), nil).NotFound(t)
}

// Adding skips names already on the list whoever added them, and suggestions and parse matching
// draw on the whole list's history. New items are the adder's.
func TestGrocery_sharedListDedupesAndSuggests(t *testing.T) {
	h, api := groceryAPI(t)
	A, B := h.Alice, h.Bob
	C := h.NewUser("carol", false)
	joinList(t, h, A, B, C)

	milk := addItem(t, api, A, "Milk", "")
	api.Do(A, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", milk.ID), nil).Status(t, http.StatusOK)
	addItem(t, api, B, "Eggs", "")

	var bulk struct {
		Items []struct {
			Name    string `json:"name"`
			AddedBy uint   `json:"added_by"`
		}
		Skipped []string
	}
	api.Do(C, http.MethodPost, "/grocery/items/bulk", map[string]any{"names": []string{"eggs", "Milk", "Bread"}}).
		Status(t, http.StatusOK).JSON(t, &bulk)
	if len(bulk.Skipped) != 1 || bulk.Skipped[0] != "eggs" || len(bulk.Items) != 2 {
		t.Fatalf("Carol's bulk add: %+v, want eggs skipped (Bob's), Milk and Bread added", bulk)
	}
	for _, it := range bulk.Items {
		if it.AddedBy != C.ID {
			t.Fatalf("Carol's %s is stamped %d", it.Name, it.AddedBy)
		}
	}

	if got := suggestions(t, api, C); len(got) != 1 || got[0] != "Milk" {
		t.Fatalf("Carol's suggestions %v, want Alice's Milk", got)
	}
	var parsed struct{ Lines []ParsedLine }
	api.Do(C, http.MethodPost, "/grocery/items/parse", map[string]any{"text": "milk\neggs\ncheese"}).Status(t, http.StatusOK).JSON(t, &parsed)
	if len(parsed.Lines) != 3 || !parsed.Lines[0].Matched || !parsed.Lines[1].OnList || parsed.Lines[2].Matched {
		t.Fatalf("Carol's parse: %+v, want milk known, eggs on the list, cheese new", parsed.Lines)
	}
	if got := suggestions(t, api, h.Admin); len(got) != 0 {
		t.Fatalf("admin sees the list's history: %v", got)
	}
}

// A member who leaves takes the items they added, history included, and stops seeing the rest.
func TestGrocery_leavingTakesYourItems(t *testing.T) {
	h, api := groceryAPI(t)
	A, B := h.Alice, h.Bob
	C := h.NewUser("carol", false)
	joinList(t, h, A, B, C)

	addItem(t, api, A, "Milk", "")
	eggs := addItem(t, api, B, "Eggs", "")
	bread := addItem(t, api, C, "Bread", "")
	api.Do(A, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", bread.ID), nil).Status(t, http.StatusOK)

	leaveList(t, h, B)
	if got, want := names(t, api, A), fmt.Sprintf("Milk/%d ", A.ID); got != want {
		t.Fatalf("Alice sees %q after Bob left, want %q", got, want)
	}
	if got, want := names(t, api, B), fmt.Sprintf("Eggs/%d ", B.ID); got != want {
		t.Fatalf("Bob sees %q after leaving, want %q", got, want)
	}
	if got := suggestions(t, api, B); len(got) != 0 {
		t.Fatalf("Bob keeps the list's history: %v", got)
	}
	if got := suggestions(t, api, A); len(got) != 1 || got[0] != "Bread" {
		t.Fatalf("Alice's suggestions %v, want Carol's Bread", got)
	}
	api.Do(A, http.MethodPatch, fmt.Sprintf("/grocery/items/%d/complete", eggs.ID), nil).NotFound(t)

	// Carol leaving leaves Alice alone, which dissolves the list.
	leaveList(t, h, C)
	if got, want := names(t, api, A), fmt.Sprintf("Milk/%d ", A.ID); got != want {
		t.Fatalf("Alice alone sees %q, want %q", got, want)
	}
	if got := suggestions(t, api, A); len(got) != 0 {
		t.Fatalf("Alice alone keeps Carol's history: %v", got)
	}
}

// Row-level security, without the app's scope: members reach each other's rows, an insert is the
// caller's own, nobody moves an item to another member, and non-members reach nothing.
func TestGrocery_sharedListRLS(t *testing.T) {
	h, api := groceryAPI(t)
	A, B := h.Alice, h.Bob
	C := h.NewUser("carol", false)
	joinList(t, h, A, B)
	addItem(t, api, A, "Milk", "")
	addItem(t, api, B, "Eggs", "")

	count := func(u twousers.User) int64 {
		t.Helper()
		var n int64
		if err := h.Run(u, func(ctx context.Context) error {
			return database.From(ctx).Raw("SELECT count(*) FROM grocery_items").Scan(&n).Error
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	exec := func(u twousers.User, sql string, args ...any) (int64, error) {
		var n int64
		err := h.Run(u, func(ctx context.Context) error {
			res := database.From(ctx).Exec(sql, args...)
			n = res.RowsAffected
			return res.Error
		})
		return n, err
	}
	if n := count(B); n != 2 {
		t.Fatalf("Bob sees %d rows, want 2", n)
	}
	if n := count(C); n != 0 {
		t.Fatalf("Carol (not a member) sees %d rows", n)
	}
	if n, err := exec(C, "UPDATE grocery_items SET name = 'x'"); err != nil || n != 0 {
		t.Fatalf("Carol's update: %d rows, %v", n, err)
	}
	if n, err := exec(C, "DELETE FROM grocery_items"); err != nil || n != 0 {
		t.Fatalf("Carol's delete: %d rows, %v", n, err)
	}
	if _, err := exec(B, "INSERT INTO grocery_items (name, user_id) VALUES ('x', ?)", A.ID); err == nil {
		t.Fatal("Bob inserted an item as Alice")
	}
	if _, err := exec(B, "UPDATE grocery_items SET user_id = ? WHERE name = 'Milk'", B.ID); err == nil {
		t.Fatal("Bob took over Alice's item")
	}
	if n, err := exec(B, "UPDATE grocery_items SET name = 'Oat milk' WHERE name = 'Milk'"); err != nil || n != 1 {
		t.Fatalf("Bob renaming Alice's item: %d rows, %v", n, err)
	}
	if n, err := exec(B, "DELETE FROM grocery_items WHERE name = 'Oat milk'"); err != nil || n != 1 {
		t.Fatalf("Bob deleting Alice's item: %d rows, %v", n, err)
	}
}
