package service

import (
	"context"
	"math"
	"sort"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm/clause"
)

const maxRateLbs = 3

var phaseKinds = map[string]struct{}{"cut": {}, "gain": {}, "maintain": {}}

var strengthGoals = map[string]struct{}{models.StrengthAcceptLoss: {}, models.StrengthHold: {}, models.StrengthProgress: {}}

// PhaseInput is a new phase, or the fields to change on one (nil = keep).
type PhaseInput struct {
	Kind            *string    `json:"kind"`
	StartedOn       *clock.Day `json:"started_on"`
	TargetRateLbs   *float64   `json:"target_rate_lbs"`
	TargetWeightLbs *float64   `json:"target_weight_lbs"`
	ClearTarget     bool       `json:"clear_target_weight"`
	StrengthGoal    *string    `json:"strength_goal"`
	Note            *string    `json:"note"`
	Reason          *string    `json:"reason"`
}

func ListPhases(ctx context.Context) ([]models.Phase, error) {
	var rows []models.Phase
	err := database.From(ctx).Scopes(database.Owned(ctx)).Order("started_on DESC, id DESC").Find(&rows).Error
	return rows, err
}

func getPhase(ctx context.Context, id uint) (*models.Phase, error) {
	var row models.Phase
	if err := database.From(ctx).Scopes(database.Owned(ctx)).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// StartPhase begins a new phase (today unless started_on is given). The active phase, or one that
// ended on or after that day, ends the day before.
func StartPhase(ctx context.Context, in PhaseInput) (*models.Phase, error) {
	if in.Kind == nil || in.TargetRateLbs == nil {
		return nil, apierr.Invalid("kind and target_rate_lbs are required")
	}
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	row := models.Phase{StartedOn: settings.Today()}
	applyPhaseInput(&row, in)
	if err := validatePhase(row); err != nil {
		return nil, err
	}
	phases, err := ListPhases(ctx)
	if err != nil {
		return nil, err
	}
	var trimmed []*models.Phase
	end := row.StartedOn.AddDays(-1)
	for i := range phases {
		p := &phases[i]
		if p.StartedOn.Before(row.StartedOn) && (p.EndedOn == nil || !p.EndedOn.Before(row.StartedOn)) {
			p.EndedOn = &end
			trimmed = append(trimmed, p)
		}
	}
	if err := checkTimeline(append(phases, row)); err != nil {
		return nil, err
	}
	db := database.From(ctx)
	for _, p := range trimmed {
		if err := db.Model(p).Omit(clause.Associations).Update("ended_on", p.EndedOn).Error; err != nil {
			return nil, err
		}
	}
	if err := database.CreateInSavepoint(db, &row); err != nil {
		if database.IsUniqueViolation(err) {
			return nil, conflict("another phase was started at the same time")
		}
		return nil, err
	}
	return &row, nil
}

func UpdatePhase(ctx context.Context, id uint, in PhaseInput) (*models.Phase, error) {
	row, err := getPhase(ctx, id)
	if err != nil {
		return nil, err
	}
	applyPhaseInput(row, in)
	if err := validatePhase(*row); err != nil {
		return nil, err
	}
	if in.StartedOn != nil {
		if err := checkTimelineWith(ctx, *row); err != nil {
			return nil, err
		}
	}
	if err := database.From(ctx).Omit(clause.Associations).Save(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

// EndPhase ends a phase on endedOn (today when zero).
func EndPhase(ctx context.Context, id uint, endedOn clock.Day, reason string) (*models.Phase, error) {
	row, err := getPhase(ctx, id)
	if err != nil {
		return nil, err
	}
	if endedOn.IsZero() {
		settings, err := GetSettings(ctx)
		if err != nil {
			return nil, err
		}
		endedOn = settings.Today()
	}
	row.EndedOn = &endedOn
	row.EndReason = strings.TrimSpace(reason)
	if err := validatePhase(*row); err != nil {
		return nil, err
	}
	if err := checkTimelineWith(ctx, *row); err != nil {
		return nil, err
	}
	if err := database.From(ctx).Omit(clause.Associations).Save(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func DeletePhase(ctx context.Context, id uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Delete(&models.Phase{}, id))
}

func applyPhaseInput(row *models.Phase, in PhaseInput) {
	if in.Kind != nil {
		row.Kind = strings.TrimSpace(*in.Kind)
	}
	if in.StartedOn != nil {
		row.StartedOn = *in.StartedOn
	}
	if in.TargetRateLbs != nil {
		row.TargetRateLbs = *in.TargetRateLbs
	}
	if in.TargetWeightLbs != nil {
		w := *in.TargetWeightLbs
		row.TargetWeightLbs = &w
	}
	if in.ClearTarget {
		row.TargetWeightLbs = nil
	}
	if in.StrengthGoal != nil {
		g := strings.TrimSpace(*in.StrengthGoal)
		row.StrengthGoal = &g
	}
	if in.Note != nil {
		row.Note = strings.TrimSpace(*in.Note)
	}
	if in.Reason != nil {
		row.Reason = strings.TrimSpace(*in.Reason)
	}
}

func validatePhase(p models.Phase) error {
	if _, ok := phaseKinds[p.Kind]; !ok {
		return apierr.Invalid("kind must be cut, gain or maintain")
	}
	r := p.TargetRateLbs
	switch {
	case math.IsNaN(r) || math.Abs(r) > maxRateLbs:
		return apierr.Invalid("target_rate_lbs must be between -3 and 3 lb/week")
	case p.Kind == "cut" && r >= 0:
		return apierr.Invalid("a cut needs a negative target rate")
	case p.Kind == "gain" && r <= 0:
		return apierr.Invalid("a gain needs a positive target rate")
	case p.Kind == "maintain" && r != 0:
		return apierr.Invalid("maintain has a target rate of 0")
	}
	if g := p.StrengthGoal; g != nil {
		if _, ok := strengthGoals[*g]; !ok {
			return apierr.Invalid("strength_goal must be accept_loss, hold or progress")
		}
	}
	if p.TargetWeightLbs != nil && (*p.TargetWeightLbs <= 0 || math.IsNaN(*p.TargetWeightLbs)) {
		return apierr.Invalid("target_weight_lbs must be positive")
	}
	if p.StartedOn.IsZero() {
		return apierr.Invalid("started_on is required")
	}
	if p.EndedOn != nil && p.EndedOn.Before(p.StartedOn) {
		return apierr.Invalid("a phase can't end before it starts")
	}
	return nil
}

func checkTimelineWith(ctx context.Context, changed models.Phase) error {
	phases, err := ListPhases(ctx)
	if err != nil {
		return err
	}
	for i := range phases {
		if phases[i].ID == changed.ID {
			phases[i] = changed
		}
	}
	return checkTimeline(phases)
}

// checkTimeline: phases don't overlap and only the latest may still be running.
func checkTimeline(phases []models.Phase) error {
	sorted := append([]models.Phase(nil), phases...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].StartedOn.Before(sorted[j].StartedOn) })
	for i := 1; i < len(sorted); i++ {
		prev, next := sorted[i-1], sorted[i]
		if !next.StartedOn.After(prev.StartedOn) {
			return apierr.Invalid("two phases can't start on the same day")
		}
		if prev.EndedOn == nil || !prev.EndedOn.Before(next.StartedOn) {
			return apierr.Invalid("phases can't overlap")
		}
	}
	return nil
}
