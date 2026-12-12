package workout

import (
	"be-simpletracker/internal/api/days"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		programs := group.Group("/programs")
		{
			programs.GET("", getAllWorkoutPrograms)
			programs.POST("", createWorkoutProgram)
			programs.PATCH("/:id", renameWorkoutProgram)
			programs.POST("/:id/activate", activateWorkoutProgram)
			programs.POST("/:id/plans", createWorkoutPlan)
		}
		group.GET("/schedule", getSchedule)
		plans := group.Group("/plans")
		{
			plans.GET("/all", getAllWorkoutPlans)
			plans.PATCH("/:id", renameWorkoutPlan)
			plans.PUT("/:id/schedule", setPlanSchedule)
			plans.GET("/:id/sessions", getPlanSessions)
			plans.DELETE("/:id", deleteWorkoutPlan)
			plans.POST("/:id/restore", restoreWorkoutPlan)
			plans.POST("/:id/exercises/add", addExerciseToPlan)
			plans.DELETE("/:id/exercises/remove", removeExerciseFromPlan)
			plans.PUT("/:id/exercises/reorder", reorderPlanExercises)
			plans.POST("/:id/assign-day", assignPlanToDay)
			plans.DELETE("/:id/assign-day", unassignPlanFromDay)
			plans.POST("/:id/blocks", createPlanBlock)
			plans.PUT("/:id/blocks/reorder", reorderPlanBlocks)
			plans.PATCH("/:id/blocks/:blockId", updatePlanBlock)
			plans.DELETE("/:id/blocks/:blockId", deletePlanBlock)
			plans.POST("/:id/blocks/:blockId/exercises", addExerciseToPlanBlock)
			plans.PUT("/:id/blocks/:blockId/exercises/reorder", reorderPlanBlockExercises)
			plans.DELETE("/:id/blocks/:blockId/exercises/:exerciseId", removeExerciseFromPlanBlock)
			plans.PATCH("/:id/blocks/:blockId/exercises/:exerciseId", setPlanExerciseFrequency)
		}
		exercises := group.Group("/exercises")
		{
			exercises.GET("/all", getAllExercises)
			exercises.POST("", createExercise)
			exercises.PUT("/:id", updateExercise)
			exercises.PUT("/:id/cues", updateExerciseCues)
			exercises.PUT("/:id/settings", saveExerciseSettings)
			exercises.DELETE("/:id", deleteExercise)
			exercises.POST("/log", logExercise)
			exercises.POST("/add", dayOffsetMiddleware, addExerciseToWorkout)
			exercises.DELETE("/remove", dayOffsetMiddleware, removeExerciseFromWorkout)
			exercises.DELETE("/sets/:id", deleteLoggedSet)
			exercises.GET("/progression/:id", getExerciseProgression)
		}
		sets := group.Group("/sets")
		{
			sets.POST("", dayOffsetMiddleware, logSet)
			sets.PATCH("/:id", updateSet)
			sets.DELETE("/:id", deleteSet)
		}
		logs := group.Group("/logs", dayOffsetMiddleware)
		{
			logs.GET("/today", getWorkoutToday)
			logs.GET("/month", getWorkoutMonth)
			logs.GET("/previous", getPreviousWorkout)
			logs.GET("/activity", getWorkoutActivity)
			logs.GET("/timing", getWorkoutTimingStats)
			logs.PATCH("/switch-plan", switchPlan)
			logs.POST("/blocks", addLogBlock)
			logs.PATCH("/blocks/:blockId", updateLogBlock)
			logs.DELETE("/blocks/:blockId", deleteLogBlock)
			logs.PUT("/blocks/:blockId/cardio", upsertLogBlockCardio)
			logs.PUT("/blocks/:blockId/mobility", setLogBlockMobility)
			logs.POST("/blocks/:blockId/exercises", addExerciseToLogBlock)
			logs.DELETE("/blocks/:blockId/exercises/:exerciseId", removeExerciseFromLogBlock)
		}
	}
}
