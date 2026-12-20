// Package share is the API for managing sharing (docs/ARCHITECTURE.md "Sharing"): the grants a
// user gives on their own data, the ones they were given, and their shared grocery list. The
// registry of modules and levels is internal/sharing; using a grant is auth.Need.
package share

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	authm "be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/sharing"

	"gorm.io/gorm"
)

var (
	errSelf         = apierr.Invalid("You can't share with yourself")
	errUnknownUser  = apierr.New(http.StatusNotFound, "No such user")
	errNoGroceries  = apierr.New(http.StatusForbidden, "Grocery lists need Diet, which is off for your account")
	errTheyNoDiet   = apierr.New(http.StatusConflict, "Diet is off for them, so they can't have a grocery list")
	errAlreadyIn    = apierr.New(http.StatusConflict, "They're already in your grocery list or invited to it")
	errNotInvited   = apierr.New(http.StatusNotFound, "No such invite")
	errNotInList    = apierr.New(http.StatusNotFound, "You aren't in a grocery list")
	errNotYourGuest = apierr.New(http.StatusNotFound, "No pending invite to your list for them")
)

// Person is another account, as the sharing settings list them.
type Person struct {
	ID           uint           `json:"id"`
	Username     string         `json:"username"`
	ProfileColor string         `json:"profile_color"`
	Features     []features.Key `json:"features"`
}

func person(u authm.User) Person {
	return Person{ID: u.ID, Username: u.Username, ProfileColor: u.ProfileColor, Features: u.Features().List()}
}

// People lists every other live account: anyone on the instance can be shared with.
func People(ctx context.Context) ([]Person, error) {
	me := auth.MustUser(ctx)
	var users []authm.User
	if err := database.From(ctx).Where("id <> ? AND disabled_at IS NULL", me.ID).Order("username").Find(&users).Error; err != nil {
		return nil, err
	}
	out := make([]Person, len(users))
	for i, u := range users {
		out[i] = person(u)
	}
	return out, nil
}

func liveUser(ctx context.Context, id uint) (authm.User, error) {
	var u authm.User
	err := database.From(ctx).Where("disabled_at IS NULL").First(&u, id).Error
	if database.IsNotFound(err) {
		return u, errUnknownUser
	}
	return u, err
}

// OutgoingGrant is a grant the caller gave.
type OutgoingGrant struct {
	GranteeID uint              `json:"grantee_id"`
	Module    sharing.ModuleKey `json:"module"`
	Level     string            `json:"level"`
}

// IncomingGrant is a grant the caller was given. Active is false while either of them has the
// module's feature off (the grant is kept but does nothing).
type IncomingGrant struct {
	OwnerID uint              `json:"owner_id"`
	Module  sharing.ModuleKey `json:"module"`
	Level   string            `json:"level"`
	Active  bool              `json:"active"`
}

type Grants struct {
	Outgoing []OutgoingGrant `json:"outgoing"`
	Incoming []IncomingGrant `json:"incoming"`
}

// ListGrants returns the caller's grants both ways. Rows for modules the registry no longer has
// are left out.
func ListGrants(ctx context.Context) (Grants, error) {
	me := auth.MustUser(ctx)
	var rows []sharing.Grant
	if err := database.From(ctx).Where("owner_id = ? OR grantee_id = ?", me.ID, me.ID).
		Order("module, owner_id, grantee_id").Find(&rows).Error; err != nil {
		return Grants{}, err
	}
	owners := map[uint]features.Set{}
	for _, g := range rows {
		if g.GranteeID == me.ID {
			owners[g.OwnerID] = nil
		}
	}
	if len(owners) > 0 {
		ids := make([]uint, 0, len(owners))
		for id := range owners {
			ids = append(ids, id)
		}
		var users []authm.User
		if err := database.From(ctx).Where("id IN ? AND disabled_at IS NULL", ids).Find(&users).Error; err != nil {
			return Grants{}, err
		}
		for _, u := range users {
			owners[u.ID] = u.Features()
		}
	}
	out := Grants{Outgoing: []OutgoingGrant{}, Incoming: []IncomingGrant{}}
	for _, g := range rows {
		m, ok := sharing.Lookup(g.Module)
		if !ok || int(g.Level) > len(m.Levels) {
			continue
		}
		level := m.Levels[g.Level-1]
		if g.OwnerID == me.ID {
			out.Outgoing = append(out.Outgoing, OutgoingGrant{GranteeID: g.GranteeID, Module: g.Module, Level: level})
			continue
		}
		ownerFeatures := owners[g.OwnerID]
		out.Incoming = append(out.Incoming, IncomingGrant{
			OwnerID: g.OwnerID, Module: g.Module, Level: level,
			Active: ownerFeatures != nil && ownerFeatures.Has(m.Feature) && me.Features.Has(m.Feature),
		})
	}
	return out, nil
}

// SetGrant gives grantee level in module of the caller's data, or takes it away when level is
// "" or "none". Granting to someone with the module's feature off is allowed: it takes effect
// once it's on for both.
func SetGrant(ctx context.Context, granteeID uint, module sharing.ModuleKey, level string) error {
	me := auth.MustUser(ctx)
	if granteeID == me.ID {
		return errSelf
	}
	m, ok := sharing.Lookup(module)
	if !ok {
		return apierr.Invalidf("Unknown module %q", module)
	}
	rank := sharing.None
	if level != "" && level != "none" {
		if rank, ok = m.Level(level); !ok {
			return apierr.Invalidf("%s has no level %q", m.Label, level)
		}
	}
	if _, err := liveUser(ctx, granteeID); err != nil {
		return err
	}
	db := database.From(ctx)
	if rank == sharing.None {
		res := db.Where("owner_id = ? AND grantee_id = ? AND module = ?", me.ID, granteeID, module).Delete(&sharing.Grant{})
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		level = "none"
	} else {
		now := clock.Now()
		err := db.Exec(`INSERT INTO access_grants (owner_id, grantee_id, module, level, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (owner_id, grantee_id, module) DO UPDATE SET level = EXCLUDED.level, updated_at = EXCLUDED.updated_at`,
			me.ID, granteeID, module, rank, now, now).Error
		if err != nil {
			return err
		}
	}
	return audit(ctx, authm.EventGrantChanged, granteeID, string(module)+":"+level)
}

func audit(ctx context.Context, event string, other uint, detail string) error {
	me := auth.MustUser(ctx)
	return auth.RecordEvent(ctx, authm.AuthEvent{Event: event, UserID: &other, ActorID: &me.ID, Detail: detail})
}

func listDetail(id uint) string { return fmt.Sprintf("list:%d", id) }

// Member is someone in a grocery list, accepted or invited.
type Member struct {
	ID           uint   `json:"user_id"`
	Username     string `json:"username"`
	ProfileColor string `json:"profile_color"`
	Status       string `json:"status"`
	InvitedBy    *uint  `json:"invited_by"`
}

type GroceryList struct {
	ID      uint     `json:"id"`
	Members []Member `json:"members"`
}

// Grocery is the caller's shared list (nil when they have none) and the invites waiting for them.
type Grocery struct {
	List    *GroceryList  `json:"list"`
	Invites []GroceryList `json:"invites"`
}

type memberRow struct {
	ListID       uint
	UserID       uint
	Username     string
	ProfileColor string
	Status       string
	InvitedBy    *uint
	CreatedAt    time.Time
}

const (
	statusPending  = "pending"
	statusAccepted = "accepted"
)

// GetGrocery returns the caller's list and invites. Row-level security already limits the rows
// to lists the caller is in or invited to.
func GetGrocery(ctx context.Context) (Grocery, error) {
	me := auth.MustUser(ctx)
	var rows []memberRow
	err := database.From(ctx).Raw(`SELECT m.list_id, m.user_id, u.username, u.profile_color, m.status, m.invited_by, m.created_at
		FROM grocery_list_members m JOIN users u ON u.id = m.user_id
		ORDER BY m.list_id, m.status, m.created_at, u.username`).Scan(&rows).Error
	if err != nil {
		return Grocery{}, err
	}
	lists := map[uint]*GroceryList{}
	var order []uint
	mine := map[uint]string{}
	for _, r := range rows {
		l, ok := lists[r.ListID]
		if !ok {
			l = &GroceryList{ID: r.ListID, Members: []Member{}}
			lists[r.ListID] = l
			order = append(order, r.ListID)
		}
		l.Members = append(l.Members, Member{ID: r.UserID, Username: r.Username, ProfileColor: r.ProfileColor, Status: r.Status, InvitedBy: r.InvitedBy})
		if r.UserID == me.ID {
			mine[r.ListID] = r.Status
		}
	}
	out := Grocery{Invites: []GroceryList{}}
	for _, id := range order {
		switch mine[id] {
		case statusAccepted:
			out.List = lists[id]
		case statusPending:
			out.Invites = append(out.Invites, *lists[id])
		}
	}
	return out, nil
}

func requireDiet(ctx context.Context) error {
	if !auth.HasFeature(ctx, features.Diet) {
		return errNoGroceries
	}
	return nil
}

func myListID(ctx context.Context) (uint, error) {
	var id *uint
	if err := database.From(ctx).Raw(`SELECT app_grocery_list_id()`).Scan(&id).Error; err != nil {
		return 0, err
	}
	if id == nil {
		return 0, nil
	}
	return *id, nil
}

// Invite asks userID to join the caller's grocery list, starting one if the caller has none.
func Invite(ctx context.Context, userID uint) error {
	me := auth.MustUser(ctx)
	if err := requireDiet(ctx); err != nil {
		return err
	}
	if userID == me.ID {
		return errSelf
	}
	them, err := liveUser(ctx, userID)
	if err != nil {
		return err
	}
	if !them.Features().Has(features.Diet) {
		return errTheyNoDiet
	}
	db := database.From(ctx)
	listID, err := myListID(ctx)
	if err != nil {
		return err
	}
	if listID == 0 {
		var created struct{ ID uint }
		if err := db.Raw(`INSERT INTO grocery_lists (created_by, created_at) VALUES (?, ?) RETURNING id`, me.ID, clock.Now()).Scan(&created).Error; err != nil {
			return err
		}
		listID = created.ID
		if err := db.Exec(`INSERT INTO grocery_list_members (list_id, user_id, status, created_at, accepted_at) VALUES (?, ?, 'accepted', ?, ?)`,
			listID, me.ID, clock.Now(), clock.Now()).Error; err != nil {
			return err
		}
	}
	err = db.Transaction(func(sp *gorm.DB) error {
		return sp.Exec(`INSERT INTO grocery_list_members (list_id, user_id, status, invited_by, created_at) VALUES (?, ?, 'pending', ?, ?)`,
			listID, userID, me.ID, clock.Now()).Error
	})
	if database.IsUniqueViolation(err) {
		return errAlreadyIn
	}
	if err != nil {
		return err
	}
	return audit(ctx, authm.EventGroceryInvited, userID, listDetail(listID))
}

// Accept joins the list behind an invite. Being in another list means leaving it first; the
// caller's items come along, since a list shows its members' items.
func Accept(ctx context.Context, listID uint) error {
	me := auth.MustUser(ctx)
	if err := requireDiet(ctx); err != nil {
		return err
	}
	db := database.From(ctx)
	current, err := myListID(ctx)
	if err != nil {
		return err
	}
	if current == listID {
		return errNotInvited
	}
	if current != 0 {
		if err := db.Exec(`DELETE FROM grocery_list_members WHERE list_id = ? AND user_id = ?`, current, me.ID).Error; err != nil {
			return err
		}
		if err := audit(ctx, authm.EventGroceryLeft, me.ID, listDetail(current)); err != nil {
			return err
		}
	}
	res := db.Exec(`UPDATE grocery_list_members SET status = 'accepted', accepted_at = ? WHERE list_id = ? AND user_id = ? AND status = 'pending'`,
		clock.Now(), listID, me.ID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errNotInvited
	}
	return audit(ctx, authm.EventGroceryJoined, me.ID, listDetail(listID))
}

// Decline turns down an invite.
func Decline(ctx context.Context, listID uint) error {
	me := auth.MustUser(ctx)
	res := database.From(ctx).Exec(`DELETE FROM grocery_list_members WHERE list_id = ? AND user_id = ? AND status = 'pending'`, listID, me.ID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errNotInvited
	}
	return audit(ctx, authm.EventGroceryDeclined, me.ID, listDetail(listID))
}

// CancelInvite withdraws a pending invite to the caller's list (anyone in the list may).
func CancelInvite(ctx context.Context, userID uint) error {
	listID, err := myListID(ctx)
	if err != nil {
		return err
	}
	if listID == 0 {
		return errNotInList
	}
	res := database.From(ctx).Exec(`DELETE FROM grocery_list_members WHERE list_id = ? AND user_id = ? AND status = 'pending'`, listID, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errNotYourGuest
	}
	return audit(ctx, authm.EventGroceryInviteCancelled, userID, listDetail(listID))
}

// Leave takes the caller out of their list, with the items they added.
func Leave(ctx context.Context) error {
	me := auth.MustUser(ctx)
	listID, err := myListID(ctx)
	if err != nil {
		return err
	}
	if listID == 0 {
		return errNotInList
	}
	if err := database.From(ctx).Exec(`DELETE FROM grocery_list_members WHERE list_id = ? AND user_id = ?`, listID, me.ID).Error; err != nil {
		return err
	}
	return audit(ctx, authm.EventGroceryLeft, me.ID, listDetail(listID))
}
