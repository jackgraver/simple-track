package grocery

import (
	"encoding/json"
	"time"

	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// GroceryItem is owned by whoever added it (migration 0013). Members of a shared list see each
// other's items (migration 0049).
type GroceryItem struct {
	gorm.Model
	database.Owner
	Name        string     `json:"name" gorm:"not null;index"`
	CompletedAt *time.Time `json:"completed_at"`
	// ClientID is a client-generated uuid that makes creates idempotent (unique per user when set).
	ClientID *string `json:"client_id,omitempty" gorm:"type:uuid"`
	// ListedAt sets the list order (oldest first). It starts at creation and is moved forward by
	// MoveItemToBottom, so a repeated item goes to the end. Not sent to clients.
	ListedAt time.Time `json:"-" gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (GroceryItem) TableName() string { return "grocery_items" }

// MarshalJSON adds added_by, the adder's user id: on a shared list the items aren't all the caller's.
func (i GroceryItem) MarshalJSON() ([]byte, error) {
	type plain GroceryItem
	return json.Marshal(struct {
		plain
		AddedBy uint `json:"added_by"`
	}{plain(i), i.UserID})
}
