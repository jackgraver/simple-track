package workout

import (
	"net/http"
	"strconv"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/workout/models"

	"github.com/gin-gonic/gin"
)

func parseUintParam(c *gin.Context, name, what string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil || id == 0 {
		apierr.BadRequest(c, "Invalid "+what)
		return 0, false
	}
	return uint(id), true
}

func planAndBlock(c *gin.Context) (uint, uint, bool) {
	planID, ok := parsePlanID(c)
	if !ok {
		return 0, 0, false
	}
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	return planID, blockID, ok
}

type createPlanBlockRequest struct {
	Type              models.BlockType          `json:"type"`
	Label             string                    `json:"label"`
	MobilityItems     []string                  `json:"mobility_items"`
	CardioType        string                    `json:"cardio_type"`
	CardioMinutes     int                       `json:"cardio_minutes"`
	Position          *int                      `json:"position"`
	ExerciseIDs       []uint                    `json:"exercise_ids"`
	Frequency         *models.Frequency         `json:"frequency"`
	ExerciseFrequency map[uint]models.Frequency `json:"exercise_frequency"`
}

// CreatePlanBlock handles POST /workout/plans/:id/blocks. Without position the block goes last.
// position and exercise_ids together recreate a deleted block (undo).
func createPlanBlock(c *gin.Context) {
	planID, ok := parsePlanID(c)
	if !ok {
		return
	}
	var req createPlanBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, block, err := CreatePlanBlock(c.Request.Context(), planID, BlockInput{
		Type:              req.Type,
		Label:             req.Label,
		MobilityItems:     req.MobilityItems,
		CardioType:        req.CardioType,
		CardioMinutes:     req.CardioMinutes,
		Position:          req.Position,
		ExerciseIDs:       req.ExerciseIDs,
		Frequency:         req.Frequency,
		ExerciseFrequency: req.ExerciseFrequency,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"plan": plan, "block": block})
}

type updatePlanBlockRequest struct {
	Label         *string           `json:"label"`
	MobilityItems *[]string         `json:"mobility_items"`
	CardioType    *string           `json:"cardio_type"`
	CardioMinutes *int              `json:"cardio_minutes"`
	Frequency     *models.Frequency `json:"frequency"`
}

func updatePlanBlock(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	var req updatePlanBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := UpdatePlanBlock(c.Request.Context(), planID, blockID, BlockPatch{
		Label:         req.Label,
		MobilityItems: req.MobilityItems,
		CardioType:    req.CardioType,
		CardioMinutes: req.CardioMinutes,
		Frequency:     req.Frequency,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

// DeletePlanBlock answers with the plan and the removed block (with its exercises), which the
// client sends back to POST .../blocks to undo.
func deletePlanBlock(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	plan, block, err := DeletePlanBlock(c.Request.Context(), planID, blockID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan, "block": block})
}

type reorderBlocksRequest struct {
	BlockIDs []uint `json:"block_ids" binding:"required"`
}

func reorderPlanBlocks(c *gin.Context) {
	planID, ok := parsePlanID(c)
	if !ok {
		return
	}
	var req reorderBlocksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := ReorderPlanBlocks(c.Request.Context(), planID, req.BlockIDs)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func addExerciseToPlanBlock(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	var req PlanExerciseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := AddExerciseToPlanBlock(c.Request.Context(), planID, blockID, req.ExerciseID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func removeExerciseFromPlanBlock(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	exerciseID, ok := parseUintParam(c, "exerciseId", "exercise ID")
	if !ok {
		return
	}
	plan, err := RemoveExerciseFromPlanBlock(c.Request.Context(), planID, blockID, exerciseID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type setPlanExerciseFrequencyRequest struct {
	Frequency *models.Frequency `json:"frequency" binding:"required"`
}

func setPlanExerciseFrequency(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	exerciseID, ok := parseUintParam(c, "exerciseId", "exercise ID")
	if !ok {
		return
	}
	var req setPlanExerciseFrequencyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := SetPlanExerciseFrequency(c.Request.Context(), planID, blockID, exerciseID, *req.Frequency)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func reorderPlanBlockExercises(c *gin.Context) {
	planID, blockID, ok := planAndBlock(c)
	if !ok {
		return
	}
	var req reorderExercisesBody
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := ReorderPlanBlockExercises(c.Request.Context(), planID, blockID, req.ExerciseIDs)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type addLogBlockRequest struct {
	Type          models.BlockType `json:"type"`
	Label         string           `json:"label"`
	MobilityItems []string         `json:"mobility_items"`
}

// AddLogBlock handles POST /workout/logs/blocks: a block for that day only, the plan is untouched.
func addLogBlock(c *gin.Context) {
	var req addLogBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	block, err := AddLogBlock(c.Request.Context(), days.Offset(c), LogBlockInput{
		Type:          req.Type,
		Label:         req.Label,
		MobilityItems: req.MobilityItems,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"block": block})
}

type updateLogBlockRequest struct {
	Label              *string   `json:"label"`
	Done               *bool     `json:"done"`
	Skipped            *bool     `json:"skipped"`
	SkippedExerciseIDs *[]uint   `json:"skipped_exercise_ids"`
	MobilityItems      *[]string `json:"mobility_items"`
}

func updateLogBlock(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	var req updateLogBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	block, err := UpdateLogBlock(c.Request.Context(), blockID, LogBlockPatch{
		Label:              req.Label,
		Done:               req.Done,
		Skipped:            req.Skipped,
		SkippedExerciseIDs: req.SkippedExerciseIDs,
		MobilityItems:      req.MobilityItems,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"block": block})
}

func deleteLogBlock(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	if err := DeleteLogBlock(c.Request.Context(), blockID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func upsertLogBlockCardio(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	var req upsertCardioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	cardio, err := UpsertLogBlockCardio(c.Request.Context(), blockID, req.Minutes, req.Type, req.Notes)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"cardio": cardio})
}

func setLogBlockMobility(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	var req upsertMobilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	block, err := SetLogBlockMobility(c.Request.Context(), blockID, req.Checked)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"block": block})
}

func addExerciseToLogBlock(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	var req PlanExerciseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	exercise, err := AddExerciseToLogBlock(c.Request.Context(), blockID, req.ExerciseID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

func removeExerciseFromLogBlock(c *gin.Context) {
	blockID, ok := parseUintParam(c, "blockId", "block ID")
	if !ok {
		return
	}
	exerciseID, ok := parseUintParam(c, "exerciseId", "exercise ID")
	if !ok {
		return
	}
	if err := RemoveExerciseFromLogBlock(c.Request.Context(), blockID, exerciseID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

type upsertCardioRequest struct {
	Minutes int    `json:"minutes" binding:"required,gte=0"`
	Type    string `json:"type"`
	Notes   string `json:"notes"`
}

type upsertMobilityRequest struct {
	Checked []string `json:"checked"`
}
