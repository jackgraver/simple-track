package diet

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/ratelimit"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/diet/usda"
	"be-simpletracker/internal/e2e/onreset"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needsRead  = auth.Need(sharing.Diet, sharing.Read)
	needsWrite = auth.Need(sharing.Diet, sharing.Write)
	needsPlans = auth.Need(sharing.DietPlans, sharing.Write)
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	usdaFoods := usda.NewService(usda.DefaultURL, env.OptionalString("USDA_API_KEY"))
	onreset.Do(usdaFoods.Reset)
	{
		plans := group.Group("/plans")
		{
			plans.GET("/plan/all", needsRead, getAllPlans)
			plans.PUT("/plan/:id", needsPlans, putPlanMacros)
		}
		logs := group.Group("/logs")
		{
			logs.GET("/today", needsRead, dayOffsetMiddleware, getMealPlanToday)
			logs.GET("/days", needsRead, getMealPlanDays)
			logs.GET("/week", needsRead, getMealPlanWeek)
			logs.GET("/month-planned-summary", needsRead, getMonthPlannedSummary)
			logs.GET("/month", needsRead, getMealPlanMonth)
			logs.GET("/day/:id", needsRead, getMealPlanDay)
			logs.GET("/goals/today", needsRead, getGoalsToday)
		}
		foods := group.Group("/foods")
		{
			foods.POST("", needsWrite, postFood)
			foods.PUT("/:id", needsWrite, putFood)
			foods.DELETE("/:id", needsWrite, deleteFood)
			foods.GET("/usda", ratelimit.PerUser(1, 10), searchUSDAFoods(usdaFoods))
		}
		meals := group.Group("/meals")
		{
			meals.GET("/food/all", needsRead, getAllFoods)
			meals.POST("/composite-food/new", needsPlans, postNewCompositeFood)
			meals.GET("/meal/all", needsRead, getAllMeals)
			meals.GET("/saved-meal/all", needsRead, getAllSavedMeals)
			meals.GET("/saved-meal/:id", needsRead, getSavedMeal)
			meals.POST("/saved-meal/new", needsPlans, postNewSavedMeal)
			meals.PUT("/saved-meal/:id", needsPlans, putSavedMeal)
			meals.DELETE("/saved-meal/:id", needsPlans, deleteSavedMeal)
			meals.GET("/meal/:id", needsRead, getMeal)
			meals.POST("/quick-log", needsWrite, postQuickLog)
			meals.POST("/meal/new", needsWrite, postNewMeal)
			meals.POST("/meal/log-planned", needsWrite, postLogPlanned)
			meals.POST("/meal/logedited", needsWrite, postLogEdited)
			meals.POST("/meal/editlogged", needsWrite, postEditLogged)
			meals.DELETE("/meal/logged", needsWrite, deleteLoggedMeal)
			meals.POST("/planned/from-saved", needsPlans, postPlannedFromSaved)
			meals.POST("/planned/reorder", needsPlans, postPlannedReorder)
			meals.POST("/planned/copy-day", needsPlans, postPlannedCopyDay)
			meals.POST("/planned/copy", needsPlans, postPlannedCopy)
			meals.POST("/planned/copy/undo", needsPlans, postPlannedCopyUndo)
			meals.PUT("/planned/:id", needsPlans, putPlannedMeal)
			meals.DELETE("/planned", needsPlans, deletePlannedMeal)
			meals.POST("/planned/skip", needsWrite, postPlannedSkip)
		}
	}
}
