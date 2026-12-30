package diet

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/search"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A food ID the caller can't use, a catalog change only the creator or an admin may make, and
// bad input (with a detail via Withf).
var (
	ErrUnknownFood    = apierr.New(http.StatusBadRequest, "unknown food or recipe in the request")
	ErrForbidden      = apierr.New(http.StatusForbidden, "only the person who added this, or an admin, can do that")
	ErrInvalidRequest = apierr.New(http.StatusBadRequest, "invalid request")
)

// owned is the caller's own rows of whatever table the query ends up on.
func owned(ctx context.Context) *gorm.DB {
	return database.From(ctx).Scopes(database.Owned(ctx))
}

func ownedTx(ctx context.Context, tx *gorm.DB) *gorm.DB {
	return tx.Scopes(database.Owned(ctx))
}

// unscopedFoods keeps a meal's history readable after the admin deletes a food from the catalog.
func unscopedFoods(db *gorm.DB) *gorm.DB { return db.Unscoped() }

// preloadMeal loads the Meal at path with its items and their foods, every owned level scoped.
func preloadMeal(ctx context.Context, path string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Preload(path, database.Owned(ctx)).
			Preload(path+".Items", database.Owned(ctx)).
			Preload(path+".Items.Food", unscopedFoods)
	}
}

func canEditFood(ctx context.Context, f *Food) bool {
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return false
	}
	if f.IsGlobal {
		return id.IsAdmin
	}
	return f.CreatedBy == id.UserID
}

// pickableFoods is the global catalog plus the private foods of the caller and of whoever's data
// they act on. Row-level security also shows other people's private foods in meals shared with
// the caller, which must not be offered as foods to pick.
func pickableFoods(ctx context.Context) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		id, ok := database.CurrentIdentity(ctx)
		if !ok {
			_ = db.AddError(database.ErrNoIdentity)
			return db
		}
		return db.Where("(foods.is_global OR foods.created_by IN ?)", []uint{id.UserID, id.Owner()})
	}
}

func isAdmin(ctx context.Context) bool {
	id, ok := database.CurrentIdentity(ctx)
	return ok && id.IsAdmin
}

func setCanEdit(ctx context.Context, foods []*Food) {
	for _, f := range foods {
		f.CanEdit = canEditFood(ctx, f)
	}
}

func EnrichFoodVariants(ctx context.Context, f *Food) {
	if f == nil {
		return
	}
	enrichFoodsVariants(ctx, []*Food{f})
}

// enrichFoodsVariants cleans up quick-log names and sets each food's variant siblings, with one
// sibling query for all of them. Best effort: a failed lookup leaves the foods without variants.
func enrichFoodsVariants(ctx context.Context, foods []*Food) {
	setCanEdit(ctx, foods)
	groupSet := map[uint]struct{}{}
	for _, f := range foods {
		NormalizeQuickLogFoodNameForResponse(f)
		if f.VariantGroupID != nil {
			groupSet[*f.VariantGroupID] = struct{}{}
		}
	}
	if len(groupSet) == 0 {
		return
	}
	groups := make([]uint, 0, len(groupSet))
	for g := range groupSet {
		groups = append(groups, g)
	}
	var members []Food
	if err := database.Optional(ctx, func() error {
		return database.From(ctx).Scopes(pickableFoods(ctx)).Where("variant_group_id IN ?", groups).Order("name ASC, id ASC").Find(&members).Error
	}); err != nil {
		return
	}
	byGroup := map[uint][]Food{}
	for _, m := range members {
		NormalizeQuickLogFoodNameForResponse(&m)
		byGroup[*m.VariantGroupID] = append(byGroup[*m.VariantGroupID], m)
	}
	for _, f := range foods {
		if f.VariantGroupID == nil {
			continue
		}
		sibs := []Food{}
		for _, m := range byGroup[*f.VariantGroupID] {
			if m.ID != f.ID {
				sibs = append(sibs, m)
			}
		}
		f.Variants = sibs
	}
}

func mealFoods(m *Meal) []*Food {
	if m == nil || m.ID == 0 {
		return nil
	}
	var foods []*Food
	for i := range m.Items {
		if m.Items[i].Food.ID != 0 {
			foods = append(foods, &m.Items[i].Food)
		}
	}
	return foods
}

func enrichMealFoodVariants(ctx context.Context, m *Meal) {
	enrichFoodsVariants(ctx, mealFoods(m))
}

func enrichSavedMealFoodVariants(ctx context.Context, sm *SavedMeal) {
	if sm == nil {
		return
	}
	var foods []*Food
	for i := range sm.Items {
		if sm.Items[i].Food.ID != 0 {
			foods = append(foods, &sm.Items[i].Food)
		}
	}
	enrichFoodsVariants(ctx, foods)
}

func FoodCreate(ctx context.Context, food *Food) error {
	return database.From(ctx).Omit(clause.Associations).Create(food).Error
}

// FoodFields are the columns a food edit may change (never created_by, the variant group or
// quick_entry). IsGlobal, when set, is an admin-only change.
type FoodFields struct {
	IsGlobal      *bool
	Name          string
	ServingType   string
	ServingAmount float32
	Calories      float32
	Protein       float32
	Fiber         float32
	Carbs         float32
	Fat           float32
	FatBreakdown
}

// FoodUpdate edits a food the caller may edit (ErrForbidden otherwise; ErrNotFound if they can't
// see it). Only the admin flips is_global, and a global food another user has in a meal, saved meal
// or recipe stays global (ErrFoodInUse).
func FoodUpdate(ctx context.Context, id uint, in FoodFields) (*Food, error) {
	var food Food
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&food, id).Error; err != nil {
			return err
		}
		if !canEditFood(ctx, &food) {
			return ErrForbidden
		}
		cols := []any{"serving_type", "serving_amount", "calories", "protein", "fiber", "carbs", "fat",
			"saturated_fat", "trans_fat", "mono_fat", "poly_fat"}
		isGlobal := food.IsGlobal
		if in.IsGlobal != nil && *in.IsGlobal != food.IsGlobal {
			if !isAdmin(ctx) {
				return ErrForbidden
			}
			if food.IsGlobal {
				used, err := foodUsedByOthers(tx, &food)
				if err != nil {
					return err
				}
				if used {
					return ErrFoodInUse
				}
			}
			isGlobal = *in.IsGlobal
			cols = append(cols, "is_global")
		}
		res := tx.Model(&food).Select("name", cols...).
			Updates(Food{Name: in.Name, ServingType: in.ServingType, ServingAmount: in.ServingAmount,
				Calories: in.Calories, Protein: in.Protein, Fiber: in.Fiber, Carbs: in.Carbs, Fat: in.Fat,
				FatBreakdown: in.FatBreakdown, IsGlobal: isGlobal})
		if isUniqueConstraintError(res.Error) {
			return ErrFoodNameTaken
		}
		return database.Affected(res)
	})
	if err != nil {
		return nil, err
	}
	return &food, nil
}

// foodUsedByOthers: another user's meal, saved meal or recipe uses the food. The SQL function
// sees past row-level security; SQLite (module tests) has no other users' rows to hide.
func foodUsedByOthers(tx *gorm.DB, f *Food) (bool, error) {
	if tx.Dialector.Name() != "postgres" {
		return false, nil
	}
	var used bool
	err := tx.Raw("SELECT public.food_used_by_others(?, ?)", f.ID, f.CreatedBy).Scan(&used).Error
	return used, err
}

// FoodDelete soft-deletes a food the caller may edit (ErrForbidden otherwise). Meals that used
// the food keep it: their history still loads it.
func FoodDelete(ctx context.Context, id uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var food Food
		if err := tx.First(&food, id).Error; err != nil {
			return err
		}
		if !canEditFood(ctx, &food) {
			return ErrForbidden
		}
		return database.Affected(tx.Delete(&food))
	})
}

// ErrFoodNameTaken: another live food in the same scope (global, or the caller's private foods)
// has the name.
var ErrFoodNameTaken = apierr.New(http.StatusConflict, "a food with this name already exists")

var ErrFoodInUse = apierr.New(http.StatusConflict, "other people use this food, so it stays global")

// FoodCreateWithOptionalRelated inserts a food and, if set, links it to a related food's variant group.
func FoodCreateWithOptionalRelated(ctx context.Context, food *Food, relatedFoodID *uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		food.ID = 0
		if err := tx.Omit(clause.Associations).Create(food).Error; err != nil {
			if isUniqueConstraintError(err) {
				return ErrFoodNameTaken
			}
			return err
		}
		if relatedFoodID == nil || *relatedFoodID == 0 {
			return nil
		}
		return linkNewFoodToRelatedInTx(ctx, tx, food, *relatedFoodID)
	})
}

// linkNewFoodToRelatedInTx puts a new food in the related food's variant group (a picker shortcut
// between, say, ground beef fat levels). Nothing about existing meals changes. If the related
// food has no group yet it gets one, which edits that row, so only someone who may edit it
// (canEditFood) starts a group; joining an existing group touches only the new food.
func linkNewFoodToRelatedInTx(ctx context.Context, tx *gorm.DB, food *Food, relatedFoodID uint) error {
	if food.ID == 0 {
		return errors.New("food must be persisted before linking")
	}
	if food.ID == relatedFoodID {
		return nil
	}
	var related Food
	if err := tx.First(&related, relatedFoodID).Error; err != nil {
		if database.IsNotFound(err) {
			return ErrUnknownFood
		}
		return err
	}
	var gid uint
	if related.VariantGroupID != nil {
		gid = *related.VariantGroupID
	} else {
		if !canEditFood(ctx, &related) {
			return ErrForbidden
		}
		// Not MAX + 1: the caller can't see the groups of other users' private foods.
		gid = related.ID
		if err := database.Affected(tx.Model(&related).Update("variant_group_id", gid)); err != nil {
			return err
		}
	}
	if err := database.Affected(tx.Model(food).Update("variant_group_id", gid)); err != nil {
		return err
	}
	food.VariantGroupID = &gid
	return nil
}

func foodsByVariantGroup(ctx context.Context) (map[uint][]Food, error) {
	var list []Food
	if err := database.From(ctx).Model(&Food{}).Scopes(pickableFoods(ctx)).Where("variant_group_id IS NOT NULL").Order("name ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	m := make(map[uint][]Food)
	for _, f := range list {
		if f.VariantGroupID == nil {
			continue
		}
		g := *f.VariantGroupID
		m[g] = append(m[g], f)
	}
	return m, nil
}

// mealItemUsage is the caller's meal items per key column (food_id or composite_food_id): when
// each was last added and how often. It is joined as "item_usage" by the picker searches.
func mealItemUsage(ctx context.Context, column string) *gorm.DB {
	return owned(ctx).Model(&MealItem{}).Where(column + " IS NOT NULL").
		Select(column + " AS key_id, MAX(created_at) AS last_used, COUNT(*) AS uses").Group(column)
}

const (
	usageBoost  = "LEAST(0.3, 0.08 * ln(1 + item_usage.uses))"
	usageBrowse = "item_usage.last_used IS NULL, item_usage.last_used DESC, "
)

var foodSpec = search.Spec{
	ID:     "foods.id",
	Name:   "foods.name",
	Fields: []search.Field{{Column: "foods.name"}},
	Boost:  usageBoost,
	Browse: usageBrowse + "foods.name ASC, foods.id ASC",
}

var editableFoodSpec = search.Spec{
	ID:     "foods.id",
	Name:   "foods.name",
	Fields: []search.Field{{Column: "foods.name"}},
}

// FoodsEditable is the "My foods" list: the foods the caller may edit (canEditFood), ranked for q
// or by name, with the caller's tags and the total for paging. Quick entries are left out.
func FoodsEditable(ctx context.Context, q search.Query) ([]FoodWithVariants, int64, error) {
	base := database.From(ctx).Model(&Food{}).Where("COALESCE(foods.quick_entry, false) = false")
	if who, ok := database.CurrentIdentity(ctx); !ok {
		return nil, 0, database.ErrNoIdentity
	} else if who.IsAdmin {
		base = base.Where("foods.is_global OR foods.created_by = ?", who.UserID)
	} else {
		base = base.Where("NOT foods.is_global AND foods.created_by = ?", who.UserID)
	}
	q.WithTotal = true
	res, err := search.Run(ctx, base, editableFoodSpec, q)
	if err != nil {
		return nil, 0, err
	}
	foods := []Food{}
	if ids := res.IDs(); len(ids) > 0 {
		if err := database.From(ctx).Where("id IN ?", ids).Find(&foods).Error; err != nil {
			return nil, 0, err
		}
		foods = search.InOrder(foods, ids, func(f Food) uint { return f.ID })
	}
	tags, err := foodTagsByFood(ctx, res.IDs())
	if err != nil {
		return nil, 0, err
	}
	out := make([]FoodWithVariants, len(foods))
	for i, f := range foods {
		f.CanEdit = true
		out[i] = FoodWithVariants{Food: f, Tags: tags[f.ID]}
	}
	return out, res.Total, nil
}

// FoodsSearch is the food picker: catalog foods (no quick entries) ranked for q (internal/search),
// or with an empty query the foods the caller logged most recently first, then by name. Each row
// carries its variant siblings and, for a text query, its score. A text query also matches the caller's
// tags. With nutrient filters, an empty query lists the strongest match for the first one first.
func FoodsSearch(ctx context.Context, q search.Query, filter FoodFilter) ([]FoodWithVariants, error) {
	base := database.From(ctx).Model(&Food{}).Scopes(pickableFoods(ctx)).
		Where("COALESCE(foods.quick_entry, false) = false").
		Joins("LEFT JOIN (?) AS item_usage ON item_usage.key_id = foods.id", mealItemUsage(ctx, "food_id"))
	spec := foodSpec
	spec.Browse = browseByNutrient("foods", filter.Nutrients, spec.Browse)
	base = whereNutrients(base, "foods", filter.Nutrients)
	base = whereFoodTags(ctx, base, filter.Tags)
	if q.HasText() {
		base = base.Joins("LEFT JOIN (?) AS food_tag_text ON food_tag_text.food_id = foods.id", foodTagText(ctx))
		spec.Fields = append(slices.Clone(spec.Fields), search.Field{Column: "food_tag_text.names", Weight: 0.5})
	}
	res, err := search.Run(ctx, base, spec, q)
	if err != nil {
		return nil, err
	}
	foods := []Food{}
	if ids := res.IDs(); len(ids) > 0 {
		if err := database.From(ctx).Where("id IN ?", ids).Find(&foods).Error; err != nil {
			return nil, err
		}
		foods = search.InOrder(foods, ids, func(f Food) uint { return f.ID })
	}
	byGroup, err := foodsByVariantGroup(ctx)
	if err != nil {
		return nil, err
	}
	tags, err := foodTagsByFood(ctx, res.IDs())
	if err != nil {
		return nil, err
	}
	scores := res.Scores()
	out := make([]FoodWithVariants, 0, len(foods))
	for _, f := range foods {
		row := FoodWithVariants{Food: f, Score: scores[f.ID], Tags: tags[f.ID]}
		NormalizeQuickLogFoodNameForResponse(&row.Food)
		row.CanEdit = canEditFood(ctx, &row.Food)
		if f.VariantGroupID != nil {
			for _, s := range byGroup[*f.VariantGroupID] {
				if s.ID != f.ID {
					sibling := s
					NormalizeQuickLogFoodNameForResponse(&sibling)
					row.Variants = append(row.Variants, sibling)
				}
			}
		}
		out = append(out, row)
	}
	return out, nil
}

var compositeSpec = search.Spec{
	ID:     "composite_foods.id",
	Name:   "composite_foods.name",
	Fields: []search.Field{{Column: "composite_foods.name"}},
	Boost:  usageBoost,
	Browse: usageBrowse + "composite_foods.name ASC, composite_foods.id ASC",
}

// recipeMacros sums each of the caller's recipes. Like the recipe itself, it still counts
// ingredients whose food was deleted.
func recipeMacros(ctx context.Context) *gorm.DB {
	return owned(ctx).Model(&CompositeFoodItem{}).
		Joins("JOIN foods ON foods.id = composite_food_items.food_id").
		Select(`composite_food_items.composite_food_id,
			SUM(foods.calories * composite_food_items.amount) AS calories,
			SUM(foods.protein * composite_food_items.amount) AS protein,
			SUM(foods.fiber * composite_food_items.amount) AS fiber,
			SUM(foods.carbs * composite_food_items.amount) AS carbs,
			SUM(foods.fat * composite_food_items.amount) AS fat`).
		Group("composite_food_items.composite_food_id")
}

// CompositeFoodsSearch is the caller's recipes ranked for q, or most recently logged first.
// Nutrient filters use the recipe's summed macros; only foods have tags, so a tag filter matches none.
func CompositeFoodsSearch(ctx context.Context, q search.Query, filter FoodFilter) ([]CompositeFood, error) {
	base := owned(ctx).Model(&CompositeFood{}).
		Joins("LEFT JOIN (?) AS item_usage ON item_usage.key_id = composite_foods.id", mealItemUsage(ctx, "composite_food_id"))
	if len(filter.Tags) > 0 {
		return []CompositeFood{}, nil
	}
	spec := compositeSpec
	if len(filter.Nutrients) > 0 {
		base = base.Joins("JOIN (?) AS recipe_macros ON recipe_macros.composite_food_id = composite_foods.id", recipeMacros(ctx))
		base = whereNutrients(base, "recipe_macros", filter.Nutrients)
		spec.Browse = browseByNutrient("recipe_macros", filter.Nutrients, spec.Browse)
	}
	res, err := search.Run(ctx, base, spec, q)
	if err != nil {
		return nil, err
	}
	list := []CompositeFood{}
	ids := res.IDs()
	if len(ids) == 0 {
		return list, nil
	}
	if err := owned(ctx).Where("id IN ?", ids).Preload("Items", database.Owned(ctx)).
		Preload("Items.Food", unscopedFoods).Find(&list).Error; err != nil {
		return nil, err
	}
	list = search.InOrder(list, ids, func(c CompositeFood) uint { return c.ID })
	scores := res.Scores()
	for i := range list {
		list[i].Score = scores[list[i].ID]
		for j := range list[i].Items {
			NormalizeQuickLogFoodNameForResponse(&list[i].Items[j].Food)
		}
	}
	return list, nil
}

// ErrCompositeNameTaken: the caller already has a recipe with this name.
var ErrCompositeNameTaken = apierr.New(http.StatusConflict, "you already have a recipe with this name")

// CompositeFoodCreate saves a recipe and its ingredient lines. Ingredients reference catalog foods
// by FoodID only; nothing nested is written.
func CompositeFoodCreate(ctx context.Context, cf *CompositeFood) (uint, error) {
	cf.ID = 0
	items := cf.Items
	cf.Items = nil
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := requireFoods(tx, pluck(items, func(i CompositeFoodItem) uint { return i.FoodID })); err != nil {
			return err
		}
		if err := tx.Omit(clause.Associations).Create(cf).Error; err != nil {
			if isUniqueConstraintError(err) {
				return ErrCompositeNameTaken
			}
			return err
		}
		for i := range items {
			items[i].ID = 0
			items[i].CompositeFoodID = cf.ID
		}
		if len(items) == 0 {
			return nil
		}
		return tx.Omit(clause.Associations).Create(&items).Error
	})
	if err != nil {
		return 0, err
	}
	return cf.ID, nil
}

func pluck[T, R any](items []T, id func(T) R) []R {
	out := make([]R, 0, len(items))
	for _, it := range items {
		out = append(out, id(it))
	}
	return out
}

// requireFoods fails with ErrUnknownFood unless every ID is a catalog food the caller can see
// (an FK check would accept anything, since FK checks bypass row-level security). A quick-entry food
// belongs to its one quick log (QuickLogMeal), so nothing else may use it, not even its creator's meals.
func requireFoods(tx *gorm.DB, ids []uint) error {
	uniq := map[uint]struct{}{}
	for _, id := range ids {
		uniq[id] = struct{}{}
	}
	if len(uniq) == 0 {
		return nil
	}
	list := make([]uint, 0, len(uniq))
	for id := range uniq {
		list = append(list, id)
	}
	// Unscoped: a food the admin deleted stays usable on meals and saved meals that already had it
	// (copying a planned day, editing a saved meal); the picker no longer offers it.
	var n int64
	if err := tx.Unscoped().Model(&Food{}).
		Where("id IN ? AND COALESCE(quick_entry, false) = false", list).Count(&n).Error; err != nil {
		return err
	}
	if int(n) != len(uniq) {
		return ErrUnknownFood
	}
	return nil
}

// requireComposites: every composite_food_id is one of the caller's recipes.
func requireComposites(ctx context.Context, tx *gorm.DB, ids []*uint) error {
	uniq := map[uint]struct{}{}
	for _, id := range ids {
		if id != nil {
			uniq[*id] = struct{}{}
		}
	}
	if len(uniq) == 0 {
		return nil
	}
	list := make([]uint, 0, len(uniq))
	for id := range uniq {
		list = append(list, id)
	}
	var n int64
	if err := tx.Model(&CompositeFood{}).
		Scopes(database.Owned(ctx)).Where("id IN ?", list).Count(&n).Error; err != nil {
		return err
	}
	if int(n) != len(uniq) {
		return ErrUnknownFood
	}
	return nil
}

// insertMealItems validates and writes a meal's lines. Items carry IDs only; the caller's stamp
// hook sets user_id, and the composite FK pins them to the meal's owner.
func insertMealItems(ctx context.Context, tx *gorm.DB, mealID uint, items []MealItem) error {
	if len(items) == 0 {
		return nil
	}
	if err := requireFoods(tx, pluck(items, func(i MealItem) uint { return i.FoodID })); err != nil {
		return err
	}
	if err := requireComposites(ctx, tx, pluck(items, func(i MealItem) *uint { return i.CompositeFoodID })); err != nil {
		return err
	}
	for i := range items {
		items[i].ID = 0
		items[i].MealID = mealID
	}
	return tx.Omit(clause.Associations).Create(&items).Error
}

// createMealTx writes a meal and its lines, without touching anything nested (no foods).
func createMealTx(ctx context.Context, tx *gorm.DB, meal *Meal) error {
	items := meal.Items
	meal.ID = 0
	meal.Items = nil
	if err := tx.Omit(clause.Associations).Create(meal).Error; err != nil {
		return err
	}
	if err := insertMealItems(ctx, tx, meal.ID, items); err != nil {
		return err
	}
	meal.Items = items
	return nil
}

func insertSavedMealItems(ctx context.Context, tx *gorm.DB, savedID uint, items []SavedMealItem) error {
	if len(items) == 0 {
		return nil
	}
	if err := requireFoods(tx, pluck(items, func(i SavedMealItem) uint { return i.FoodID })); err != nil {
		return err
	}
	if err := requireComposites(ctx, tx, pluck(items, func(i SavedMealItem) *uint { return i.CompositeFoodID })); err != nil {
		return err
	}
	for i := range items {
		items[i].ID = 0
		items[i].SavedMealID = savedID
	}
	return tx.Omit(clause.Associations).Create(&items).Error
}

func MealsAll(ctx context.Context, excludeIDs []uint) ([]Meal, error) {
	var meals []Meal
	query := owned(ctx).Model(&Meal{}).Order("name ASC")
	if len(excludeIDs) > 0 {
		query = query.Where("id NOT IN ?", excludeIDs)
	}
	if err := query.Preload("Items", database.Owned(ctx)).Preload("Items.Food", unscopedFoods).
		Find(&meals).Distinct("name").Error; err != nil {
		return nil, err
	}
	return meals, nil
}

var savedMealSpec = search.Spec{
	ID:     "saved_meals.id",
	Name:   "saved_meals.name",
	Fields: []search.Field{{Column: "saved_meals.name"}},
	Browse: "saved_meals.updated_at DESC, saved_meals.name ASC, saved_meals.id ASC",
}

// SavedMealsSearch is the caller's saved meals ranked for q, or most recently changed first.
func SavedMealsSearch(ctx context.Context, q search.Query) ([]SavedMeal, error) {
	res, err := search.Run(ctx, owned(ctx).Model(&SavedMeal{}), savedMealSpec, q)
	if err != nil {
		return nil, err
	}
	meals := []SavedMeal{}
	ids := res.IDs()
	if len(ids) == 0 {
		return meals, nil
	}
	if err := owned(ctx).Where("id IN ?", ids).Preload("Items", database.Owned(ctx)).
		Preload("Items.Food", unscopedFoods).Find(&meals).Error; err != nil {
		return nil, err
	}
	meals = search.InOrder(meals, ids, func(m SavedMeal) uint { return m.ID })
	usage, err := savedMealUsage(ctx, ids)
	if err != nil {
		return nil, err
	}
	scores := res.Scores()
	for i := range meals {
		meals[i].Score = scores[meals[i].ID]
		if u, ok := usage[meals[i].ID]; ok {
			meals[i].PlannedCount = u.Count
			meals[i].LastPlannedAt = u.Last
		}
		if meals[i].Items != nil {
			enrichSavedMealFoodVariants(ctx, &meals[i])
		}
	}
	return meals, nil
}

func SavedMealCreate(ctx context.Context, sm *SavedMeal) (uint, error) {
	items := sm.Items
	sm.ID = 0
	sm.Items = nil
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(sm).Error; err != nil {
			return err
		}
		return insertSavedMealItems(ctx, tx, sm.ID, items)
	})
	if err != nil {
		return 0, err
	}
	sm.Items = items
	return sm.ID, nil
}

func SavedMealByID(ctx context.Context, id uint) (*SavedMeal, error) {
	var sm SavedMeal
	if err := owned(ctx).Preload("Items", database.Owned(ctx)).Preload("Items.Food", unscopedFoods).
		First(&sm, id).Error; err != nil {
		return nil, err
	}
	enrichSavedMealFoodVariants(ctx, &sm)
	return &sm, nil
}

func SavedMealDelete(ctx context.Context, id uint) error {
	var sm SavedMeal
	if err := owned(ctx).First(&sm, id).Error; err != nil {
		return err
	}
	return database.Affected(owned(ctx).Delete(&sm))
}

func CountUnloggedPlannedBySavedMealID(ctx context.Context, savedMealID uint) (int64, error) {
	var count int64
	err := owned(ctx).Model(&PlannedMeal{}).
		Where("saved_meal_id = ? AND logged = ?", savedMealID, false).
		Count(&count).Error
	return count, err
}

func DeleteUnloggedPlannedBySavedMealID(ctx context.Context, savedMealID uint) error {
	return owned(ctx).Where("saved_meal_id = ? AND logged = ?", savedMealID, false).Delete(&PlannedMeal{}).Error
}

// SavedMealReplace updates the template name and replaces all items in one transaction.
func SavedMealReplace(ctx context.Context, id uint, incoming *SavedMeal) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var existing SavedMeal
		if err := ownedTx(ctx, tx).First(&existing, id).Error; err != nil {
			return err
		}
		if err := ownedTx(ctx, tx).Where("saved_meal_id = ?", id).Delete(&SavedMealItem{}).Error; err != nil {
			return err
		}
		if err := database.Affected(ownedTx(ctx, tx).Model(&existing).Update("name", incoming.Name)); err != nil {
			return err
		}
		return insertSavedMealItems(ctx, tx, id, incoming.Items)
	})
}

func PlannedMealCreate(ctx context.Context, pm *PlannedMeal) error {
	pm.ID = 0
	return database.From(ctx).Omit(clause.Associations).Create(pm).Error
}

func PlannedMealDelete(ctx context.Context, plannedMealID uint, dayID uint) error {
	var pm PlannedMeal
	if err := owned(ctx).Where("id = ? AND day_id = ?", plannedMealID, dayID).First(&pm).Error; err != nil {
		return err
	}
	return database.Affected(owned(ctx).Delete(&pm))
}

// PlannedMealDeleteByClientID deletes the day's planned meal its creator named clientID, for a caller
// that doesn't know its id yet. A repeat succeeds. When the create hasn't arrived, clientID is
// recorded as already deleted, so the create does nothing when it does.
func PlannedMealDeleteByClientID(ctx context.Context, date clock.Day, clientID string) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		day, err := findOrCreateDay(ctx, tx, date)
		if err != nil {
			return err
		}
		if err := lockClientID(ctx, tx, "planned_meals", clientID); err != nil {
			return err
		}
		var found []PlannedMeal
		if err := ownedTx(ctx, tx).Unscoped().Where("client_id = ?", clientID).Find(&found).Error; err != nil {
			return err
		}
		if len(found) == 0 {
			meal, err := createDeletedMealTx(tx, "")
			if err != nil {
				return err
			}
			return tx.Omit(clause.Associations).Create(&PlannedMeal{
				Model: deletedNow(), DayID: day.ID, MealID: meal.ID, ClientID: &clientID,
			}).Error
		}
		if found[0].DayID != day.ID {
			return gorm.ErrRecordNotFound
		}
		return ownedTx(ctx, tx).Delete(&found[0]).Error
	})
}

func deletedNow() gorm.Model {
	return gorm.Model{DeletedAt: gorm.DeletedAt{Time: clock.Now(), Valid: true}}
}

func createDeletedMealTx(tx *gorm.DB, clientID string) (Meal, error) {
	meal := Meal{Model: deletedNow(), ClientID: nilIfEmpty(clientID)}
	err := tx.Omit(clause.Associations).Create(&meal).Error
	return meal, err
}

func PlannedMealSetSkipped(ctx context.Context, plannedMealID uint, dayID uint, skipped bool) error {
	var pm PlannedMeal
	if err := owned(ctx).Where("id = ? AND day_id = ?", plannedMealID, dayID).First(&pm).Error; err != nil {
		return err
	}
	return owned(ctx).Model(&pm).Update("skipped", skipped).Error
}

func NextPlannedMealDisplayOrder(ctx context.Context, dayID uint) (int, error) {
	var next int
	err := owned(ctx).Model(&PlannedMeal{}).
		Where("day_id = ? AND logged = ?", dayID, false).
		Select("COALESCE(MAX(display_order), -1) + 1").
		Scan(&next).Error
	return next, err
}

// PlannedRef names a planned meal by id or, before the client knows its id, by the client_id it was
// created with.
type PlannedRef struct {
	ID       uint   `json:"id"`
	ClientID string `json:"client_id"`
}

// plannedRefIDs is the ids of refs in order, without the client_ids that aren't in the day's plan
// (not arrived yet, deleted or logged since).
func plannedRefIDs(ctx context.Context, dayID uint, refs []PlannedRef) ([]uint, error) {
	ids := make([]uint, 0, len(refs))
	for _, r := range refs {
		if r.ClientID == "" {
			ids = append(ids, r.ID)
			continue
		}
		var id []uint
		if err := owned(ctx).Model(&PlannedMeal{}).
			Where("client_id = ? AND day_id = ? AND logged = ?", r.ClientID, dayID, false).Pluck("id", &id).Error; err != nil {
			return nil, err
		}
		ids = append(ids, id...)
	}
	return ids, nil
}

func PlannedMealReorder(ctx context.Context, dayID uint, orderedIDs []uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
			Where("day_id = ? AND logged = ?", dayID, false).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if len(orderedIDs) == 0 {
				return nil
			}
			return ErrInvalidRequest.Withf("no planned meals to reorder")
		}
		if int(count) != len(orderedIDs) {
			return ErrInvalidRequest.Withf("planned meal count mismatch: expected %d ids, got %d", count, len(orderedIDs))
		}
		seen := make(map[uint]struct{}, len(orderedIDs))
		for _, id := range orderedIDs {
			if _, dup := seen[id]; dup {
				return ErrInvalidRequest.Withf("duplicate planned meal id in reorder list")
			}
			seen[id] = struct{}{}
			var pm PlannedMeal
			if err := ownedTx(ctx, tx).Where("id = ? AND day_id = ? AND logged = ?", id, dayID, false).First(&pm).Error; err != nil {
				return err
			}
		}
		for i, id := range orderedIDs {
			if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
				Where("id = ? AND day_id = ?", id, dayID).
				Update("display_order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func MealByID(ctx context.Context, id uint) (*Meal, error) {
	var meal Meal
	if err := owned(ctx).Preload("Items", database.Owned(ctx)).Preload("Items.Food", unscopedFoods).
		First(&meal, id).Error; err != nil {
		return nil, err
	}
	enrichMealFoodVariants(ctx, &meal)
	return &meal, nil
}

func MealCreate(ctx context.Context, meal *Meal) (uint, error) {
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		return createMealTx(ctx, tx, meal)
	})
	if err != nil {
		return 0, err
	}
	return meal.ID, nil
}

func createDefaultPlan(db *gorm.DB) (Plan, error) {
	p := Plan{
		Name:     "Default",
		Calories: 2000,
		Protein:  150,
		Fiber:    30,
		Carbs:    200,
		Fat:      65,
	}
	if err := db.Omit(clause.Associations).Create(&p).Error; err != nil {
		return Plan{}, err
	}
	return p, nil
}

func planForDate(ctx context.Context, db *gorm.DB, date clock.Day) (Plan, error) {
	var plan Plan
	err := ownedTx(ctx, db).
		Where("effective_from IS NOT NULL AND effective_from <= ?", date).
		Order("effective_from DESC, id DESC").
		First(&plan).Error
	if err == nil {
		return plan, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return Plan{}, err
	}

	if err := ownedTx(ctx, db).Order("id ASC").First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return createDefaultPlan(db)
		}
		return Plan{}, err
	}
	return plan, nil
}

func findOrCreateDay(ctx context.Context, tx *gorm.DB, date clock.Day) (DietDay, error) {
	var day DietDay
	err := ownedTx(ctx, tx).Where("date = ?", date).First(&day).Error
	if err == nil {
		return day, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return DietDay{}, err
	}
	plan, err := planForDate(ctx, tx, date)
	if err != nil {
		return DietDay{}, err
	}
	day = DietDay{Date: date, PlanID: plan.ID}
	if err := database.CreateInSavepoint(tx, &day); err != nil {
		if !isUniqueConstraintError(err) {
			return DietDay{}, err
		}
		day = DietDay{}
		if err := ownedTx(ctx, tx).Where("date = ?", date).First(&day).Error; err != nil {
			return DietDay{}, err
		}
	}
	return day, nil
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "duplicate key") ||
		strings.Contains(s, "unique constraint") ||
		strings.Contains(s, "unique constraint failed")
}

func loadDietDayWithPreloads(ctx context.Context, id uint) (DietDay, error) {
	days, err := loadDietDaysWithPreloads(ctx, []uint{id})
	if err != nil {
		return DietDay{}, err
	}
	if len(days) == 0 {
		return DietDay{}, gorm.ErrRecordNotFound
	}
	return days[0], nil
}

// CountPlannedMealsPerDay counts the planned meals of each day from first to last: those still to eat,
// and all of them.
func CountPlannedMealsPerDay(ctx context.Context, first, last clock.Day) (unlogged, all map[clock.Day]int, err error) {
	var rows []struct {
		Date            clock.Day
		Logged, Skipped bool
	}
	if err := owned(ctx).Model(&PlannedMeal{}).
		Joins("JOIN days ON days.id = planned_meals.day_id AND days.user_id = planned_meals.user_id").
		Where("days.date BETWEEN ? AND ?", first, last).
		Where("planned_meals.deleted_at IS NULL").
		Where("days.deleted_at IS NULL").
		Select("days.date, planned_meals.logged, planned_meals.skipped").
		Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	unlogged, all = map[clock.Day]int{}, map[clock.Day]int{}
	for _, r := range rows {
		all[r.Date]++
		if !r.Logged && !r.Skipped {
			unlogged[r.Date]++
		}
	}
	return unlogged, all, nil
}

func DayByID(ctx context.Context, id int) (*DietDay, error) {
	day, err := loadDietDayWithPreloads(ctx, uint(id))
	if err != nil {
		return nil, err
	}
	return &day, nil
}

// preloadDietDay loads a day's plan, planned meals and logged meals with their foods.
func preloadDietDay(ctx context.Context) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Preload("PlannedMeals", database.Owned(ctx)).
			Scopes(preloadMeal(ctx, "PlannedMeals.Meal")).
			Preload("Plan", database.Owned(ctx)).
			Preload("Logs", database.Owned(ctx)).
			Scopes(preloadMeal(ctx, "Logs.Meal"))
	}
}

func DaysByDateRange(ctx context.Context, first, last clock.Day) ([]DietDay, error) {
	var days []DietDay
	err := owned(ctx).WithContext(ctx).Scopes(preloadDietDay(ctx)).
		Where("date BETWEEN ? AND ?", first, last).
		Order("date ASC").
		Find(&days).Error
	return days, err
}

func DayByIDGeneric(ctx context.Context, id uint) (DietDay, error) {
	var day DietDay
	err := owned(ctx).WithContext(ctx).Scopes(preloadDietDay(ctx)).First(&day, id).Error
	return day, err
}

// MealDayTotals aggregates logged macros for one diet day from day_logs.
type MealDayTotals struct {
	Calories float32
	Protein  float32
	Fiber    float32
	Carbs    float32
	Fat      float32
}

func CalculateTotals(ctx context.Context, dayID uint) MealDayTotals {
	return calculateTotalsForDays(ctx, []uint{dayID})[dayID]
}

func AllMealDays(ctx context.Context) ([]DietDay, error) {
	var days []DietDay
	if err := owned(ctx).Find(&days).Error; err != nil {
		return nil, err
	}
	return days, nil
}

func GoalsToday(ctx context.Context) (*Plan, error) {
	todayDay, err := findToday(ctx)
	if err != nil {
		return nil, err
	}
	var plan Plan
	if err := owned(ctx).First(&plan, todayDay.PlanID).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

// findToday is FindDayByDate for the user's today.
func findToday(ctx context.Context) (*DietDay, error) {
	today, err := userday.Today(ctx)
	if err != nil {
		return nil, err
	}
	return FindDayByDate(ctx, today)
}

func FindDayByDate(ctx context.Context, date clock.Day) (*DietDay, error) {
	day, err := findOrCreateDay(ctx, database.From(ctx), date)
	if err != nil {
		return nil, err
	}
	return &day, nil
}

func CreateDayMeal(ctx context.Context, dayMeal *DayLog) error {
	return database.From(ctx).Omit(clause.Associations).Create(dayMeal).Error
}

func DayLogExists(ctx context.Context, dayID uint, mealID uint) (bool, error) {
	var count int64
	err := owned(ctx).Model(&DayLog{}).
		Where("day_id = ? AND meal_id = ?", dayID, mealID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// DeleteLoggedMeal removes a logged meal from a day. It is idempotent: a log that is already
// gone is success, so a repeated (or retried) unlog does not fail. The planned meal it was logged
// from, as is or with changes, goes back to planned.
func DeleteLoggedMeal(ctx context.Context, dayID uint, mealID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var logs []DayLog
		if err := ownedTx(ctx, tx).Where("day_id = ? AND meal_id = ?", dayID, mealID).Find(&logs).Error; err != nil {
			return err
		}
		if len(logs) == 0 {
			return nil
		}
		if err := ownedTx(ctx, tx).Where("day_id = ? AND meal_id = ?", dayID, mealID).Delete(&DayLog{}).Error; err != nil {
			return err
		}
		plannedIDs := []uint{}
		for _, l := range logs {
			if l.PlannedMealID != nil {
				plannedIDs = append(plannedIDs, *l.PlannedMealID)
			}
		}
		match := tx.Where("meal_id = ?", mealID)
		if len(plannedIDs) > 0 {
			match = match.Or("id IN ?", plannedIDs)
		}
		return ownedTx(ctx, tx).Model(&PlannedMeal{}).
			Where("day_id = ? AND logged = ?", dayID, true).
			Where(match).
			Update("logged", false).Error
	})
}

// LogPlannedMeal marks the day's planned meal as logged and ensures exactly one day log exists
// for it. Repeating the call is a no-op. Returns gorm.ErrRecordNotFound when the day has no such
// planned meal.
func LogPlannedMeal(ctx context.Context, dayID uint, mealID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE serializes concurrent calls for the same planned meal even when it is
		// already logged=true (after an unlog, which keeps the flag), so the day_log count below
		// sees the other call's insert instead of both inserting and one hitting
		// uq_day_logs_day_meal.
		var pm PlannedMeal
		if err := ownedTx(ctx, tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("day_id = ? AND meal_id = ?", dayID, mealID).First(&pm).Error; err != nil {
			return err
		}
		if !pm.Logged || pm.Skipped {
			if err := ownedTx(ctx, tx).Model(&pm).Updates(map[string]any{"logged": true, "skipped": false}).Error; err != nil {
				return err
			}
		}
		var count int64
		if err := ownedTx(ctx, tx).Model(&DayLog{}).
			Where("day_id = ? AND meal_id = ?", dayID, mealID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		return tx.Omit(clause.Associations).Create(&DayLog{DayID: dayID, MealID: mealID, PlannedMealID: &pm.ID}).Error
	})
}

// LogEditedPlannedMeal logs a changed copy (loggedMealID) of the day's planned meal whose meal is
// plannedMealID, and marks that planned meal logged. Returns gorm.ErrRecordNotFound when the day
// has no such planned meal.
func LogEditedPlannedMeal(ctx context.Context, dayID, plannedMealID, loggedMealID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var pm PlannedMeal
		if err := ownedTx(ctx, tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("day_id = ? AND meal_id = ?", dayID, plannedMealID).First(&pm).Error; err != nil {
			return err
		}
		if err := tx.Omit(clause.Associations).Create(&DayLog{DayID: dayID, MealID: loggedMealID, PlannedMealID: &pm.ID}).Error; err != nil {
			return err
		}
		return ownedTx(ctx, tx).Model(&pm).Updates(map[string]any{"logged": true, "skipped": false}).Error
	})
}

func UpdateDayLogMeal(ctx context.Context, dayID uint, oldMealID uint, newMealID uint) error {
	var log DayLog
	if err := owned(ctx).Where("day_id = ? AND meal_id = ?", dayID, oldMealID).First(&log).Error; err != nil {
		return err
	}
	return database.Affected(owned(ctx).Model(&log).Update("meal_id", newMealID))
}

func PlansGetAll(ctx context.Context, params query.Params) (*query.ListResult[Plan], error) {
	return query.List[Plan](owned(ctx).WithContext(ctx), params, "id", true)
}

func CompositeFoodByID(ctx context.Context, id uint) (*CompositeFood, error) {
	var cf CompositeFood
	if err := owned(ctx).Preload("Items", database.Owned(ctx)).Preload("Items.Food", unscopedFoods).
		First(&cf, id).Error; err != nil {
		return nil, err
	}
	for i := range cf.Items {
		NormalizeQuickLogFoodNameForResponse(&cf.Items[i].Food)
	}
	return &cf, nil
}

// UpdatePlanMacros makes macros the targets from the user's today onwards, as a version named after
// plan id. A reason a quick action stored on today's version stays.
func UpdatePlanMacros(ctx context.Context, id uint, macros PlanMacros) (*Plan, error) {
	today, err := userday.Today(ctx)
	if err != nil {
		return nil, err
	}
	var plan Plan
	err = database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var base Plan
		if err := ownedTx(ctx, tx).First(&base, id).Error; err != nil {
			return err
		}
		plan, err = savePlanVersionTx(ctx, tx, today, base.Name, macros, nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// PlanMacros are the targets of one diet plan version.
type PlanMacros struct{ Calories, Protein, Fiber, Carbs, Fat float32 }

// PlanInForce is the plan that applies on date.
func PlanInForce(ctx context.Context, date clock.Day) (*Plan, error) {
	plan, err := planForDate(ctx, database.From(ctx), date)
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// SavePlanVersion makes macros the targets from date onwards, with the reason for the change.
func SavePlanVersion(ctx context.Context, date clock.Day, macros PlanMacros, reason string) (*Plan, error) {
	var plan Plan
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		base, err := planForDate(ctx, tx, date)
		if err != nil {
			return err
		}
		plan, err = savePlanVersionTx(ctx, tx, date, base.Name, macros, &reason)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// savePlanVersionTx updates the version that took effect on date, or adds one. Days from date on
// point at it, up to the next version if one is dated later; earlier days keep theirs. A nil reason
// leaves the stored one alone.
func savePlanVersionTx(ctx context.Context, tx *gorm.DB, date clock.Day, name string, macros PlanMacros, reason *string) (Plan, error) {
	// Two saves at once would otherwise both find no version for date and each add one.
	if err := database.XactLock(ctx, tx, "plans.effective_from", date.String()); err != nil {
		return Plan{}, err
	}
	var plan Plan
	if err := ownedTx(ctx, tx).Where("effective_from = ?", date).
		Order("id DESC").Limit(1).Find(&plan).Error; err != nil {
		return Plan{}, err
	}
	plan.Name, plan.EffectiveFrom = name, &date
	plan.Calories, plan.Protein, plan.Fiber, plan.Carbs, plan.Fat = macros.Calories, macros.Protein, macros.Fiber, macros.Carbs, macros.Fat
	if reason != nil {
		plan.Reason = *reason
	}
	if err := tx.Omit(clause.Associations).Save(&plan).Error; err != nil {
		return Plan{}, err
	}
	days := ownedTx(ctx, tx).Model(&DietDay{}).Where("date >= ?", date)
	var next []clock.Day
	if err := ownedTx(ctx, tx).Model(&Plan{}).Where("effective_from > ?", date).
		Order("effective_from").Limit(1).Pluck("effective_from", &next).Error; err != nil {
		return Plan{}, err
	}
	if len(next) > 0 {
		days = days.Where("date < ?", next[0])
	}
	return plan, days.Update("plan_id", plan.ID).Error
}

// PlanVersions is every plan version with an effective date, oldest first.
func PlanVersions(ctx context.Context) ([]Plan, error) {
	var rows []Plan
	err := owned(ctx).Where("effective_from IS NOT NULL").Order("effective_from ASC, id ASC").Find(&rows).Error
	return rows, err
}

func DeleteSavedMeal(ctx context.Context, id uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var sm SavedMeal
		if err := ownedTx(ctx, tx).First(&sm, id).Error; err != nil {
			return err
		}
		if err := ownedTx(ctx, tx).Where("saved_meal_id = ? AND logged = ?", id, false).Delete(&PlannedMeal{}).Error; err != nil {
			return err
		}
		return database.Affected(ownedTx(ctx, tx).Delete(&sm))
	})
}

// lockClientID serializes creates that carry the same client_id (a retry racing the original
// request, or a double submit) with a transaction-scoped advisory lock on Postgres. The caller's
// "does a row with this client_id exist?" check then runs after the other transaction committed,
// so the replay returns cleanly instead of failing on the unique index with a 500. The key
// includes the user, so two users never wait on each other.
func lockClientID(ctx context.Context, tx *gorm.DB, table, clientID string) error {
	return database.XactLock(ctx, tx, table+".client_id", clientID)
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// AddPlannedMealFromSavedMeal appends a planned copy of a saved meal. A non-empty clientID makes it
// idempotent: when a planned meal with that id exists, nothing is created.
func AddPlannedMealFromSavedMeal(ctx context.Context, date clock.Day, savedMealID uint, meal *Meal, clientID string) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		day, err := findOrCreateDay(ctx, tx, date)
		if err != nil {
			return err
		}
		if clientID != "" {
			if err := lockClientID(ctx, tx, "planned_meals", clientID); err != nil {
				return err
			}
			// Unscoped: the unique index covers soft-deleted planned meals too, so a replay
			// after the planned meal was removed is still a replay. The count is the caller's own
			// rows: another user's identical client_id is not a replay of this request.
			var existing int64
			if err := ownedTx(ctx, tx).Unscoped().Model(&PlannedMeal{}).Where("client_id = ?", clientID).Count(&existing).Error; err != nil {
				return err
			}
			if existing > 0 {
				return nil
			}
		}
		if err := createMealTx(ctx, tx, meal); err != nil {
			return err
		}
		var next int
		if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
			Where("day_id = ? AND logged = ?", day.ID, false).
			Select("COALESCE(MAX(display_order), -1) + 1").
			Scan(&next).Error; err != nil {
			return err
		}
		sid := savedMealID
		pm := PlannedMeal{
			DayID:        day.ID,
			MealID:       meal.ID,
			SavedMealID:  &sid,
			Logged:       false,
			DisplayOrder: next,
			ClientID:     nilIfEmpty(clientID),
		}
		return tx.Omit(clause.Associations).Create(&pm).Error
	})
}

type QuickLogParams struct {
	DisplayName   string
	FoodRowName   string
	Calories      float32
	Protein       float32
	Carbs         float32
	Fat           float32
	Fiber         float32
	Date          clock.Day
	ReplaceMealID uint
	// ReplaceClientIDs names quick logs this one replaces by client_id, for a caller that doesn't know
	// their ids yet. At most one is still logged: an edit of an edit lists both.
	ReplaceClientIDs []string
	// ClientID, when set, makes the call idempotent: if a meal with this id exists, nothing is created.
	ClientID string
}

func QuickLogMeal(ctx context.Context, params QuickLogParams) (dayID uint, err error) {
	err = database.From(ctx).Transaction(func(tx *gorm.DB) error {
		day, derr := findOrCreateDay(ctx, tx, params.Date)
		if derr != nil {
			return derr
		}
		dayID = day.ID
		if err := lockQuickLogs(ctx, tx, params); err != nil {
			return err
		}
		if params.ClientID != "" {
			var existing int64
			if cerr := ownedTx(ctx, tx).Unscoped().Model(&Meal{}).Where("client_id = ?", params.ClientID).Count(&existing).Error; cerr != nil {
				return cerr
			}
			if existing > 0 {
				return nil
			}
		}
		food := Food{
			Name:          params.FoodRowName,
			ServingType:   "",
			ServingAmount: 1,
			Calories:      params.Calories,
			Protein:       params.Protein,
			Fiber:         params.Fiber,
			Carbs:         params.Carbs,
			Fat:           params.Fat,
			QuickEntry:    true,
		}
		if err := tx.Omit(clause.Associations).Create(&food).Error; err != nil {
			return err
		}
		meal := Meal{
			Name:     params.DisplayName,
			ClientID: nilIfEmpty(params.ClientID),
		}
		if err := createMealTx(ctx, tx, &meal); err != nil {
			return err
		}
		if err := tx.Omit(clause.Associations).Create(&MealItem{MealID: meal.ID, FoodID: food.ID, Amount: 1}).Error; err != nil {
			return err
		}
		replaced, err := replacedLog(ctx, tx, dayID, params)
		if err != nil {
			return err
		}
		if replaced != nil {
			oldMealID := replaced.MealID
			if err := database.Affected(ownedTx(ctx, tx).Model(replaced).Update("meal_id", meal.ID)); err != nil {
				return err
			}
			return deleteMealIfUnusedTx(ctx, tx, oldMealID)
		}
		return tx.Omit(clause.Associations).Create(&DayLog{
			DayID:  dayID,
			MealID: meal.ID,
		}).Error
	})
	return dayID, err
}

// lockQuickLogs locks every client_id the quick log touches, in one order so that two edits of the
// same meal can't deadlock.
func lockQuickLogs(ctx context.Context, tx *gorm.DB, params QuickLogParams) error {
	ids := slices.Clone(params.ReplaceClientIDs)
	if params.ClientID != "" {
		ids = append(ids, params.ClientID)
	}
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if err := lockClientID(ctx, tx, "meals", id); err != nil {
			return err
		}
	}
	return nil
}

// replacedLog is the day's log the quick log takes over, or nil when it replaces nothing or nothing
// it replaces has arrived. A client_id that hasn't arrived is recorded as already deleted, so that
// quick log does nothing when it does.
func replacedLog(ctx context.Context, tx *gorm.DB, dayID uint, params QuickLogParams) (*DayLog, error) {
	var mealIDs []uint
	if params.ReplaceMealID != 0 {
		mealIDs = append(mealIDs, params.ReplaceMealID)
	}
	for _, clientID := range params.ReplaceClientIDs {
		var found []uint
		if err := ownedTx(ctx, tx).Unscoped().Model(&Meal{}).Where("client_id = ?", clientID).Pluck("id", &found).Error; err != nil {
			return nil, err
		}
		if len(found) == 0 {
			if _, err := createDeletedMealTx(tx, clientID); err != nil {
				return nil, err
			}
		}
		mealIDs = append(mealIDs, found...)
	}
	if len(mealIDs) == 0 {
		return nil, nil
	}
	var logs []DayLog
	if err := ownedTx(ctx, tx).Where("day_id = ? AND meal_id IN ?", dayID, mealIDs).Find(&logs).Error; err != nil {
		return nil, err
	}
	if len(logs) != 1 {
		return nil, ErrInvalidRequest.Withf("the meal to replace isn't logged on this day")
	}
	return &logs[0], nil
}

func EditLoggedMeal(ctx context.Context, dayID uint, oldMealID uint, meal *Meal) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var log DayLog
		if err := ownedTx(ctx, tx).Where("day_id = ? AND meal_id = ?", dayID, oldMealID).First(&log).Error; err != nil {
			return err
		}
		if err := createMealTx(ctx, tx, meal); err != nil {
			return err
		}
		if err := database.Affected(ownedTx(ctx, tx).Model(&log).Update("meal_id", meal.ID)); err != nil {
			return err
		}
		return deleteMealIfUnusedTx(ctx, tx, oldMealID)
	})
}

// deleteMealIfUnusedTx soft-deletes a meal and its items once no day log or planned meal points at it.
func deleteMealIfUnusedTx(ctx context.Context, tx *gorm.DB, mealID uint) error {
	var refs int64
	if err := ownedTx(ctx, tx).Model(&DayLog{}).Where("meal_id = ?", mealID).Count(&refs).Error; err != nil {
		return err
	}
	if refs > 0 {
		return nil
	}
	if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).Where("meal_id = ?", mealID).Count(&refs).Error; err != nil {
		return err
	}
	if refs > 0 {
		return nil
	}
	if err := ownedTx(ctx, tx).Where("meal_id = ?", mealID).Delete(&MealItem{}).Error; err != nil {
		return err
	}
	return ownedTx(ctx, tx).Delete(&Meal{}, mealID).Error
}

// CopyPlannedMeals appends a copy of every planned meal on the source day, logged or not (in its
// order), to each target day, after whatever that day already has. Each copy gets its own Meal row,
// so editing or logging one day never touches another. Targets equal to the source are skipped. Returns how many
// meals the source day had.
func CopyPlannedMeals(ctx context.Context, from clock.Day, to []clock.Day) (int, error) {
	var n int
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		src, err := findOrCreateDay(ctx, tx, from)
		if err != nil {
			return err
		}
		planned, err := plannedToCopy(ctx, tx, src.ID)
		if err != nil {
			return err
		}
		n = len(planned)
		if n == 0 {
			return nil
		}
		seen := map[clock.Day]bool{from: true}
		for _, date := range to {
			if seen[date] {
				continue
			}
			seen[date] = true
			day, err := findOrCreateDay(ctx, tx, date)
			if err != nil {
				return err
			}
			var next int
			if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
				Where("day_id = ? AND logged = ?", day.ID, false).
				Select("COALESCE(MAX(display_order), -1) + 1").
				Scan(&next).Error; err != nil {
				return err
			}
			for i, p := range planned {
				meal := copyMeal(p.Meal)
				if err := createMealTx(ctx, tx, &meal); err != nil {
					return err
				}
				pm := PlannedMeal{
					DayID:        day.ID,
					MealID:       meal.ID,
					SavedMealID:  p.SavedMealID,
					DisplayOrder: next + i,
				}
				if err := tx.Omit(clause.Associations).Create(&pm).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	return n, err
}

var ErrPlannedMealLogged = apierr.New(http.StatusConflict, "this planned meal is already logged")

// UpdatePlannedMealItems gives one day's planned meal new items (and a new name when given) by
// pointing it at a fresh Meal row, so nothing else that shares the old row changes. The saved meal
// it came from is never touched. Refused with ErrPlannedMealLogged once it is logged.
func UpdatePlannedMealItems(ctx context.Context, plannedMealID uint, name string, items []MealItem) (*PlannedMeal, error) {
	var pm PlannedMeal
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ownedTx(ctx, tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Meal", database.Owned(ctx)).
			First(&pm, plannedMealID).Error; err != nil {
			return err
		}
		if pm.Logged {
			return ErrPlannedMealLogged
		}
		if name == "" {
			name = pm.Meal.Name
		}
		oldMealID := pm.MealID
		meal := Meal{Name: name, Items: items}
		if err := createMealTx(ctx, tx, &meal); err != nil {
			return err
		}
		if err := database.Affected(ownedTx(ctx, tx).Model(&PlannedMeal{}).Where("id = ?", pm.ID).Update("meal_id", meal.ID)); err != nil {
			return err
		}
		pm.MealID, pm.Meal = meal.ID, meal
		return deleteMealIfUnusedTx(ctx, tx, oldMealID)
	})
	if err != nil {
		return nil, err
	}
	return &pm, nil
}
