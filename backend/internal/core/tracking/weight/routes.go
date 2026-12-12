package weight

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"

	"github.com/gin-gonic/gin"
)

type handler struct{}

func RegisterWeightRoutes(group *gin.RouterGroup) {
	h := handler{}
	group.GET("", h.getWeights)
	group.POST("", h.postWeight)
	group.POST("/import", h.importWeights)
}

func (h *handler) getWeights(c *gin.Context) {
	limit := query.Limit(c)
	rows, err := ListBodyWeights(c.Request.Context(), limit)
	if err != nil {
		apierr.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows})
}

type postWeightBody struct {
	Date      string  `json:"date"`
	WeightLbs float64 `json:"weight_lbs"`
}

func (h *handler) postWeight(c *gin.Context) {
	var body postWeightBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "invalid body")
		return
	}
	date, err := days.Parse(body.Date)
	if err != nil {
		apierr.BadRequest(c, "invalid date")
		return
	}
	row, err := UpsertBodyWeight(c.Request.Context(), date, body.WeightLbs)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"log": row})
}

type importWeightsBody struct {
	CSV string `json:"csv"`
}

func (h *handler) importWeights(c *gin.Context) {
	var body importWeightsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "invalid body")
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
		apierr.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"created": created, "updated": updated})
}
