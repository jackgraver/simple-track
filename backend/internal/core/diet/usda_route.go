package diet

import (
	"errors"
	"net/http"

	"be-simpletracker/internal/core/diet/usda"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/upstream"

	"github.com/gin-gonic/gin"
)

// searchUSDAFoods returns generic foods from USDA FoodData Central, macros per 100 g: ?q=chicken.
// Nothing is saved; POST /diet/foods adds a picked one.
func searchUSDAFoods(service *usda.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		foods, err := service.Search(c.Request.Context(), c.Query("q"))
		if err != nil {
			status, msg := http.StatusBadGateway, "Food search is unavailable"
			if errors.Is(err, upstream.ErrNotConfigured) {
				status, msg = http.StatusServiceUnavailable, "Food search is not configured"
			}
			logx.From(c).Error("usda food search failed", "event", "diet.usda_search_failed", "status", status, "detail", upstream.Detail(err))
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"foods": foods})
	}
}
