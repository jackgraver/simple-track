package restaurants

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"be-simpletracker/internal/core/diet/restaurants/site"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Cover is a restaurant's picture, in its own table so listing restaurants never reads the bytes.
type Cover struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	database.Owner
	RestaurantID uint     `gorm:"not null;uniqueIndex"`
	Image        []byte   `gorm:"not null"`
	ContentType  string   `gorm:"not null"`
	Fit          site.Fit `gorm:"not null"`
	Background   string   `gorm:"not null;default:''"`
	SourceURL    string   `gorm:"not null"`
	// Version is a hash of the image: it's in the image's URL, which browsers cache for good.
	Version string `gorm:"not null"`
}

func (Cover) TableName() string { return "restaurant_covers" }

// CoverInfo is what the SPA needs to show the cover, which it loads from /:id/cover?v=<version>.
type CoverInfo struct {
	Version    string   `json:"version"`
	Fit        site.Fit `json:"fit"`
	Background string   `json:"background"`
}

func coverInfos(ctx context.Context, ids ...uint) (map[uint]*CoverInfo, error) {
	q := database.From(ctx).Scopes(database.Owned(ctx)).Select("restaurant_id", "version", "fit", "background")
	if len(ids) > 0 {
		q = q.Where("restaurant_id IN ?", ids)
	}
	var rows []Cover
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]*CoverInfo, len(rows))
	for _, c := range rows {
		out[c.RestaurantID] = &CoverInfo{Version: c.Version, Fit: c.Fit, Background: c.Background}
	}
	return out, nil
}

// SetCover replaces the restaurant's cover. The caller has already fetched img: nothing here may
// wait on the network, since it runs in the request's transaction.
func SetCover(ctx context.Context, id uint, img *site.Image, sourceURL string) (*Detail, error) {
	r, err := find(ctx, id)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(img.Data)
	c := Cover{
		RestaurantID: r.ID, Image: img.Data, ContentType: img.ContentType, Fit: img.Fit, Background: img.Background,
		SourceURL: sourceURL, Version: hex.EncodeToString(sum[:8]),
	}
	err = database.From(ctx).Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "restaurant_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"updated_at", "image", "content_type", "fit", "background", "source_url", "version"}),
	}).Create(&c).Error
	if err != nil {
		return nil, err
	}
	return detailOf(ctx, r)
}

func RemoveCover(ctx context.Context, id uint) (*Detail, error) {
	r, err := find(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := deleteCover(ctx, database.From(ctx), id); err != nil {
		return nil, err
	}
	return detailOf(ctx, r)
}

func deleteCover(ctx context.Context, db *gorm.DB, restaurantID uint) error {
	return db.Scopes(database.Owned(ctx)).Where("restaurant_id = ?", restaurantID).Delete(&Cover{}).Error
}

func GetCover(ctx context.Context, restaurantID uint) (*Cover, error) {
	var c Cover
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("restaurant_id = ?", restaurantID).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
