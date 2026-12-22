package money

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

// Finances shared with a grant (simple-track-173.7): Bob acts on Alice's finances with X-Owner.

func TestFinancesShared(t *testing.T) {
	h, api := moneyAPI(t)
	A, B := h.Alice, h.Bob
	grant := func(access sharing.Access) {
		h.Share(A, B, sharing.Finances, map[sharing.Node]sharing.Access{sharing.Finances: access})
	}
	features := func(u twousers.User, overrides string) {
		t.Helper()
		if err := h.Owner.Exec(`UPDATE users SET feature_overrides = ? WHERE id = ?`, overrides, u.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	refused := func(rec *twousers.Response, need string) {
		t.Helper()
		var body struct{ Code, Node, Access string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Node+":"+body.Access != need {
			t.Fatalf("%d %s, want 403 not_shared needing %s", rec.Code, rec.Body, need)
		}
	}
	accountsOf := func(u, owner twousers.User) []accountJSON {
		t.Helper()
		var out struct{ Accounts []accountJSON }
		api.DoFor(u, owner, http.MethodGet, "/money/accounts", nil).Status(t, http.StatusOK).JSON(t, &out)
		return out.Accounts
	}
	count := func(query string, args ...any) int64 {
		t.Helper()
		var n int64
		if err := h.Owner.Raw(query, args...).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	// visibleTo is how many of Alice's finance rows u's own queries see, with the app's checks
	// skipped: what row-level security alone allows.
	visibleTo := func(u twousers.User) int64 {
		t.Helper()
		ctx, end := h.Ctx(u)
		defer func() { _ = end(false) }()
		if err := database.SetOwner(ctx, A.ID); err != nil {
			t.Fatal(err)
		}
		var n int64
		if err := database.From(ctx).Raw(`SELECT (SELECT count(*) FROM investment_accounts WHERE user_id = @a)
			+ (SELECT count(*) FROM account_balances WHERE user_id = @a) + (SELECT count(*) FROM investment_deposits WHERE user_id = @a)
			+ (SELECT count(*) FROM investment_contribution_room WHERE user_id = @a)`, map[string]any{"a": A.ID}).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}

	year := time.Now().Year()
	h.Owner.Exec(`UPDATE users SET birth_year = 1990 WHERE id = ?`, A.ID)
	var preset struct {
		Type typeJSON `json:"contribution_type"`
	}
	api.Do(A, http.MethodPost, "/money/contribution-types/presets", map[string]any{"key": "tfsa", "opening_room_year": year, "opening_room": 20000}).
		Status(t, http.StatusCreated).JSON(t, &preset)
	tfsa := preset.Type.ID
	acct, _, _ := alicesAccount(t, h, api)

	refused(api.DoFor(B, A, http.MethodGet, "/money/accounts", nil), "finances:read")

	// Read: Bob sees Alice's accounts, history and room figures, but changes nothing.
	grant(sharing.Read)
	if got := accountsOf(B, A); len(got) != 1 || got[0].Name != "Alice TFSA" || got[0].CurrentBalance != 1000 {
		t.Fatalf("bob's view of alice's accounts: %+v", got)
	}
	var txs struct{ Transactions []struct{ Amount float64 } }
	api.DoFor(B, A, http.MethodGet, accountPath(acct.ID, "/transactions"), nil).Status(t, http.StatusOK).JSON(t, &txs)
	if len(txs.Transactions) != 1 || txs.Transactions[0].Amount != 250 {
		t.Fatalf("bob's view of alice's transactions: %+v", txs.Transactions)
	}
	var history struct{ Points []netWorthPoint }
	api.DoFor(B, A, http.MethodGet, "/money/net-worth/history", nil).Status(t, http.StatusOK).JSON(t, &history)
	if len(history.Points) == 0 || history.Points[len(history.Points)-1].NetWorth != 1000 {
		t.Fatalf("bob's view of alice's net worth: %+v", history.Points)
	}
	var types struct {
		Types     []typeJSON `json:"contribution_types"`
		BirthYear *int       `json:"birth_year"`
	}
	api.DoFor(B, A, http.MethodGet, "/money/contribution-types", nil).Status(t, http.StatusOK).JSON(t, &types)
	if got := findType(t, types.Types, tfsa); got.OpeningRoom == nil || *got.OpeningRoom != 20000 || types.BirthYear == nil || *types.BirthYear != 1990 {
		t.Fatalf("bob's view of alice's room: %+v (birth year %v)", got, types.BirthYear)
	}
	deposit := map[string]any{"kind": "deposit", "amount": 50, "date": fmt.Sprintf("%d-03-01", year)}
	refused(api.DoFor(B, A, http.MethodPost, accountPath(acct.ID, "/transactions"), deposit), "finances:write")
	refused(api.DoFor(B, A, http.MethodPut, typePath(tfsa, "/room"), map[string]any{"start_year": 2009}), "finances:write")
	refused(api.DoFor(B, A, http.MethodPost, "/money/accounts", map[string]any{"name": "Bob's idea", "kind": "cash"}), "finances:write")

	// Row-level security holds on its own: with the app's checks skipped, a read grant still can't
	// write Alice's balances.
	ctx, end := h.Ctx(B)
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	if err := database.From(ctx).Create(&AccountBalance{AccountID: acct.ID, Date: time.Now(), Balance: 1}).Error; err == nil {
		t.Fatal("bob wrote alice's balance with a read grant")
	}
	_ = end(false)

	// Write: Bob's entries land in Alice's finances, marked as his.
	grant(sharing.Write)
	api.DoFor(B, A, http.MethodPost, accountPath(acct.ID, "/transactions"), deposit).Status(t, http.StatusCreated)
	balance := map[string]any{"date": fmt.Sprintf("%d-03-02", year), "balance": 1300}
	api.DoFor(B, A, http.MethodPut, accountPath(acct.ID, "/balances"), balance).Status(t, http.StatusOK)
	api.DoFor(B, A, http.MethodPut, typePath(tfsa, "/room"), map[string]any{"start_year": 2009}).Status(t, http.StatusOK)
	if n := count(`SELECT count(*) FROM investment_deposits WHERE user_id = ? AND logged_by = ?`, A.ID, B.ID); n != 1 {
		t.Fatalf("%d of alice's deposits logged by bob, want 1", n)
	}
	if n := count(`SELECT count(*) FROM account_balances WHERE user_id = ? AND logged_by = ?`, A.ID, B.ID); n != 1 {
		t.Fatalf("%d of alice's balances set by bob, want 1", n)
	}
	if n := count(`SELECT count(*) FROM investment_contribution_room WHERE user_id = ? AND contribution_start_year = 2009`, A.ID); n != 1 {
		t.Fatal("bob's room change didn't reach alice's room row")
	}
	if n := count(`SELECT count(*) FROM investment_contribution_room WHERE user_id = ?`, B.ID); n != 0 {
		t.Fatalf("bob's change on alice's behalf made %d room rows of his own", n)
	}
	if got := getAccounts(t, api, A); got[0].CurrentBalance != 1300 {
		t.Fatalf("alice's balance %v, want the 1300 bob set", got[0].CurrentBalance)
	}
	// Alice setting that day's balance again makes it hers.
	api.Do(A, http.MethodPut, accountPath(acct.ID, "/balances"), balance).Status(t, http.StatusOK)
	if n := count(`SELECT count(*) FROM account_balances WHERE user_id = ? AND logged_by IS NOT NULL`, A.ID); n != 0 {
		t.Fatalf("%d of alice's balances still marked as bob's after she set them", n)
	}

	// Finances is off by default. With it off for either of them the grant is dormant, not gone.
	features(A, `{}`)
	refused(api.DoFor(B, A, http.MethodGet, "/money/accounts", nil), "finances:read")
	features(A, `{"finances": true}`)
	features(B, `{}`)
	refused(api.DoFor(B, A, http.MethodGet, "/money/accounts", nil), "finances:read")
	features(B, `{"finances": true}`)
	if got := accountsOf(B, A); len(got) != 1 {
		t.Fatalf("bob's view once both have finances on again: %+v", got)
	}

	// Someone Alice shared nothing with gets nothing.
	carol := h.NewUser("carol", false)
	refused(api.DoFor(carol, A, http.MethodGet, "/money/accounts", nil), "finances:read")
	if n := visibleTo(carol); n != 0 {
		t.Fatalf("carol sees %d of alice's finance rows", n)
	}

	// Revoked: refused, and row-level security shows Bob nothing of Alice's.
	h.Share(A, B, sharing.Finances, nil)
	refused(api.DoFor(B, A, http.MethodGet, "/money/accounts", nil), "finances:read")
	if n := visibleTo(B); n != 0 {
		t.Fatalf("bob still sees %d of alice's finance rows after the revoke", n)
	}
}
