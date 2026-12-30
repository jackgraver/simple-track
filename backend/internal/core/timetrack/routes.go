package timetrack

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	group.GET("/categories", listCategories)
	group.POST("/categories", createCategory)
	group.PATCH("/categories/:id", updateCategory)
	group.GET("/blocks", listBlocks)
	group.POST("/blocks", createBlock)
	group.PUT("/blocks/:id", updateBlock)
	group.DELETE("/blocks/:id", deleteBlock)
	group.POST("/blocks/:id/repeat", repeatBlock)
	group.POST("/plan/copy", copyPlan)
	group.POST("/plan/copy/undo", undoCopy)
}

func listCategories(c *gin.Context) {
	rows, err := ListCategories(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"categories": rows})
}

func createCategory(c *gin.Context) {
	var in CategoryInput
	if !bind.JSON(c, &in) {
		return
	}
	row, err := CreateCategory(c.Request.Context(), in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"category": row})
}

func updateCategory(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in CategoryInput
	if !bind.JSON(c, &in) {
		return
	}
	row, err := UpdateCategory(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"category": row})
}

// listBlocks takes the days wanted: ?from=YYYY-MM-DD&to=YYYY-MM-DD, both included.
func listBlocks(c *gin.Context) {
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
	rows, err := ListBlocks(c.Request.Context(), from, to)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"blocks": rows})
}

func createBlock(c *gin.Context) {
	var in BlockInput
	if !bind.JSON(c, &in) {
		return
	}
	row, err := CreateBlock(c.Request.Context(), in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"block": row})
}

func updateBlock(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in BlockInput
	if !bind.JSON(c, &in) {
		return
	}
	row, err := UpdateBlock(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"block": row})
}

func deleteBlock(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := DeleteBlock(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func repeatBlock(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in struct {
		ByDays []int `json:"by_days"`
	}
	if !bind.JSON(c, &in) {
		return
	}
	rows, err := RepeatBlock(c.Request.Context(), id, in.ByDays)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"blocks": rows})
}

func copyPlan(c *gin.Context) {
	var in struct {
		Pairs []CopyPair `json:"pairs"`
	}
	if !bind.JSON(c, &in) {
		return
	}
	res, err := CopyPlan(c.Request.Context(), in.Pairs)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func undoCopy(c *gin.Context) {
	var in struct {
		CreatedIDs []uint `json:"created_ids"`
	}
	if !bind.JSON(c, &in) {
		return
	}
	if err := UndoCopy(c.Request.Context(), in.CreatedIDs); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
