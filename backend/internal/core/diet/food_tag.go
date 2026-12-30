package diet

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// FoodTag is one user's own label on a food ("cereal", "meal prep"). Foods are shared, tags aren't.
type FoodTag struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	database.Owner
	FoodID uint   `gorm:"not null"`
	Name   string `gorm:"not null"`
}

func (FoodTag) TableName() string { return "food_tags" }

// FoodFilter narrows the food picker; a row must match everything in it.
type FoodFilter struct {
	Nutrients []NutrientFilter
	Tags      []string
}

const (
	maxFoodTagLength = 30
	maxTagsPerFood   = 20
)

var (
	errInvalidFoodTag  = apierr.New(http.StatusBadRequest, "a tag is up to 30 characters, without commas or quotes")
	errTooManyFoodTags = apierr.New(http.StatusBadRequest, "a food can have up to 20 tags")
)

func normalizeFoodTag(raw string) string {
	return strings.ToLower(strings.Join(strings.Fields(raw), " "))
}

func normalizeFoodTags(raw []string) []string {
	tags := []string{}
	for _, r := range raw {
		if tag := normalizeFoodTag(r); tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}

func parseTagList(raw string) []string { return normalizeFoodTags(strings.Split(raw, ",")) }

func whereFoodTags(ctx context.Context, tx *gorm.DB, tags []string) *gorm.DB {
	for _, tag := range tags {
		tx = tx.Where("foods.id IN (?)", owned(ctx).Model(&FoodTag{}).Select("food_id").Where("name = ?", tag))
	}
	return tx
}

func foodTagText(ctx context.Context) *gorm.DB {
	return owned(ctx).Model(&FoodTag{}).Select("food_id, string_agg(name, ' ') AS names").Group("food_id")
}

func foodTagsByFood(ctx context.Context, foodIDs []uint) (map[uint][]string, error) {
	byFood := map[uint][]string{}
	if len(foodIDs) == 0 {
		return byFood, nil
	}
	var rows []FoodTag
	if err := owned(ctx).Where("food_id IN ?", foodIDs).Order("name").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		byFood[r.FoodID] = append(byFood[r.FoodID], r.Name)
	}
	return byFood, nil
}

// FoodTagNames is every tag on the caller's foods, by name. Deleting a food is a soft delete that keeps
// its tag rows, so those are left out here.
func FoodTagNames(ctx context.Context) ([]string, error) {
	names := []string{}
	liveFoods := database.From(ctx).Model(&Food{}).Select("id")
	err := owned(ctx).Model(&FoodTag{}).Where("food_id IN (?)", liveFoods).
		Distinct("name").Order("name").Pluck("name", &names).Error
	return names, err
}

// SetFoodTags replaces the caller's tags on a food and returns them as saved.
func SetFoodTags(ctx context.Context, foodID uint, raw []string) ([]string, error) {
	tags := normalizeFoodTags(raw)
	if len(tags) > maxTagsPerFood {
		return nil, errTooManyFoodTags
	}
	for _, tag := range tags {
		if utf8.RuneCountInString(tag) > maxFoodTagLength || strings.ContainsAny(tag, `,"`) {
			return nil, errInvalidFoodTag
		}
	}
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Select("id").First(&Food{}, foodID).Error; err != nil {
			return err
		}
		if err := tx.Scopes(database.Owned(ctx)).Where("food_id = ?", foodID).Delete(&FoodTag{}).Error; err != nil {
			return err
		}
		if len(tags) == 0 {
			return nil
		}
		rows := make([]FoodTag, len(tags))
		for i, tag := range tags {
			rows[i] = FoodTag{FoodID: foodID, Name: tag}
		}
		return tx.Omit(clause.Associations).Create(&rows).Error
	})
	return tags, err
}

func getFoodTags(c *gin.Context) {
	tags, err := FoodTagNames(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"tags": tags})
}

type foodTagsBody struct {
	Tags []string `json:"tags"`
}

func putFoodTags(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var req foodTagsBody
	if !bind.JSON(c, &req) {
		return
	}
	tags, err := SetFoodTags(c.Request.Context(), id, req.Tags)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"tags": tags})
}
