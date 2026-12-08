package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"be-simpletracker/internal/clock"
	dietm "be-simpletracker/internal/core/diet/models"
	diet "be-simpletracker/internal/core/diet/services"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"
)

const (
	SourceAction = "action"
	SourcePhase  = "phase"
	SourceDiet   = "diet"
	SourceHabits = "habits"

	KindPhaseStart  = "phase_start"
	KindPhaseEnd    = "phase_end"
	KindDietTarget  = "diet_target"
	KindHabitTarget = "habit_target"

	maxChangesDays = 3660
)

// ChangeItem is one entry of the change log: something that changed on Date.
type ChangeItem struct {
	Date   models.Day `json:"date"`
	Kind   string     `json:"kind"`
	Text   string     `json:"text"`
	Reason string     `json:"reason"`
	Source string     `json:"source"`
	at     time.Time
}

// ListChanges merges quick actions, phase starts and ends, and diet and habit target versions
// dated within [from, to], newest first. A target version or phase created by an action appears
// once, as the action.
func ListChanges(ctx context.Context, from, to models.Day) ([]ChangeItem, error) {
	if to.Before(from) {
		return nil, common.Invalid("to is before from")
	}
	if to.Time().Sub(from.Time()) > maxChangesDays*24*time.Hour {
		return nil, common.Invalid("range is too long")
	}
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	loc := settings.Location()

	lo := time.Date(from.Time().Year(), from.Time().Month(), from.Time().Day(), 0, 0, 0, 0, loc)
	hi := time.Date(to.Time().Year(), to.Time().Month(), to.Time().Day()+1, 0, 0, 0, 0, loc)
	var actions []models.Action
	err = database.From(ctx).Scopes(database.Owned(ctx)).
		Where("created_at >= ? AND created_at < ?", lo, hi).Order("created_at, id").Find(&actions).Error
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	var items []ChangeItem
	for _, a := range actions {
		item := actionChange(settings, a)
		item.at = a.CreatedAt
		items = append(items, item)
		taken[claimKey(a.Kind, item.Date)] = true
	}

	inRange := func(d models.Day) bool { return !d.Before(from) && !d.After(to) }
	add := func(it ChangeItem, claim string) {
		if inRange(it.Date) && !taken[claimKey(claim, it.Date)] {
			it.at = it.Date.Time()
			items = append(items, it)
		}
	}

	phases, err := ListPhases(ctx)
	if err != nil {
		return nil, err
	}
	starts := map[models.Day]bool{}
	for _, p := range phases {
		starts[p.StartedOn] = true
	}
	for _, p := range phases {
		add(ChangeItem{Date: p.StartedOn, Kind: KindPhaseStart, Text: phaseStartText(p.Kind, p.TargetRateLbs), Reason: p.Reason, Source: SourcePhase}, ActionStartPhase)
		if p.EndedOn == nil || (p.EndReason == "" && starts[p.EndedOn.AddDays(1)]) {
			continue
		}
		add(ChangeItem{Date: *p.EndedOn, Kind: KindPhaseEnd, Text: "Ended " + p.Kind, Reason: p.EndReason, Source: SourcePhase}, ActionEndPhase)
	}

	plans, err := diet.PlanVersions(ctx)
	if err != nil {
		return nil, err
	}
	for i := 1; i < len(plans); i++ {
		text := dietDiff(plans[i-1], plans[i])
		if text == "" {
			continue
		}
		if plans[i].EffectiveFrom == nil {
			continue
		}
		day := models.DayOf(plans[i].EffectiveFrom.In(clock.Now().Location()))
		add(ChangeItem{Date: day, Kind: KindDietTarget, Text: text, Reason: plans[i].Reason, Source: SourceDiet}, ActionCalories)
	}

	targets, err := ListHabitTargets(ctx)
	if err != nil {
		return nil, err
	}
	for i := len(targets) - 1; i >= 0; i-- {
		var prev models.HabitTarget
		if i+1 < len(targets) {
			prev = targets[i+1]
		}
		cur := targets[i]
		for _, c := range habitDiff(prev, cur) {
			add(ChangeItem{Date: cur.EffectiveFrom, Kind: KindHabitTarget, Text: c.text, Reason: cur.Reason, Source: SourceHabits}, c.claim)
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Date != items[j].Date {
			return items[i].Date.After(items[j].Date)
		}
		return items[i].at.After(items[j].at)
	})
	if items == nil {
		items = []ChangeItem{}
	}
	return items, nil
}

func claimKey(kind string, day models.Day) string { return kind + "|" + day.String() }

func dietDiff(prev, cur dietm.Plan) string {
	var parts []string
	for _, f := range []struct {
		label    string
		old, new float32
		unit     string
	}{
		{"Calories", prev.Calories, cur.Calories, ""},
		{"Protein", prev.Protein, cur.Protein, "g"},
		{"Carbs", prev.Carbs, cur.Carbs, "g"},
		{"Fat", prev.Fat, cur.Fat, "g"},
		{"Fiber", prev.Fiber, cur.Fiber, "g"},
	} {
		if f.old != f.new {
			parts = append(parts, f.label+" "+fmtNum(float64(f.old))+" → "+fmtNum(float64(f.new))+f.unit)
		}
	}
	return strings.Join(parts, ", ")
}

type habitChange struct{ claim, text string }

func habitDiff(prev, cur models.HabitTarget) []habitChange {
	var out []habitChange
	for _, f := range []struct {
		claim, label, unit string
		old, new           *int
	}{
		{ActionSteps, "Steps target", "/day", prev.StepsPerDay, cur.StepsPerDay},
		{ActionCardio, "Cardio target", " min/week", prev.CardioMinutesPerWeek, cur.CardioMinutesPerWeek},
		{"", "Sessions target", "/week", prev.SessionsPerWeek, cur.SessionsPerWeek},
	} {
		switch {
		case f.new == nil && f.old != nil:
			out = append(out, habitChange{f.claim, f.label + " removed"})
		case f.new != nil && (f.old == nil || *f.old != *f.new):
			out = append(out, habitChange{f.claim, f.label + " " + fmtTarget(f.old, f.unit, *f.new)})
		}
	}
	return out
}
