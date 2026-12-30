package missed

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	group.GET("", func(c *gin.Context) {
		date, missingWeight, missingSteps, err := GetMissedYesterday(c.Request.Context())
		if err != nil {
			apierr.Respond(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"date":   date,
			"weight": missingWeight,
			"steps":  missingSteps,
		})
	})
}
