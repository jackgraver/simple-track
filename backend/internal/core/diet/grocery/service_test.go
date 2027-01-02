package grocery

import (
	"context"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"

	"gorm.io/gorm"
)

// asUser is a context for module tests: the DB plus a signed-in user.
func asUser(db *gorm.DB, id uint) context.Context {
	return database.WithIdentity(database.WithDB(context.Background(), db), database.Identity{UserID: id})
}

func groceryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return pgtest.UserDB(t, false)
}

func TestCreateItemIdempotentByClientID(t *testing.T) {
	db := groceryTestDB(t)
	id := "11111111-1111-4111-8111-111111111111"
	a, err := CreateItem(asUser(db, 1), "milk", id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CreateItem(asUser(db, 1), "milk", id)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("replay created a second row: %d vs %d", a.ID, b.ID)
	}
	var n int64
	db.Model(&GroceryItem{}).Count(&n)
	if n != 1 {
		t.Fatalf("want 1 row, got %d", n)
	}
	// Still returned after being completed.
	if _, err := CompleteItem(asUser(db, 1), itemRef{id: a.ID}); err != nil {
		t.Fatal(err)
	}
	c, err := CreateItem(asUser(db, 1), "milk", id)
	if err != nil || c.ID != a.ID {
		t.Fatalf("replay after complete: %v %v", c, err)
	}
}

func TestCreateItemWithoutClientIDAlwaysCreates(t *testing.T) {
	db := groceryTestDB(t)
	a, _ := CreateItem(asUser(db, 1), "eggs", "")
	b, _ := CreateItem(asUser(db, 1), "eggs", "")
	if a.ID == b.ID {
		t.Fatal("expected two rows")
	}
}
