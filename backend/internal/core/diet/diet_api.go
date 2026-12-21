package diet

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needRead  = auth.Need(sharing.Diet, sharing.Read)
	needWrite = auth.Need(sharing.Diet, sharing.Write)
	needPlans = auth.Need(sharing.DietPlans, sharing.Write)
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		plans := group.Group("/plans")
		{
			plans.GET("/plan/all", needRead, getAllPlans)
			plans.PUT("/plan/:id", needPlans, putPlanMacros)
		}
		logs := group.Group("/logs")
		{
			logs.GET("/today", needRead, dayOffsetMiddleware, getMealPlanToday)
			logs.GET("/days", needRead, getMealPlanDays)
			logs.GET("/week", needRead, getMealPlanWeek)
			logs.GET("/month-planned-summary", needRead, getMonthPlannedSummary)
			logs.GET("/month", needRead, getMealPlanMonth)
			logs.GET("/day/:id", needRead, getMealPlanDay)
			logs.GET("/goals/today", needRead, getGoalsToday)
		}
		foods := group.Group("/foods")
		{
			foods.POST("", needWrite, postFood)
			foods.PUT("/:id", needWrite, putFood)
			foods.DELETE("/:id", needWrite, deleteFood)
		}
		meals := group.Group("/meals")
		{
			meals.GET("/food/all", needRead, getAllFoods)
			meals.POST("/composite-food/new", needPlans, postNewCompositeFood)
			meals.GET("/meal/all", needRead, getAllMeals)
			meals.GET("/saved-meal/all", needRead, getAllSavedMeals)
			meals.GET("/saved-meal/:id", needRead, getSavedMeal)
			meals.POST("/saved-meal/new", needPlans, postNewSavedMeal)
			meals.PUT("/saved-meal/:id", needPlans, putSavedMeal)
			meals.DELETE("/saved-meal/:id", needPlans, deleteSavedMeal)
			meals.GET("/meal/:id", needRead, getMeal)
			meals.POST("/quick-log", needWrite, postQuickLog)
			meals.POST("/meal/new", needWrite, postNewMeal)
			meals.POST("/meal/log-planned", needWrite, postLogPlanned)
			meals.POST("/meal/logedited", needWrite, postLogEdited)
			meals.POST("/meal/editlogged", needWrite, postEditLogged)
			meals.DELETE("/meal/logged", needWrite, deleteLoggedMeal)
			meals.POST("/planned/from-saved", needPlans, postPlannedFromSaved)
			meals.POST("/planned/reorder", needPlans, postPlannedReorder)
			meals.POST("/planned/copy-day", needPlans, postPlannedCopyDay)
			meals.POST("/planned/copy", needPlans, postPlannedCopy)
			meals.POST("/planned/copy/undo", needPlans, postPlannedCopyUndo)
			meals.PUT("/planned/:id", needPlans, putPlannedMeal)
			meals.DELETE("/planned", needPlans, deletePlannedMeal)
			meals.POST("/planned/skip", needWrite, postPlannedSkip)
		}
	}
}
