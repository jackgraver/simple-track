package diet

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/query"

	"github.com/gin-gonic/gin"
)

var planQueryPolicy = query.Policy{
	SortableFields: map[string]string{
		"id":             "id",
		"name":           "name",
		"created_at":     "created_at",
		"updated_at":     "updated_at",
		"effective_from": "effective_from",
	},
	FilterableFields: map[string]string{
		"id":             "id",
		"name":           "name",
		"effective_from": "effective_from",
	},
}

type updatePlanMacrosRequest struct {
	Calories float32 `json:"calories"`
	Protein  float32 `json:"protein"`
	Fiber    float32 `json:"fiber"`
	Carbs    float32 `json:"carbs"`
	Fat      float32 `json:"fat"`
}

func getAllPlans(c *gin.Context) {
	ctx := c.Request.Context()
	params, err := query.ParseParams(c, planQueryPolicy)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	result, err := GetAllPlans(ctx, params)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	if result.Pagination != nil {
		c.JSON(http.StatusOK, gin.H{
			"plans": &result.Data,
			"pagination": gin.H{
				"total":      result.Pagination.Total,
				"page":       result.Pagination.Page,
				"pageSize":   result.Pagination.PageSize,
				"totalPages": result.Pagination.TotalPages,
				"hasNext":    result.Pagination.HasNext,
				"hasPrev":    result.Pagination.HasPrev,
			},
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"plans": &result.Data,
	})
}

func putPlanMacros(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var req updatePlanMacrosRequest
	if !bind.JSON(c, &req) {
		return
	}
	if req.Calories < 0 || req.Protein < 0 || req.Fiber < 0 || req.Carbs < 0 || req.Fat < 0 {
		apierr.BadRequest(c, "macro targets must be non-negative")
		return
	}
	plan, err := UpdatePlanMacros(c.Request.Context(), id64, req.Calories, req.Protein, req.Fiber, req.Carbs, req.Fat)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}
