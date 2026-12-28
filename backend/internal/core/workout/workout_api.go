package workout

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needsRead  = auth.Need(sharing.Gym, sharing.Read)
	needsWrite = auth.Need(sharing.Gym, sharing.Write)
	needsPlans = auth.Need(sharing.GymPlans, sharing.Write)
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		programs := group.Group("/programs")
		{
			programs.GET("", needsRead, getAllWorkoutPrograms)
			programs.POST("", needsPlans, createWorkoutProgram)
			programs.PATCH("/:id", needsPlans, renameWorkoutProgram)
			programs.POST("/:id/activate", needsPlans, activateWorkoutProgram)
			programs.POST("/:id/plans", needsPlans, createWorkoutPlan)
		}
		group.GET("/schedule", needsRead, getSchedule)
		plans := group.Group("/plans")
		{
			plans.GET("/all", needsRead, getAllWorkoutPlans)
			plans.PATCH("/:id", needsPlans, renameWorkoutPlan)
			plans.PUT("/:id/schedule", needsPlans, setPlanSchedule)
			plans.GET("/:id/sessions", needsRead, getPlanSessions)
			plans.DELETE("/:id", needsPlans, deleteWorkoutPlan)
			plans.POST("/:id/restore", needsPlans, restoreWorkoutPlan)
			plans.POST("/:id/exercises/add", needsPlans, addExerciseToPlan)
			plans.DELETE("/:id/exercises/remove", needsPlans, removeExerciseFromPlan)
			plans.PUT("/:id/exercises/reorder", needsPlans, reorderPlanExercises)
			plans.POST("/:id/assign-day", needsPlans, assignPlanToDay)
			plans.DELETE("/:id/assign-day", needsPlans, unassignPlanFromDay)
			plans.POST("/:id/blocks", needsPlans, createPlanBlock)
			plans.PUT("/:id/blocks/reorder", needsPlans, reorderPlanBlocks)
			plans.PATCH("/:id/blocks/:blockId", needsPlans, updatePlanBlock)
			plans.DELETE("/:id/blocks/:blockId", needsPlans, deletePlanBlock)
			plans.POST("/:id/blocks/:blockId/exercises", needsPlans, addExerciseToPlanBlock)
			plans.PUT("/:id/blocks/:blockId/exercises/reorder", needsPlans, reorderPlanBlockExercises)
			plans.DELETE("/:id/blocks/:blockId/exercises/:exerciseId", needsPlans, removeExerciseFromPlanBlock)
			plans.PATCH("/:id/blocks/:blockId/exercises/:exerciseId", needsPlans, setPlanExerciseFrequency)
		}
		exercises := group.Group("/exercises")
		{
			exercises.GET("/all", needsRead, getAllExercises)
			exercises.POST("", needsWrite, createExercise)
			exercises.PUT("/:id", needsWrite, updateExercise)
			exercises.PUT("/:id/cues", needsWrite, updateExerciseCues)
			exercises.PUT("/:id/settings", needsWrite, saveExerciseSettings)
			exercises.DELETE("/:id", needsWrite, deleteExercise)
			exercises.POST("/log", needsWrite, logExercise)
			exercises.POST("/add", needsWrite, dayOffsetMiddleware, addExerciseToWorkout)
			exercises.DELETE("/remove", needsWrite, dayOffsetMiddleware, removeExerciseFromWorkout)
			exercises.DELETE("/sets/:id", needsWrite, deleteLoggedSet)
			exercises.GET("/progression/:id", needsRead, getExerciseProgression)
		}
		sets := group.Group("/sets")
		{
			sets.POST("", needsWrite, dayOffsetMiddleware, logSet)
			sets.PATCH("/:id", needsWrite, updateSet)
			sets.DELETE("/:id", needsWrite, deleteSet)
		}
		logs := group.Group("/logs", dayOffsetMiddleware)
		{
			logs.GET("/today", needsRead, getWorkoutToday)
			logs.GET("/month", needsRead, getWorkoutMonth)
			logs.GET("/previous", needsRead, getPreviousWorkout)
			logs.GET("/activity", needsRead, getWorkoutActivity)
			logs.GET("/timing", needsRead, getWorkoutTimingStats)
			logs.PATCH("/switch-plan", needsWrite, switchPlan)
			logs.POST("/blocks", needsWrite, addLogBlock)
			logs.PATCH("/blocks/:blockId", needsWrite, updateLogBlock)
			logs.DELETE("/blocks/:blockId", needsWrite, deleteLogBlock)
			logs.PUT("/blocks/:blockId/cardio", needsWrite, upsertLogBlockCardio)
			logs.PUT("/blocks/:blockId/mobility", needsWrite, setLogBlockMobility)
			logs.POST("/blocks/:blockId/exercises", needsWrite, addExerciseToLogBlock)
			logs.DELETE("/blocks/:blockId/exercises/:exerciseId", needsWrite, removeExerciseFromLogBlock)
		}
	}
}
