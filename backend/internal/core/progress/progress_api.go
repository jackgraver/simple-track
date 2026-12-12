package progress

import (
	"be-simpletracker/internal/core/progress/controller"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	controller.RegisterRoutes(group)
}
