package controller

import (
	"net/http"
	"strconv"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/progress/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/settings", getSettings)
	g.PUT("/settings", putSettings)

	g.PUT("/macro-ranges", putMacroRanges)

	g.GET("/phases", listPhases)
	g.POST("/phases", startPhase)
	g.PATCH("/phases/:id", updatePhase)
	g.POST("/phases/:id/end", endPhase)
	g.DELETE("/phases/:id", deletePhase)

	g.GET("/goals", listGoals)
	g.POST("/goals", createGoal)
	g.PUT("/goals/order", reorderGoals)
	g.PATCH("/goals/:id", updateGoal)
	g.DELETE("/goals/:id", deleteGoal)

	g.GET("/habit-targets", listHabitTargets)
	g.POST("/habit-targets", saveHabitTargets)
	g.DELETE("/habit-targets/:id", deleteHabitTarget)

	g.GET("/weeks/current", getCurrentWeek)
	g.GET("/weeks/:start", getWeek)

	g.POST("/actions", applyAction)
	g.GET("/calorie-preview", previewCalories)
	g.GET("/changes", listChanges)

	g.GET("/week-notes", listWeekNotes)
	g.GET("/week-notes/:start", getWeekNote)
	g.PUT("/week-notes/:start", putWeekNote)
}

func dayParam(c *gin.Context, raw string) (clock.Day, bool) {
	d, err := clock.ParseDay(raw)
	if err != nil {
		apierr.BadRequest(c, "invalid date, want YYYY-MM-DD")
		return clock.Day{}, false
	}
	return d, true
}

func reply(c *gin.Context, key string, v any, err error) {
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{key: v})
}

func getSettings(c *gin.Context) {
	s, err := service.GetSettings(c.Request.Context())
	reply(c, "settings", s, err)
}

func putSettings(c *gin.Context) {
	var body struct {
		WeekStartsOn *int   `json:"week_starts_on"`
		Timezone     string `json:"timezone"`
	}
	if !bind.JSON(c, &body) {
		return
	}
	if body.WeekStartsOn == nil {
		apierr.BadRequest(c, "week_starts_on is required")
		return
	}
	s, err := service.SaveSettings(c.Request.Context(), *body.WeekStartsOn, body.Timezone)
	reply(c, "settings", s, err)
}

func putMacroRanges(c *gin.Context) {
	var body models.MacroRanges
	if !bind.JSON(c, &body) {
		return
	}
	s, err := service.SaveMacroRanges(c.Request.Context(), body)
	reply(c, "settings", s, err)
}

func listPhases(c *gin.Context) {
	rows, err := service.ListPhases(c.Request.Context())
	reply(c, "phases", rows, err)
}

func startPhase(c *gin.Context) {
	var body service.PhaseInput
	if !bind.JSON(c, &body) {
		return
	}
	row, err := service.StartPhase(c.Request.Context(), body)
	reply(c, "phase", row, err)
}

func updatePhase(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	var body service.PhaseInput
	if !ok || !bind.JSON(c, &body) {
		return
	}
	row, err := service.UpdatePhase(c.Request.Context(), id, body)
	reply(c, "phase", row, err)
}

func endPhase(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	var body struct {
		EndedOn *clock.Day `json:"ended_on"`
		Reason  string     `json:"reason"`
	}
	if !ok || !bind.JSON(c, &body) {
		return
	}
	var endedOn clock.Day
	if body.EndedOn != nil {
		endedOn = *body.EndedOn
	}
	row, err := service.EndPhase(c.Request.Context(), id, endedOn, body.Reason)
	reply(c, "phase", row, err)
}

func deletePhase(c *gin.Context) {
	if id, ok := bind.ID(c, "id"); ok {
		reply(c, "ok", true, service.DeletePhase(c.Request.Context(), id))
	}
}

func listGoals(c *gin.Context) {
	rows, err := service.ListLiftGoals(c.Request.Context())
	reply(c, "goals", rows, err)
}

func createGoal(c *gin.Context) {
	var body service.LiftGoalInput
	if !bind.JSON(c, &body) {
		return
	}
	row, err := service.CreateLiftGoal(c.Request.Context(), body)
	reply(c, "goal", row, err)
}

func updateGoal(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	var body service.LiftGoalInput
	if !ok || !bind.JSON(c, &body) {
		return
	}
	row, err := service.UpdateLiftGoal(c.Request.Context(), id, body)
	reply(c, "goal", row, err)
}

func reorderGoals(c *gin.Context) {
	var body struct {
		IDs []uint `json:"ids"`
	}
	if !bind.JSON(c, &body) {
		return
	}
	reply(c, "ok", true, service.ReorderLiftGoals(c.Request.Context(), body.IDs))
}

func deleteGoal(c *gin.Context) {
	if id, ok := bind.ID(c, "id"); ok {
		reply(c, "ok", true, service.DeleteLiftGoal(c.Request.Context(), id))
	}
}

func listHabitTargets(c *gin.Context) {
	rows, err := service.ListHabitTargets(c.Request.Context())
	reply(c, "targets", rows, err)
}

func saveHabitTargets(c *gin.Context) {
	var body service.HabitTargetInput
	if !bind.JSON(c, &body) {
		return
	}
	row, err := service.SaveHabitTargets(c.Request.Context(), body)
	reply(c, "target", row, err)
}

func deleteHabitTarget(c *gin.Context) {
	if id, ok := bind.ID(c, "id"); ok {
		reply(c, "ok", true, service.DeleteHabitTarget(c.Request.Context(), id))
	}
}

func listWeekNotes(c *gin.Context) {
	from, ok := dayParam(c, c.Query("from"))
	if !ok {
		return
	}
	to, ok := dayParam(c, c.Query("to"))
	if !ok {
		return
	}
	rows, err := service.ListWeekNotes(c.Request.Context(), from, to)
	reply(c, "notes", rows, err)
}

func getWeekNote(c *gin.Context) {
	start, ok := dayParam(c, c.Param("start"))
	if !ok {
		return
	}
	row, err := service.GetWeekNote(c.Request.Context(), start)
	reply(c, "note", row, err)
}

func putWeekNote(c *gin.Context) {
	start, ok := dayParam(c, c.Param("start"))
	var body service.WeekNoteInput
	if !ok || !bind.JSON(c, &body) {
		return
	}
	row, err := service.SaveWeekNote(c.Request.Context(), start, body)
	reply(c, "note", row, err)
}

func applyAction(c *gin.Context) {
	var body service.ActionInput
	if !bind.JSON(c, &body) {
		return
	}
	res, err := service.ApplyAction(c.Request.Context(), body)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func previewCalories(c *gin.Context) {
	delta, err := strconv.Atoi(c.Query("delta_kcal"))
	if err != nil {
		apierr.BadRequest(c, "delta_kcal must be a whole number")
		return
	}
	preview, err := service.PreviewCalories(c.Request.Context(), delta)
	reply(c, "preview", preview, err)
}

func listChanges(c *gin.Context) {
	from, ok := dayParam(c, c.Query("from"))
	if !ok {
		return
	}
	to, ok := dayParam(c, c.Query("to"))
	if !ok {
		return
	}
	items, err := service.ListChanges(c.Request.Context(), from, to)
	reply(c, "changes", items, err)
}

func getCurrentWeek(c *gin.Context) {
	week, err := service.GetWeek(c.Request.Context(), nil)
	reply(c, "week", week, err)
}

func getWeek(c *gin.Context) {
	start, ok := dayParam(c, c.Param("start"))
	if !ok {
		return
	}
	week, err := service.GetWeek(c.Request.Context(), &start)
	reply(c, "week", week, err)
}
