package diet

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needView   = auth.Need(sharing.Diet, "view")
	needLog    = auth.Need(sharing.Diet, "log")
	needManage = auth.Need(sharing.Diet, "manage")
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		plans := group.Group("/plans")
		{
			plans.GET("/plan/all", needView, getAllPlans)
			plans.PUT("/plan/:id", needManage, putPlanMacros)
		}
		logs := group.Group("/logs")
		{
			logs.GET("/today", needView, dayOffsetMiddleware, getMealPlanToday)
			logs.GET("/days", needView, getMealPlanDays)
			logs.GET("/week", needView, getMealPlanWeek)
			logs.GET("/month-planned-summary", needView, getMonthPlannedSummary)
			logs.GET("/month", needView, getMealPlanMonth)
			logs.GET("/day/:id", needView, getMealPlanDay)
			logs.GET("/goals/today", needView, getGoalsToday)
		}
		foods := group.Group("/foods")
		{
			foods.POST("", needLog, postFood)
			foods.PUT("/:id", needLog, putFood)
			foods.DELETE("/:id", needLog, deleteFood)
		}
		meals := group.Group("/meals")
		{
			meals.GET("/food/all", needView, getAllFoods)
			meals.POST("/composite-food/new", needManage, postNewCompositeFood)
			meals.GET("/meal/all", needView, getAllMeals)
			meals.GET("/saved-meal/all", needView, getAllSavedMeals)
			meals.GET("/saved-meal/:id", needView, getSavedMeal)
			meals.POST("/saved-meal/new", needManage, postNewSavedMeal)
			meals.PUT("/saved-meal/:id", needManage, putSavedMeal)
			meals.DELETE("/saved-meal/:id", needManage, deleteSavedMeal)
			meals.GET("/meal/:id", needView, getMeal)
			meals.POST("/quick-log", needLog, postQuickLog)
			meals.POST("/meal/new", needLog, postNewMeal)
			meals.POST("/meal/log-planned", needLog, postLogPlanned)
			meals.POST("/meal/logedited", needLog, postLogEdited)
			meals.POST("/meal/editlogged", needLog, postEditLogged)
			meals.DELETE("/meal/logged", needLog, deleteLoggedMeal)
			meals.POST("/planned/from-saved", needManage, postPlannedFromSaved)
			meals.POST("/planned/reorder", needManage, postPlannedReorder)
			meals.POST("/planned/copy-day", needManage, postPlannedCopyDay)
			meals.POST("/planned/copy", needManage, postPlannedCopy)
			meals.POST("/planned/copy/undo", needManage, postPlannedCopyUndo)
			meals.PUT("/planned/:id", needManage, putPlannedMeal)
			meals.DELETE("/planned", needManage, deletePlannedMeal)
			meals.POST("/planned/skip", needLog, postPlannedSkip)
		}
	}
}
