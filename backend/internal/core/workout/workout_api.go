package workout

import (
	"be-simpletracker/internal/core/workout/controller"
	"be-simpletracker/internal/utils"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	dayOffsetMiddleware := utils.DayOffsetMiddleware()

	group := router.Group("/workout", authMiddleware)
	{
		programs := group.Group("/programs")
		{
			programs.GET("", controller.GetAllWorkoutPrograms)
			programs.POST("", controller.CreateWorkoutProgram)
			programs.PATCH("/:id", controller.RenameWorkoutProgram)
			programs.POST("/:id/activate", controller.ActivateWorkoutProgram)
			programs.POST("/:id/plans", controller.CreateWorkoutPlan)
		}
		plans := group.Group("/plans")
		{
			plans.GET("/all", controller.GetAllWorkoutPlans)
			plans.PATCH("/:id", controller.RenameWorkoutPlan)
			plans.DELETE("/:id", controller.DeleteWorkoutPlan)
			plans.POST("/:id/restore", controller.RestoreWorkoutPlan)
			plans.POST("/:id/exercises/add", controller.AddExerciseToPlan)
			plans.DELETE("/:id/exercises/remove", controller.RemoveExerciseFromPlan)
			plans.PUT("/:id/exercises/reorder", controller.ReorderPlanExercises)
			plans.POST("/:id/assign-day", controller.AssignPlanToDay)
			plans.DELETE("/:id/assign-day", controller.UnassignPlanFromDay)
			plans.PUT("/:id/planned-cardio", controller.SetPlannedCardio)
			plans.PUT("/:id/planned-mobility", controller.SetPlannedMobility)
			plans.POST("/:id/blocks", controller.CreatePlanBlock)
			plans.PUT("/:id/blocks/reorder", controller.ReorderPlanBlocks)
			plans.PATCH("/:id/blocks/:blockId", controller.UpdatePlanBlock)
			plans.DELETE("/:id/blocks/:blockId", controller.DeletePlanBlock)
			plans.POST("/:id/blocks/:blockId/exercises", controller.AddExerciseToPlanBlock)
			plans.PUT("/:id/blocks/:blockId/exercises/reorder", controller.ReorderPlanBlockExercises)
			plans.DELETE("/:id/blocks/:blockId/exercises/:exerciseId", controller.RemoveExerciseFromPlanBlock)
		}
		exercises := group.Group("/exercises")
		{
			exercises.GET("/all", controller.GetAllExercises)
			exercises.POST("", controller.CreateExercise)
			exercises.PUT("/:id", controller.UpdateExercise)
			exercises.PUT("/:id/cues", controller.UpdateExerciseCues)
			exercises.PUT("/:id/settings", controller.SaveExerciseSettings)
			exercises.DELETE("/:id", controller.DeleteExercise)
			exercises.POST("/log", controller.LogExercise)
			exercises.POST("/add", dayOffsetMiddleware, controller.AddExerciseToWorkout)
			exercises.DELETE("/remove", dayOffsetMiddleware, controller.RemoveExerciseFromWorkout)
			exercises.DELETE("/sets/:id", controller.DeleteLoggedSet)
			exercises.GET("/progression/:id", controller.GetExerciseProgression)
		}
		sets := group.Group("/sets")
		{
			sets.POST("", dayOffsetMiddleware, controller.LogSet)
			sets.PATCH("/:id", controller.UpdateSet)
			sets.DELETE("/:id", controller.DeleteSet)
		}
		logs := group.Group("/logs", dayOffsetMiddleware)
		{
			logs.GET("/today", controller.GetWorkoutToday)
			logs.GET("/month", controller.GetWorkoutMonth)
			logs.GET("/previous", controller.GetPreviousWorkout)
			logs.GET("/activity", controller.GetWorkoutActivity)
			logs.POST("/cardio", controller.UpsertCardio)
			logs.POST("/mobility/pre", controller.UpsertMobilityPre)
			logs.POST("/mobility/post", controller.UpsertMobilityPost)
			logs.PATCH("/switch-plan", controller.SwitchPlan)
			logs.POST("/blocks", controller.AddLogBlock)
			logs.PATCH("/blocks/:blockId", controller.UpdateLogBlock)
			logs.DELETE("/blocks/:blockId", controller.DeleteLogBlock)
			logs.PUT("/blocks/:blockId/cardio", controller.UpsertLogBlockCardio)
			logs.PUT("/blocks/:blockId/mobility", controller.SetLogBlockMobility)
			logs.POST("/blocks/:blockId/exercises", controller.AddExerciseToLogBlock)
			logs.DELETE("/blocks/:blockId/exercises/:exerciseId", controller.RemoveExerciseFromLogBlock)
		}
	}
}
