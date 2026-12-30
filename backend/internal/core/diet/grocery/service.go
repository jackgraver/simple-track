package grocery

import (
	"context"
	"errors"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/search"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const suggestionLimit = 20

// ErrNameRequired is returned when an item name is empty after trimming.
var ErrNameRequired = apierr.Invalid("name is required")

// errNotOwnList: the list is always the signed-in user's, so the routes take no X-Owner.
var errNotOwnList = errors.New("grocery: the list is the signed-in user's own, not another owner's")

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// onList scopes grocery_items to the caller's shared list: every accepted member's items, or just
// the caller's when they aren't in one (app_grocery_members, migration 0042). Creates are stamped
// with the caller. SQLite (module tests) has no lists, so there it is the caller's own.
func onList(ctx context.Context) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		id, ok := database.CurrentIdentity(ctx)
		if !ok || db.Dialector.Name() != "postgres" {
			return database.Owned(ctx)(db)
		}
		if id.Owner() != id.UserID {
			_ = db.AddError(errNotOwnList)
			return db
		}
		return db.Where("grocery_items.user_id = ANY ((SELECT app_grocery_members())::bigint[])")
	}
}

func ListActiveItems(ctx context.Context) ([]GroceryItem, error) {
	return listActiveItems(ctx, database.From(ctx))
}

func listActiveItems(ctx context.Context, db *gorm.DB) ([]GroceryItem, error) {
	var rows []GroceryItem
	err := db.Scopes(onList(ctx)).Where("completed_at IS NULL").Order("listed_at ASC, id ASC").Find(&rows).Error
	return rows, err
}

// CreateItem adds an item. A non-empty clientID makes the call idempotent: if the caller already
// added an item with that id (even completed or deleted since), it is returned and nothing is
// created. Another user's item with the same client_id is not a match, even on a shared list.
func CreateItem(ctx context.Context, name, clientID string) (*GroceryItem, error) {
	db := database.From(ctx)
	name = normalizeName(name)
	if name == "" {
		return nil, ErrNameRequired
	}
	row := GroceryItem{Name: name, ListedAt: clock.Now()}
	if clientID == "" {
		if err := db.Omit(clause.Associations).Create(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	find := func() (*GroceryItem, error) {
		var existing GroceryItem
		err := db.Unscoped().Scopes(database.Owned(ctx)).Where("client_id = ?", clientID).First(&existing).Error
		if err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if existing, err := find(); err == nil {
		return existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	row.ClientID = &clientID
	if err := database.CreateInSavepoint(db, &row); err != nil {
		// Lost a race with a concurrent retry of the same request.
		if existing, ferr := find(); ferr == nil {
			return existing, nil
		}
		return nil, err
	}
	return &row, nil
}

// ParseTextList parses pasted free text into lines matched against the list's item history.
func ParseTextList(ctx context.Context, text string) ([]ParsedLine, error) {
	db := database.From(ctx)
	lines := ParseList(text)
	if len(lines) == 0 {
		return []ParsedLine{}, nil
	}
	var known []struct {
		Name string
		Uses int
	}
	if err := db.Model(&GroceryItem{}).Scopes(onList(ctx)).
		Select("name, COUNT(*) AS uses, MAX(created_at) AS last_used").
		Group("name").
		Order("uses DESC, last_used DESC").
		Scan(&known).Error; err != nil {
		return nil, err
	}
	knownItems := make([]KnownItem, 0, len(known))
	for _, k := range known {
		knownItems = append(knownItems, KnownItem{Name: k.Name, Count: k.Uses})
	}
	active, err := ListActiveItems(ctx)
	if err != nil {
		return nil, err
	}
	activeNames := make([]string, 0, len(active))
	for _, a := range active {
		activeNames = append(activeNames, a.Name)
	}
	return MatchLines(lines, knownItems, activeNames), nil
}

// CreateItems adds each name to the active list, skipping blanks and names already on it (whoever
// added them) or repeated within the request. Returns created rows and the names that were skipped.
func CreateItems(ctx context.Context, names []string) ([]GroceryItem, []string, error) {
	db := database.From(ctx)
	created := make([]GroceryItem, 0, len(names))
	skipped := make([]string, 0)
	err := db.Transaction(func(tx *gorm.DB) error {
		active, err := listActiveItems(ctx, tx)
		if err != nil {
			return err
		}
		seen := make(map[string]struct{}, len(active)+len(names))
		for _, a := range active {
			seen[strings.ToLower(a.Name)] = struct{}{}
		}
		for _, raw := range names {
			name := normalizeName(raw)
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			if _, exists := seen[key]; exists {
				skipped = append(skipped, name)
				continue
			}
			seen[key] = struct{}{}
			row := GroceryItem{Name: name, ListedAt: clock.Now()}
			if err := tx.Omit(clause.Associations).Create(&row).Error; err != nil {
				return err
			}
			created = append(created, row)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return created, skipped, nil
}

// findItem loads an item on the caller's list by id or client_id (ErrNotFound for a missing item
// or one off the list).
func findItem(ctx context.Context, db *gorm.DB, ref itemRef) (GroceryItem, error) {
	var row GroceryItem
	db = db.Scopes(onList(ctx))
	if ref.clientID != "" {
		return row, db.Where("client_id = ?", ref.clientID).First(&row).Error
	}
	return row, db.First(&row, ref.id).Error
}

// CompleteItem marks the item done. Idempotent: completing a completed item returns it unchanged.
func CompleteItem(ctx context.Context, ref itemRef) (*GroceryItem, error) {
	db := database.From(ctx)
	row, err := findItem(ctx, db, ref)
	if err != nil {
		return nil, err
	}
	if row.CompletedAt == nil {
		now := clock.Now()
		row.CompletedAt = &now
		if err := db.Omit(clause.Associations).Save(&row).Error; err != nil {
			return nil, err
		}
	}
	return &row, nil
}

// MoveItemToBottom puts an active item at the end of the list. Used when the same item is added
// again, so the newest entry is the one that was asked for last.
func MoveItemToBottom(ctx context.Context, ref itemRef) (*GroceryItem, error) {
	db := database.From(ctx)
	row, err := findItem(ctx, db, ref)
	if err != nil {
		return nil, err
	}
	row.ListedAt = clock.Now()
	if err := db.Omit(clause.Associations).Save(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func DeleteItem(ctx context.Context, ref itemRef) error {
	db := database.From(ctx)
	row, err := findItem(ctx, db, ref)
	if err != nil {
		return err
	}
	return db.Scopes(onList(ctx)).Delete(&row).Error
}

// suggestionSpec ranks the list's distinct completed item names. Browse (empty query) is most
// recently completed first; a text match gets a small boost for names bought often.
var suggestionSpec = search.Spec{
	ID:            "MIN(grocery_items.id)",
	Name:          "grocery_items.name",
	Fields:        []search.Field{{Column: "grocery_items.name"}},
	Boost:         "LEAST(0.3, 0.08 * ln(COUNT(*)))",
	Browse:        "MAX(grocery_items.completed_at) DESC, grocery_items.name ASC",
	ExcludeColumn: "grocery_items.id",
}

// ListSuggestions returns names from the list's completed items: ranked matches for q.Text, or
// the most recently completed ones when it is empty (suggestionLimit unless q.Limit says otherwise).
func ListSuggestions(ctx context.Context, q search.Query) ([]string, error) {
	if !q.HasText() && q.Limit <= 0 {
		q.Limit = suggestionLimit
	}
	base := database.From(ctx).Model(&GroceryItem{}).Scopes(onList(ctx)).
		Where("grocery_items.completed_at IS NOT NULL").
		Group("grocery_items.name")
	res, err := search.Run(ctx, base, suggestionSpec, q)
	if err != nil {
		return nil, err
	}
	suggestions := make([]string, 0, len(res.Hits))
	for _, h := range res.Hits {
		suggestions = append(suggestions, h.Name)
	}
	return suggestions, nil
}
