package water

import (
	"context"
	"net/http"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
)

// Settings is one row per user, created on first save. A nil field was never chosen.
type Settings struct {
	database.Owner
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
	GoalOz      *float64  `json:"goal_oz"`
	DisplayUnit *string   `json:"display_unit"`
}

func (Settings) TableName() string { return "water_settings" }

var (
	ErrGoalNotPositive    = apierr.Invalid("goal_oz must be positive")
	ErrUnknownDisplayUnit = apierr.Invalid("display_unit must be oz or ml")
	ErrNothingToSave      = apierr.Invalid("goal_oz or display_unit is required")
	ErrNotYourDisplayUnit = apierr.Invalid("display_unit can only be changed by its owner")
)

func GetSettings(ctx context.Context) (Settings, error) {
	var rows []Settings
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Limit(1).Find(&rows).Error; err != nil {
		return Settings{}, err
	}
	if len(rows) == 0 {
		return Settings{}, nil
	}
	return rows[0], nil
}

type settingsBody struct {
	GoalOz      *float64 `json:"goal_oz"`
	DisplayUnit *string  `json:"display_unit"`
}

func (b settingsBody) validate() error {
	if b.GoalOz == nil && b.DisplayUnit == nil {
		return ErrNothingToSave
	}
	if b.GoalOz != nil && *b.GoalOz <= 0 {
		return ErrGoalNotPositive
	}
	if b.DisplayUnit != nil && *b.DisplayUnit != "oz" && *b.DisplayUnit != "ml" {
		return ErrUnknownDisplayUnit
	}
	return nil
}

// SaveSettings changes the fields that are set.
func SaveSettings(ctx context.Context, b settingsBody) (Settings, error) {
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return Settings{}, database.ErrNoIdentity
	}
	if b.DisplayUnit != nil && id.Owner() != id.UserID {
		return Settings{}, ErrNotYourDisplayUnit
	}
	return upsertSettings(ctx, b, `
		goal_oz = COALESCE(EXCLUDED.goal_oz, water_settings.goal_oz),
		display_unit = COALESCE(EXCLUDED.display_unit, water_settings.display_unit)`)
}

// ImportSettings fills in the fields the user never chose. It is one statement, so two devices
// uploading at once can't overwrite each other or a value the user just picked.
func ImportSettings(ctx context.Context, b settingsBody) (Settings, error) {
	return upsertSettings(ctx, b, `
		goal_oz = COALESCE(water_settings.goal_oz, EXCLUDED.goal_oz),
		display_unit = COALESCE(water_settings.display_unit, EXCLUDED.display_unit)`)
}

func upsertSettings(ctx context.Context, b settingsBody, onConflict string) (Settings, error) {
	if err := b.validate(); err != nil {
		return Settings{}, err
	}
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return Settings{}, database.ErrNoIdentity
	}
	now := clock.Now()
	err := database.From(ctx).Exec(`INSERT INTO water_settings (user_id, created_at, updated_at, goal_oz, display_unit)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = EXCLUDED.updated_at, `+onConflict,
		id.Owner(), now, now, b.GoalOz, b.DisplayUnit).Error
	if err != nil {
		return Settings{}, err
	}
	return GetSettings(ctx)
}

func getSettings(c *gin.Context) {
	s, err := GetSettings(c.Request.Context())
	replySettings(c, s, err)
}

func putSettings(c *gin.Context) { writeSettings(c, SaveSettings) }

func postSettingsImport(c *gin.Context) { writeSettings(c, ImportSettings) }

func writeSettings(c *gin.Context, write func(context.Context, settingsBody) (Settings, error)) {
	var body settingsBody
	if !bind.JSON(c, &body) {
		return
	}
	s, err := write(c.Request.Context(), body)
	replySettings(c, s, err)
}

func replySettings(c *gin.Context, s Settings, err error) {
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": s})
}
