package workout

import (
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

var (
	needRead  = auth.Need(sharing.Gym, sharing.Read)
	needWrite = auth.Need(sharing.Gym, sharing.Write)
	needPlans = auth.Need(sharing.GymPlans, sharing.Write)
)

func Register(group *gin.RouterGroup) {
	dayOffsetMiddleware := days.OffsetMiddleware()
	{
		programs := group.Group("/programs")
		{
			programs.GET("", needRead, getAllWorkoutPrograms)
			programs.POST("", needPlans, createWorkoutProgram)
			programs.PATCH("/:id", needPlans, renameWorkoutProgram)
			programs.POST("/:id/activate", needPlans, activateWorkoutProgram)
			programs.POST("/:id/plans", needPlans, createWorkoutPlan)
		}
		plans := group.Group("/plans")
		{
			plans.GET("/all", needRead, getAllWorkoutPlans)
			plans.PATCH("/:id", needPlans, renameWorkoutPlan)
			plans.DELETE("/:id", needPlans, deleteWorkoutPlan)
			plans.POST("/:id/restore", needPlans, restoreWorkoutPlan)
			plans.POST("/:id/exercises/add", needPlans, addExerciseToPlan)
			plans.DELETE("/:id/exercises/remove", needPlans, removeExerciseFromPlan)
			plans.PUT("/:id/exercises/reorder", needPlans, reorderPlanExercises)
			plans.POST("/:id/assign-day", needPlans, assignPlanToDay)
			plans.DELETE("/:id/assign-day", needPlans, unassignPlanFromDay)
			plans.POST("/:id/blocks", needPlans, createPlanBlock)
			plans.PUT("/:id/blocks/reorder", needPlans, reorderPlanBlocks)
			plans.PATCH("/:id/blocks/:blockId", needPlans, updatePlanBlock)
			plans.DELETE("/:id/blocks/:blockId", needPlans, deletePlanBlock)
			plans.POST("/:id/blocks/:blockId/exercises", needPlans, addExerciseToPlanBlock)
			plans.PUT("/:id/blocks/:blockId/exercises/reorder", needPlans, reorderPlanBlockExercises)
			plans.DELETE("/:id/blocks/:blockId/exercises/:exerciseId", needPlans, removeExerciseFromPlanBlock)
			plans.PATCH("/:id/blocks/:blockId/exercises/:exerciseId", needPlans, setPlanExerciseFrequency)
		}
		exercises := group.Group("/exercises")
		{
			exercises.GET("/all", needRead, getAllExercises)
			exercises.POST("", needWrite, createExercise)
			exercises.PUT("/:id", needWrite, updateExercise)
			exercises.PUT("/:id/cues", needWrite, updateExerciseCues)
			exercises.PUT("/:id/settings", needWrite, saveExerciseSettings)
			exercises.DELETE("/:id", needWrite, deleteExercise)
			exercises.POST("/log", needWrite, logExercise)
			exercises.POST("/add", needWrite, dayOffsetMiddleware, addExerciseToWorkout)
			exercises.DELETE("/remove", needWrite, dayOffsetMiddleware, removeExerciseFromWorkout)
			exercises.DELETE("/sets/:id", needWrite, deleteLoggedSet)
			exercises.GET("/progression/:id", needRead, getExerciseProgression)
		}
		sets := group.Group("/sets")
		{
			sets.POST("", needWrite, dayOffsetMiddleware, logSet)
			sets.PATCH("/:id", needWrite, updateSet)
			sets.DELETE("/:id", needWrite, deleteSet)
		}
		logs := group.Group("/logs", dayOffsetMiddleware)
		{
			logs.GET("/today", needRead, getWorkoutToday)
			logs.GET("/month", needRead, getWorkoutMonth)
			logs.GET("/previous", needRead, getPreviousWorkout)
			logs.GET("/activity", needRead, getWorkoutActivity)
			logs.GET("/timing", needRead, getWorkoutTimingStats)
			logs.PATCH("/switch-plan", needWrite, switchPlan)
			logs.POST("/blocks", needWrite, addLogBlock)
			logs.PATCH("/blocks/:blockId", needWrite, updateLogBlock)
			logs.DELETE("/blocks/:blockId", needWrite, deleteLogBlock)
			logs.PUT("/blocks/:blockId/cardio", needWrite, upsertLogBlockCardio)
			logs.PUT("/blocks/:blockId/mobility", needWrite, setLogBlockMobility)
			logs.POST("/blocks/:blockId/exercises", needWrite, addExerciseToLogBlock)
			logs.DELETE("/blocks/:blockId/exercises/:exerciseId", needWrite, removeExerciseFromLogBlock)
		}
	}
}
