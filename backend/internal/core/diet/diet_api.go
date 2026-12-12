package diet

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"

	"github.com/gin-gonic/gin"
)

var Module = module.Module{Prefix: "/diet", Feature: features.Diet, Register: RegisterGroup}

// RegisterGroup adds the diet routes to group (already gated, see module.Mount). Tests mount it
// on the two-user harness's router.
func RegisterGroup(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		plans := group.Group("/plans")
		{
			plans.GET("/plan/all", getAllPlans)
			plans.PUT("/plan/:id", putPlanMacros)
		}
		logs := group.Group("/logs")
		{
			logs.GET("/today", dayOffsetMiddleware, getMealPlanToday)
			logs.GET("/week", getMealPlanWeek)
			logs.GET("/month-planned-summary", getMonthPlannedSummary)
			logs.GET("/month", getMealPlanMonth)
			logs.GET("/day/:id", getMealPlanDay)
			logs.GET("/goals/today", getGoalsToday)
		}
		foods := group.Group("/foods")
		{
			foods.POST("", postFood)
			foods.PUT("/:id", putFood)
			foods.DELETE("/:id", deleteFood)
		}
		meals := group.Group("/meals")
		{
			meals.GET("/food/all", getAllFoods)
			meals.POST("/composite-food/new", postNewCompositeFood)
			meals.GET("/meal/all", getAllMeals)
			meals.GET("/saved-meal/all", getAllSavedMeals)
			meals.GET("/saved-meal/:id", getSavedMeal)
			meals.POST("/saved-meal/new", postNewSavedMeal)
			meals.PUT("/saved-meal/:id", putSavedMeal)
			meals.DELETE("/saved-meal/:id", deleteSavedMeal)
			meals.GET("/meal/:id", getMeal)
			meals.POST("/quick-log", postQuickLog)
			meals.POST("/meal/new", postNewMeal)
			meals.POST("/meal/log-planned", postLogPlanned)
			meals.POST("/meal/logedited", postLogEdited)
			meals.POST("/meal/editlogged", postEditLogged)
			meals.DELETE("/meal/logged", deleteLoggedMeal)
			meals.POST("/planned/from-saved", postPlannedFromSaved)
			meals.POST("/planned/reorder", postPlannedReorder)
			meals.POST("/planned/copy-day", postPlannedCopyDay)
			meals.DELETE("/planned", deletePlannedMeal)
		}
	}
}
