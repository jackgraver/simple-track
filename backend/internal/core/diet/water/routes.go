package water

import (
	"net/http"
	"strconv"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func Register(group *gin.RouterGroup) {
	needsRead, needsWrite, needsPlans := auth.Need(sharing.Diet, sharing.Read), auth.Need(sharing.Diet, sharing.Write), auth.Need(sharing.DietPlans, sharing.Write)
	group.GET("", needsRead, getWater)
	group.POST("", needsWrite, postWater)
	group.DELETE("/:id", needsWrite, deleteWater)
	group.GET("/settings", needsRead, getSettings)
	group.PUT("/settings", needsPlans, putSettings)
	group.POST("/settings/import", postSettingsImport)
	p := group.Group("/presets")
	{
		p.GET("", needsRead, getPresets)
		p.POST("", needsPlans, postPreset)
		p.PUT("/:id", needsPlans, putPreset)
		p.DELETE("/:id", needsPlans, deletePreset)
	}
}

func getWater(c *gin.Context) {
	dateStr := c.Query("date")
	date, err := days.ParseDay(c.Request.Context(), dateStr)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	rows, err := ListWaterLogsForDate(c.Request.Context(), date)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows})
}

type postWaterBody struct {
	Date     string  `json:"date"`
	AmountOz float64 `json:"amount_oz"`
	PresetID *uint   `json:"preset_id"`
	ClientID string  `json:"client_id"`
}

func postWater(c *gin.Context) {
	var body postWaterBody
	if !bind.JSON(c, &body) {
		return
	}
	date, err := days.ParseDay(c.Request.Context(), body.Date)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	if body.ClientID != "" {
		if _, err := uuid.Parse(body.ClientID); err != nil {
			apierr.BadRequest(c, "invalid client_id")
			return
		}
	}
	row, err := CreateWaterLog(c.Request.Context(), date, body.AmountOz, body.PresetID, body.ClientID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"log": row})
}

func deleteWater(c *gin.Context) {
	// :id is the numeric id or the entry's client_id (an entry added offline can be deleted before
	// the client knows its server id).
	raw := c.Param("id")
	var err error
	if id64, perr := strconv.ParseUint(raw, 10, 32); perr == nil && id64 != 0 {
		err = DeleteWaterLog(c.Request.Context(), uint(id64))
	} else if u, uerr := uuid.Parse(raw); uerr == nil && u != uuid.Nil {
		err = DeleteWaterLogByClientID(c.Request.Context(), u.String())
	} else {
		apierr.BadRequest(c, "invalid id")
		return
	}
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Preset handlers are the reference for owned endpoints: client errors are 400 with their own
// message, a missing or someone else's preset is the same 404, anything else a logged 500 with a
// fixed message (apierr), never the database's text.

func getPresets(c *gin.Context) {
	rows, err := ListDrinkSizePresets(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"presets": rows})
}

type presetBody struct {
	Name     string  `json:"name"`
	AmountOz float64 `json:"amount_oz"`
}

func postPreset(c *gin.Context) {
	var body presetBody
	if !bind.JSON(c, &body) {
		return
	}
	row, err := CreateDrinkSizePreset(c.Request.Context(), body.Name, body.AmountOz)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"preset": row})
}

func putPreset(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body presetBody
	if !bind.JSON(c, &body) {
		return
	}
	row, err := UpdateDrinkSizePreset(c.Request.Context(), id64, body.Name, body.AmountOz)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"preset": row})
}

func deletePreset(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := DeleteDrinkSizePreset(c.Request.Context(), id64); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
