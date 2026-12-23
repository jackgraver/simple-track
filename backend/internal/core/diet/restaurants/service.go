package restaurants

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/optional"
	"be-simpletracker/internal/core/diet/restaurants/site"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxNameLen  = 200
	maxNotesLen = 4000
	maxPrice    = 99_999
)

var ErrDuplicateDish = apierr.New(http.StatusConflict, "that dish is already on this restaurant")

// RestaurantInput is the body of a create or an edit. Omitted fields are left alone on edit; null
// clears rating_override.
type RestaurantInput struct {
	Name           optional.Field[string]  `json:"name"`
	Cuisine        optional.Field[string]  `json:"cuisine"`
	Location       optional.Field[string]  `json:"location"`
	Website        optional.Field[string]  `json:"website"`
	Notes          optional.Field[string]  `json:"notes"`
	Status         optional.Field[Status]  `json:"status"`
	RatingOverride optional.Field[float64] `json:"rating_override"`
}

// DishInput is the body of a dish create or edit; null clears rating or price.
type DishInput struct {
	Name   optional.Field[string]  `json:"name"`
	Rating optional.Field[float64] `json:"rating"`
	Price  optional.Field[float64] `json:"price"`
	Notes  optional.Field[string]  `json:"notes"`
}

// Entry is a restaurant with the ratings worked out from its dishes. Rating is what to show:
// the override when set, else DerivedRating.
type Entry struct {
	Restaurant
	Rating        *float64   `json:"rating"`
	DerivedRating *float64   `json:"derived_rating"`
	DishCount     int        `json:"dish_count"`
	RatedCount    int        `json:"rated_count"`
	Cover         *CoverInfo `json:"cover"`
}

type Detail struct {
	Entry
	Dishes []Dish `json:"dishes"`
}

// Every query below is the current user's (database.Owned), and creates are stamped with them.

// List returns the want-to-try restaurants in priority order, then the tried ones best rated first.
func List(ctx context.Context) ([]Entry, error) {
	db := database.From(ctx)
	var rows []Restaurant
	if err := db.Scopes(database.Owned(ctx)).Find(&rows).Error; err != nil {
		return nil, err
	}
	var dishes []Dish
	if err := db.Scopes(database.Owned(ctx)).Select("restaurant_id", "rating").Find(&dishes).Error; err != nil {
		return nil, err
	}
	byRestaurant := map[uint][]Dish{}
	for _, d := range dishes {
		byRestaurant[d.RestaurantID] = append(byRestaurant[d.RestaurantID], d)
	}
	covers, err := coverInfos(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, entryOf(r, byRestaurant[r.ID], covers[r.ID]))
	}
	slices.SortStableFunc(entries, compareEntries)
	return entries, nil
}

func compareEntries(a, b Entry) int {
	if a.Status != b.Status {
		if a.Status == StatusWantToTry {
			return -1
		}
		return 1
	}
	if a.Status == StatusWantToTry {
		if c := cmp.Compare(priorityKey(a.Priority), priorityKey(b.Priority)); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	}
	if c := cmp.Compare(ratingKey(b.Rating), ratingKey(a.Rating)); c != 0 {
		return c
	}
	return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}

func priorityKey(p *int) int {
	if p == nil {
		return math.MaxInt
	}
	return *p
}

func ratingKey(r *float64) float64 {
	if r == nil {
		return -1
	}
	return *r
}

func entryOf(r Restaurant, dishes []Dish, cover *CoverInfo) Entry {
	var ratings []float64
	for _, d := range dishes {
		if d.Rating != nil {
			ratings = append(ratings, *d.Rating)
		}
	}
	e := Entry{Restaurant: r, DerivedRating: DerivedRating(ratings), DishCount: len(dishes), RatedCount: len(ratings), Cover: cover}
	e.Rating = e.DerivedRating
	if r.RatingOverride != nil {
		e.Rating = r.RatingOverride
	}
	return e
}

func Get(ctx context.Context, id uint) (*Detail, error) {
	r, err := find(ctx, id)
	if err != nil {
		return nil, err
	}
	return detailOf(ctx, r)
}

func detailOf(ctx context.Context, r *Restaurant) (*Detail, error) {
	dishes := []Dish{}
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("restaurant_id = ?", r.ID).
		Order("rating IS NULL, rating DESC, LOWER(name) ASC, id ASC").Find(&dishes).Error; err != nil {
		return nil, err
	}
	covers, err := coverInfos(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	return &Detail{Entry: entryOf(*r, dishes, covers[r.ID]), Dishes: dishes}, nil
}

func find(ctx context.Context, id uint) (*Restaurant, error) {
	var r Restaurant
	if err := database.From(ctx).Scopes(database.Owned(ctx)).First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// Create adds a restaurant, want to try unless the input says tried.
func Create(ctx context.Context, in RestaurantInput) (*Detail, error) {
	r := Restaurant{Status: StatusWantToTry}
	if err := applyRestaurant(&r, in); err != nil {
		return nil, err
	}
	if !in.Name.Set {
		return nil, apierr.Invalid("name is required")
	}
	if err := placeWantToTry(ctx, &r, ""); err != nil {
		return nil, err
	}
	if err := database.From(ctx).Omit(clause.Associations).Create(&r).Error; err != nil {
		return nil, err
	}
	return &Detail{Entry: entryOf(r, nil, nil), Dishes: []Dish{}}, nil
}

func Update(ctx context.Context, id uint, in RestaurantInput) (*Detail, error) {
	r, err := find(ctx, id)
	if err != nil {
		return nil, err
	}
	prev := r.Status
	if err := applyRestaurant(r, in); err != nil {
		return nil, err
	}
	if err := placeWantToTry(ctx, r, prev); err != nil {
		return nil, err
	}
	if err := save(ctx, r); err != nil {
		return nil, err
	}
	return detailOf(ctx, r)
}

func save(ctx context.Context, r *Restaurant) error {
	return database.From(ctx).Scopes(database.Owned(ctx)).Model(r).Omit(clause.Associations).
		Select("Name", "Cuisine", "Location", "Website", "Notes", "Status", "Priority", "RatingOverride").Updates(r).Error
}

// Delete removes the restaurant, its dishes and its cover.
func Delete(ctx context.Context, id uint) error {
	db := database.From(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := database.Affected(tx.Scopes(database.Owned(ctx)).Delete(&Restaurant{}, id)); err != nil {
			return err
		}
		if err := deleteCover(ctx, tx, id); err != nil {
			return err
		}
		return tx.Scopes(database.Owned(ctx)).Where("restaurant_id = ?", id).Delete(&Dish{}).Error
	})
}

func applyRestaurant(r *Restaurant, in RestaurantInput) error {
	if in.Name.Set {
		name := ""
		if in.Name.Value != nil {
			name = normalizeName(*in.Name.Value)
		}
		if name == "" {
			return apierr.Invalid("name is required")
		}
		r.Name = name
	}
	setText(&r.Cuisine, in.Cuisine)
	setText(&r.Location, in.Location)
	setText(&r.Notes, in.Notes)
	setText(&r.Website, in.Website)
	if in.Website.Set && r.Website != "" {
		website, err := site.Normalize(r.Website)
		if err != nil {
			return apierr.Invalid("website must be a web address")
		}
		r.Website = website
	}
	if in.Status.Set {
		if in.Status.Value == nil || !slices.Contains(Statuses, *in.Status.Value) {
			return apierr.Invalid("status must be want_to_try or tried")
		}
		r.Status = *in.Status.Value
	}
	if in.RatingOverride.Set {
		r.RatingOverride = in.RatingOverride.Value
	}
	if utf8.RuneCountInString(r.Name) > maxNameLen || utf8.RuneCountInString(r.Cuisine) > maxNameLen || utf8.RuneCountInString(r.Location) > maxNameLen {
		return apierr.Invalidf("name, cuisine and location are at most %d characters", maxNameLen)
	}
	if utf8.RuneCountInString(r.Notes) > maxNotesLen {
		return apierr.Invalidf("notes are at most %d characters", maxNotesLen)
	}
	return validRating(r.RatingOverride, "rating_override")
}

// placeWantToTry puts a restaurant that just became want_to_try at the bottom of that list, and
// clears the priority of one that left it.
func placeWantToTry(ctx context.Context, r *Restaurant, prev Status) error {
	if r.Status != StatusWantToTry {
		r.Priority = nil
		return nil
	}
	if prev == StatusWantToTry && r.Priority != nil {
		return nil
	}
	var last int
	if err := database.From(ctx).Model(&Restaurant{}).Scopes(database.Owned(ctx)).
		Where("status = ?", StatusWantToTry).Select("COALESCE(MAX(priority), 0)").Scan(&last).Error; err != nil {
		return err
	}
	next := last + 1
	r.Priority = &next
	return nil
}

// ReorderWantToTry puts the given want-to-try restaurants in the given order, first = top. ids may
// be a subset (a filtered view): they swap among the places they already hold and every other
// restaurant keeps its place.
func ReorderWantToTry(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return apierr.Invalid("ids is required")
	}
	db := database.From(ctx)
	var all []Restaurant
	if err := db.Scopes(database.Owned(ctx)).Where("status = ?", StatusWantToTry).
		Order("priority IS NULL, priority ASC, id ASC").Select("id", "priority").Find(&all).Error; err != nil {
		return err
	}
	moving := make(map[uint]bool, len(ids))
	for _, id := range ids {
		if moving[id] {
			return apierr.Invalidf("duplicate id %d", id)
		}
		moving[id] = true
	}
	found := 0
	for _, r := range all {
		if moving[r.ID] {
			found++
		}
	}
	if found != len(ids) {
		return apierr.Invalid("ids must all be your want-to-try restaurants")
	}
	next := 0
	return db.Transaction(func(tx *gorm.DB) error {
		for i, r := range all {
			id := r.ID
			if moving[id] {
				id = ids[next]
				next++
			}
			rank := i + 1
			if id == r.ID && r.Priority != nil && *r.Priority == rank {
				continue
			}
			if err := tx.Model(&Restaurant{}).Scopes(database.Owned(ctx)).Where("id = ?", id).
				UpdateColumn("priority", rank).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// AddDish records a dish at a restaurant. A want-to-try restaurant becomes tried.
func AddDish(ctx context.Context, restaurantID uint, in DishInput) (*Dish, *Detail, error) {
	r, err := find(ctx, restaurantID)
	if err != nil {
		return nil, nil, err
	}
	if !in.Name.Set {
		return nil, nil, apierr.Invalid("name is required")
	}
	d := Dish{RestaurantID: r.ID}
	if err := applyDish(&d, in); err != nil {
		return nil, nil, err
	}
	if err := checkDuplicateDish(ctx, &d); err != nil {
		return nil, nil, err
	}
	db := database.From(ctx)
	if err := db.Omit(clause.Associations).Create(&d).Error; err != nil {
		return nil, nil, err
	}
	if r.Status == StatusWantToTry {
		r.Status = StatusTried
		r.Priority = nil
		if err := save(ctx, r); err != nil {
			return nil, nil, err
		}
	}
	detail, err := detailOf(ctx, r)
	return &d, detail, err
}

func UpdateDish(ctx context.Context, restaurantID, dishID uint, in DishInput) (*Dish, *Detail, error) {
	r, d, err := findDish(ctx, restaurantID, dishID)
	if err != nil {
		return nil, nil, err
	}
	if err := applyDish(d, in); err != nil {
		return nil, nil, err
	}
	if in.Name.Set {
		if err := checkDuplicateDish(ctx, d); err != nil {
			return nil, nil, err
		}
	}
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Model(d).Omit(clause.Associations).
		Select("Name", "Rating", "Price", "Notes").Updates(d).Error; err != nil {
		return nil, nil, err
	}
	detail, err := detailOf(ctx, r)
	return d, detail, err
}

func DeleteDish(ctx context.Context, restaurantID, dishID uint) (*Detail, error) {
	r, d, err := findDish(ctx, restaurantID, dishID)
	if err != nil {
		return nil, err
	}
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Delete(d).Error; err != nil {
		return nil, err
	}
	return detailOf(ctx, r)
}

func findDish(ctx context.Context, restaurantID, dishID uint) (*Restaurant, *Dish, error) {
	r, err := find(ctx, restaurantID)
	if err != nil {
		return nil, nil, err
	}
	var d Dish
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("restaurant_id = ?", r.ID).
		First(&d, dishID).Error; err != nil {
		return nil, nil, err
	}
	return r, &d, nil
}

func checkDuplicateDish(ctx context.Context, d *Dish) error {
	var n int64
	q := database.From(ctx).Model(&Dish{}).Scopes(database.Owned(ctx)).
		Where("restaurant_id = ? AND LOWER(name) = LOWER(?)", d.RestaurantID, d.Name)
	if d.ID != 0 {
		q = q.Where("id <> ?", d.ID)
	}
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrDuplicateDish
	}
	return nil
}

func applyDish(d *Dish, in DishInput) error {
	if in.Name.Set {
		name := ""
		if in.Name.Value != nil {
			name = normalizeName(*in.Name.Value)
		}
		if name == "" {
			return apierr.Invalid("name is required")
		}
		d.Name = name
	}
	setText(&d.Notes, in.Notes)
	if in.Rating.Set {
		d.Rating = in.Rating.Value
	}
	if in.Price.Set {
		d.Price = in.Price.Value
	}
	if d.Price != nil {
		if *d.Price < 0 || *d.Price > maxPrice {
			return apierr.Invalidf("price must be between 0 and %d", maxPrice)
		}
		cents := math.Round(*d.Price*100) / 100
		d.Price = &cents
	}
	if utf8.RuneCountInString(d.Name) > maxNameLen {
		return apierr.Invalidf("name is at most %d characters", maxNameLen)
	}
	if utf8.RuneCountInString(d.Notes) > maxNotesLen {
		return apierr.Invalidf("notes are at most %d characters", maxNotesLen)
	}
	return validRating(d.Rating, "rating")
}

func validRating(r *float64, field string) error {
	if r != nil && (*r < 0.5 || *r > 5 || math.Mod(*r*2, 1) != 0) {
		return apierr.Invalidf("%s must be between 0.5 and 5 in steps of 0.5", field)
	}
	return nil
}

func normalizeName(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func setText(dst *string, o optional.Field[string]) {
	if !o.Set {
		return
	}
	*dst = ""
	if o.Value != nil {
		*dst = strings.TrimSpace(*o.Value)
	}
}
