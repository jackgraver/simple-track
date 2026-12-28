package steps

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	needsRead, needsWrite := auth.Need(sharing.Tracking, sharing.Read), auth.Need(sharing.Tracking, sharing.Write)
	group.GET("", needsRead, getSteps)
	group.POST("", needsWrite, postSteps)
}

func getSteps(c *gin.Context) {
	limit := query.Limit(c)
	rows, err := ListSteps(c.Request.Context(), limit)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows})
}

type postStepsBody struct {
	Date  string `json:"date"`
	Steps int    `json:"steps"`
}

func postSteps(c *gin.Context) {
	var body postStepsBody
	if !bind.JSON(c, &body) {
		return
	}
	date, err := days.ParseDay(c.Request.Context(), body.Date)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	row, err := UpsertSteps(c.Request.Context(), date, body.Steps)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"log": row})
}
