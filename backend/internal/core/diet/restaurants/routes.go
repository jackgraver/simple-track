package restaurants

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	group.GET("", list)
	group.POST("", create)
	group.PUT("/want-to-try/order", reorder)
	group.GET("/:id", get)
	group.PATCH("/:id", update)
	group.DELETE("/:id", remove)
	group.POST("/:id/dishes", addDish)
	group.PATCH("/:id/dishes/:dishId", updateDish)
	group.DELETE("/:id/dishes/:dishId", removeDish)
}

func list(c *gin.Context) {
	rows, err := List(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurants": rows})
}

func create(c *gin.Context) {
	var in RestaurantInput
	if !bind.JSON(c, &in) {
		return
	}
	r, err := Create(c.Request.Context(), in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func get(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	r, err := Get(c.Request.Context(), id)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func update(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in RestaurantInput
	if !bind.JSON(c, &in) {
		return
	}
	r, err := Update(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func remove(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := Delete(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type reorderBody struct {
	IDs []uint `json:"ids" binding:"required"`
}

func reorder(c *gin.Context) {
	var body reorderBody
	if !bind.JSON(c, &body) {
		return
	}
	if err := ReorderWantToTry(c.Request.Context(), body.IDs); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func addDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in DishInput
	if !bind.JSON(c, &in) {
		return
	}
	d, r, err := AddDish(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dish": d, "restaurant": r})
}

func updateDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	dishID, ok := bind.ID(c, "dishId")
	if !ok {
		return
	}
	var in DishInput
	if !bind.JSON(c, &in) {
		return
	}
	d, r, err := UpdateDish(c.Request.Context(), id, dishID, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dish": d, "restaurant": r})
}

func removeDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	dishID, ok := bind.ID(c, "dishId")
	if !ok {
		return
	}
	r, err := DeleteDish(c.Request.Context(), id, dishID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}
