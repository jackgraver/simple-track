package weight

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	needsRead, needsWrite := auth.Need(sharing.Tracking, sharing.Read), auth.Need(sharing.Tracking, sharing.Write)
	group.GET("", needsRead, getWeights)
	group.POST("", needsWrite, postWeight)
	group.POST("/import", needsWrite, importWeights)
	group.DELETE("/:date", needsWrite, deleteWeight)
}

// getWeights takes the days wanted: ?from=YYYY-MM-DD&to=YYYY-MM-DD, both included. Without them it
// returns the newest logs, for app versions from before the range.
func getWeights(c *gin.Context) {
	if c.Query("from") != "" || c.Query("to") != "" {
		getWeightRange(c)
		return
	}
	limit := query.Limit(c)
	rows, err := ListBodyWeights(c.Request.Context(), limit)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": entriesOf(rows)})
}

func getWeightRange(c *gin.Context) {
	from, err := days.RequireField("from", c.Query("from"))
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	to, err := days.RequireField("to", c.Query("to"))
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	rows, err := ListBodyWeightsBetween(c.Request.Context(), from, to)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	first, err := FirstBodyWeightDay(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	// The newest log of all, which the range may not include: pages start from the current weight.
	newest, err := ListBodyWeights(c.Request.Context(), 1)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	var latest *Entry
	if len(newest) > 0 {
		e := entryOf(newest[0])
		latest = &e
	}
	c.JSON(http.StatusOK, gin.H{"logs": entriesOf(rows), "first": first, "latest": latest})
}

type postWeightBody struct {
	Date      string  `json:"date"`
	WeightLbs float64 `json:"weight_lbs"`
}

func postWeight(c *gin.Context) {
	var body postWeightBody
	if !bind.JSON(c, &body) {
		return
	}
	date, err := days.Require(body.Date)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	row, err := UpsertBodyWeight(c.Request.Context(), date, body.WeightLbs)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"log": entryOf(*row)})
}

func deleteWeight(c *gin.Context) {
	date, err := clock.ParseDay(c.Param("date"))
	if err != nil {
		apierr.BadRequest(c, "date must be YYYY-MM-DD")
		return
	}
	if err := DeleteBodyWeight(c.Request.Context(), date); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type importWeightsBody struct {
	CSV string `json:"csv"`
}

func importWeights(c *gin.Context) {
	var body importWeightsBody
	if !bind.JSON(c, &body) {
		return
	}
	logs, err := ParseRenphoCSV(body.CSV)
	if err != nil {
		// The parser's messages are ours (row numbers, column names), not the database's.
		apierr.BadRequest(c, err.Error())
		return
	}
	created, updated, err := ImportBodyWeights(c.Request.Context(), logs)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"created": created, "updated": updated})
}
