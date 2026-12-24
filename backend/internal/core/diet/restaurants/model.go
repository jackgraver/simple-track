package restaurants

import (
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

type Status string

const (
	StatusWantToTry Status = "want_to_try"
	StatusTried     Status = "tried"
)

var Statuses = []Status{StatusWantToTry, StatusTried}

// Restaurant is owned (migration 0051): each user keeps their own list.
type Restaurant struct {
	gorm.Model
	database.Owner
	Name     string `json:"name" gorm:"not null"`
	Cuisine  string `json:"cuisine" gorm:"not null;default:''"`
	Location string `json:"location" gorm:"not null;default:''"`
	Website  string `json:"website" gorm:"not null;default:''"`
	Notes    string `json:"notes" gorm:"not null;default:''"`
	Status   Status `json:"status" gorm:"type:varchar(16);not null"`
	// Priority ranks the want-to-try list, 1 = next; nil unless want_to_try. Gaps are fine.
	Priority *int `json:"priority"`
	// RatingOverride replaces the rating derived from the dishes; nil means use the derived one.
	RatingOverride *float64 `json:"rating_override" gorm:"type:numeric(2,1)"`
}

func (Restaurant) TableName() string { return "restaurants" }

// Dish is one thing the user had at a restaurant. Owned like its restaurant; the composite FK
// keeps it on a restaurant of the same user.
type Dish struct {
	gorm.Model
	database.Owner
	RestaurantID uint     `json:"restaurant_id" gorm:"not null;index"`
	Name         string   `json:"name" gorm:"not null"`
	Rating       *float64 `json:"rating" gorm:"type:numeric(2,1)"`
	Price        *float64 `json:"price" gorm:"type:numeric(8,2)"`
	Notes        string   `json:"notes" gorm:"not null;default:''"`
}

func (Dish) TableName() string { return "restaurant_dishes" }
