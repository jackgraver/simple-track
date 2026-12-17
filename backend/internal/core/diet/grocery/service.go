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

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// Every query below is the current user's (database.Owned), and creates are stamped with them.

func ListActiveItems(ctx context.Context) ([]GroceryItem, error) {
	return listActiveItems(ctx, database.From(ctx))
}

func listActiveItems(ctx context.Context, db *gorm.DB) ([]GroceryItem, error) {
	var rows []GroceryItem
	err := db.Scopes(database.Owned(ctx)).Where("completed_at IS NULL").Order("listed_at ASC, id ASC").Find(&rows).Error
	return rows, err
}

// CreateItem adds an item. A non-empty clientID makes the call idempotent: if the user already has
// an item with that id (even completed or deleted since), it is returned and nothing is created.
// Another user's item with the same client_id is not a match.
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

// ParseTextList parses pasted free text into lines matched against item history.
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
	if err := db.Model(&GroceryItem{}).Scopes(database.Owned(ctx)).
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

// CreateItems adds each name to the active list, skipping blanks and names
// already on the list (or repeated within the request). Returns created rows
// and the names that were skipped.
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

// findItem loads the current user's item by id or client_id (ErrNotFound for a missing item or
// someone else's).
func findItem(ctx context.Context, db *gorm.DB, ref itemRef) (GroceryItem, error) {
	var row GroceryItem
	db = db.Scopes(database.Owned(ctx))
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
	return db.Scopes(database.Owned(ctx)).Delete(&row).Error
}

// suggestionSpec ranks the caller's distinct completed item names. Browse (empty query) is most
// recently completed first; a text match gets a small boost for names bought often.
var suggestionSpec = search.Spec{
	ID:            "MIN(grocery_items.id)",
	Name:          "grocery_items.name",
	Fields:        []search.Field{{Column: "grocery_items.name"}},
	Boost:         "LEAST(0.3, 0.08 * ln(COUNT(*)))",
	Browse:        "MAX(grocery_items.completed_at) DESC, grocery_items.name ASC",
	ExcludeColumn: "grocery_items.id",
}

// ListSuggestions returns names from the caller's completed items: ranked matches for q.Text, or
// the most recently completed ones when it is empty (suggestionLimit unless q.Limit says otherwise).
func ListSuggestions(ctx context.Context, q search.Query) ([]string, error) {
	if !q.HasText() && q.Limit <= 0 {
		q.Limit = suggestionLimit
	}
	base := database.From(ctx).Model(&GroceryItem{}).Scopes(database.Owned(ctx)).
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
