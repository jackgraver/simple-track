package workout

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needView   = auth.Need(sharing.Gym, "view")
	needLog    = auth.Need(sharing.Gym, "log")
	needManage = auth.Need(sharing.Gym, "manage")
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		programs := group.Group("/programs")
		{
			programs.GET("", needView, getAllWorkoutPrograms)
			programs.POST("", needManage, createWorkoutProgram)
			programs.PATCH("/:id", needManage, renameWorkoutProgram)
			programs.POST("/:id/activate", needManage, activateWorkoutProgram)
			programs.POST("/:id/plans", needManage, createWorkoutPlan)
		}
		plans := group.Group("/plans")
		{
			plans.GET("/all", needView, getAllWorkoutPlans)
			plans.PATCH("/:id", needManage, renameWorkoutPlan)
			plans.DELETE("/:id", needManage, deleteWorkoutPlan)
			plans.POST("/:id/restore", needManage, restoreWorkoutPlan)
			plans.POST("/:id/exercises/add", needManage, addExerciseToPlan)
			plans.DELETE("/:id/exercises/remove", needManage, removeExerciseFromPlan)
			plans.PUT("/:id/exercises/reorder", needManage, reorderPlanExercises)
			plans.POST("/:id/assign-day", needManage, assignPlanToDay)
			plans.DELETE("/:id/assign-day", needManage, unassignPlanFromDay)
			plans.POST("/:id/blocks", needManage, createPlanBlock)
			plans.PUT("/:id/blocks/reorder", needManage, reorderPlanBlocks)
			plans.PATCH("/:id/blocks/:blockId", needManage, updatePlanBlock)
			plans.DELETE("/:id/blocks/:blockId", needManage, deletePlanBlock)
			plans.POST("/:id/blocks/:blockId/exercises", needManage, addExerciseToPlanBlock)
			plans.PUT("/:id/blocks/:blockId/exercises/reorder", needManage, reorderPlanBlockExercises)
			plans.DELETE("/:id/blocks/:blockId/exercises/:exerciseId", needManage, removeExerciseFromPlanBlock)
			plans.PATCH("/:id/blocks/:blockId/exercises/:exerciseId", needManage, setPlanExerciseFrequency)
		}
		exercises := group.Group("/exercises")
		{
			exercises.GET("/all", needView, getAllExercises)
			exercises.POST("", needLog, createExercise)
			exercises.PUT("/:id", needLog, updateExercise)
			exercises.PUT("/:id/cues", needLog, updateExerciseCues)
			exercises.PUT("/:id/settings", needLog, saveExerciseSettings)
			exercises.DELETE("/:id", needLog, deleteExercise)
			exercises.POST("/log", needLog, logExercise)
			exercises.POST("/add", needLog, dayOffsetMiddleware, addExerciseToWorkout)
			exercises.DELETE("/remove", needLog, dayOffsetMiddleware, removeExerciseFromWorkout)
			exercises.DELETE("/sets/:id", needLog, deleteLoggedSet)
			exercises.GET("/progression/:id", needView, getExerciseProgression)
		}
		sets := group.Group("/sets")
		{
			sets.POST("", needLog, dayOffsetMiddleware, logSet)
			sets.PATCH("/:id", needLog, updateSet)
			sets.DELETE("/:id", needLog, deleteSet)
		}
		logs := group.Group("/logs", dayOffsetMiddleware)
		{
			logs.GET("/today", needView, getWorkoutToday)
			logs.GET("/month", needView, getWorkoutMonth)
			logs.GET("/previous", needView, getPreviousWorkout)
			logs.GET("/activity", needView, getWorkoutActivity)
			logs.GET("/timing", needView, getWorkoutTimingStats)
			logs.PATCH("/switch-plan", needLog, switchPlan)
			logs.POST("/blocks", needLog, addLogBlock)
			logs.PATCH("/blocks/:blockId", needLog, updateLogBlock)
			logs.DELETE("/blocks/:blockId", needLog, deleteLogBlock)
			logs.PUT("/blocks/:blockId/cardio", needLog, upsertLogBlockCardio)
			logs.PUT("/blocks/:blockId/mobility", needLog, setLogBlockMobility)
			logs.POST("/blocks/:blockId/exercises", needLog, addExerciseToLogBlock)
			logs.DELETE("/blocks/:blockId/exercises/:exerciseId", needLog, removeExerciseFromLogBlock)
		}
	}
}
