package workout

import (
	"be-simpletracker/internal/core/workout/missed"
	"be-simpletracker/internal/core/workout/profile"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"

	"github.com/gin-gonic/gin"
)

// TrackingModule is the core body metrics under /tracking. Water and grocery (diet) are their
// own modules there.
var TrackingModule = module.Module{Prefix: "/tracking", Feature: features.Core, Register: func(group *gin.RouterGroup) {
	missed.RegisterMissedRoutes(group)
	profile.RegisterProfileRoutes(group.Group("/profile"))
	weight.RegisterWeightRoutes(group.Group("/weight"))
	steps.RegisterStepsRoutes(group.Group("/steps"))
}}
