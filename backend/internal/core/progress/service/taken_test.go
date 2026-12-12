package service

import (
	"testing"

	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/core/progress/models"
)

func TestMarkTaken(t *testing.T) {
	s := engine.Summary{Signals: []engine.Signal{{
		Kind:     "steps_below",
		Evidence: []string{"6,000/day vs 10,000"},
		Actions:  []engine.Action{{Kind: "steps_target"}, {Kind: "calories"}},
	}}}
	markTaken(&s, []models.Action{{Kind: "steps_target", Summary: "Steps target 10,000 → 6,000/day"}})
	sig := s.Signals[0]
	if len(sig.Actions) != 1 || sig.Actions[0].Kind != "calories" {
		t.Fatalf("actions: %+v", sig.Actions)
	}
	if sig.Evidence[len(sig.Evidence)-1] != "Done: Steps target 10,000 → 6,000/day" {
		t.Fatalf("evidence: %v", sig.Evidence)
	}
}
