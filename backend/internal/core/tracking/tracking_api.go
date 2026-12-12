package tracking

import (
	"be-simpletracker/internal/core/tracking/missed"
	"be-simpletracker/internal/core/tracking/profile"
	"be-simpletracker/internal/core/tracking/steps"
	"be-simpletracker/internal/core/tracking/weight"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"

	"github.com/gin-gonic/gin"
)

// Module is the core tracking routes. Water (diet) and grocery are their own modules under
// /tracking: water.Module, grocery.Module.
var Module = module.Module{Prefix: "/tracking", Feature: features.Core, Register: func(group *gin.RouterGroup) {
	missed.RegisterMissedRoutes(group)
	profile.RegisterProfileRoutes(group.Group("/profile"))
	weight.RegisterWeightRoutes(group.Group("/weight"))
	steps.RegisterStepsRoutes(group.Group("/steps"))
}}
