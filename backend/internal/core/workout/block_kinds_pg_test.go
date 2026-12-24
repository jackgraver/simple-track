package workout_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"be-simpletracker/internal/core/workout/models"
)

var allBlockTypes = []models.BlockType{models.BlockTypeMobility, models.BlockTypeLifts, models.BlockTypeCardio}

type fields = map[string]any

type request struct {
	method, path string
	body         fields
}

// blockFixture is one block type's own part of the API. The field sets hold only what no other
// type accepts on that endpoint: every other type is tested to refuse each of them.
type blockFixture struct {
	planCreate, planPatch fields
	logCreate, logPatch   fields
	log                   func(blockID uint) request

	configured func(planBlockJSON) bool
	planned    func(logBlockJSON) bool
	logged     func(logBlockJSON) bool
}

func blockFixtures(exerciseID uint) map[models.BlockType]blockFixture {
	items := []string{"Hip circles", "Cat-cow"}
	return map[models.BlockType]blockFixture{
		models.BlockTypeMobility: {
			planCreate: fields{"mobility_items": items},
			planPatch:  fields{"mobility_items": items},
			logCreate:  fields{"mobility_items": items},
			logPatch:   fields{"mobility_items": items},
			log: func(blockID uint) request {
				return request{http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/mobility", blockID), fields{"checked": items[:1]}}
			},
			configured: func(b planBlockJSON) bool { return slices.Equal(b.MobilityItems, items) },
			planned:    func(b logBlockJSON) bool { return slices.Equal(b.MobilityItems, items) },
			logged:     func(b logBlockJSON) bool { return slices.Equal(b.MobilityChecked, items[:1]) },
		},
		models.BlockTypeLifts: {
			planCreate: fields{"exercise_ids": []uint{exerciseID}},
			logPatch:   fields{"skipped_exercise_ids": []uint{exerciseID}},
			log: func(blockID uint) request {
				return request{http.MethodPost, "/workout/sets", fields{
					"client_id": clientID(int(blockID)), "date": today(), "log_block_id": blockID,
					"exercise_id": exerciseID, "reps": 5, "weight": 100,
				}}
			},
			configured: func(b planBlockJSON) bool { return len(b.Exercises) == 1 && b.Exercises[0].ID == exerciseID },
			planned: func(b logBlockJSON) bool {
				return len(b.Exercises) == 1 && b.Exercises[0].Planned != nil && b.Exercises[0].Planned.ID == exerciseID
			},
			logged: func(b logBlockJSON) bool {
				if len(b.Exercises) != 1 || b.Exercises[0].Logged == nil {
					return false
				}
				l := b.Exercises[0].Logged
				return l.ExerciseID == exerciseID && len(l.Sets) == 1 && l.Sets[0].Reps == 5 && l.Sets[0].Weight == 100
			},
		},
		models.BlockTypeCardio: {
			planCreate: fields{"cardio_type": "Bike", "cardio_minutes": 20},
			planPatch:  fields{"cardio_type": "Bike", "cardio_minutes": 20},
			log: func(blockID uint) request {
				return request{http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/cardio", blockID), fields{"type": "Row", "minutes": 18}}
			},
			configured: func(b planBlockJSON) bool {
				return b.CardioType != nil && *b.CardioType == "Bike" && b.CardioMinutes != nil && *b.CardioMinutes == 20
			},
			planned: func(b logBlockJSON) bool {
				return b.PlannedCardio != nil && b.PlannedCardio.Type == "Bike" && b.PlannedCardio.Minutes == 20
			},
			logged: func(b logBlockJSON) bool {
				return b.Cardio != nil && b.Cardio.Type == "Row" && b.Cardio.Minutes == 18
			},
		},
	}
}

func TestBlockKinds(t *testing.T) {
	for _, typ := range allBlockTypes {
		t.Run(string(typ), func(t *testing.T) {
			h, api := workoutAPI(t)
			squat := createExercise(t, api, h.Alice, "Squat", nil)
			fixtures := blockFixtures(squat.ID)
			fx, ok := fixtures[typ]
			if !ok {
				t.Fatalf("block type %q has no fixture: add one to blockFixtures", typ)
			}

			send := func(r request, want int) {
				t.Helper()
				if res := api.Do(h.Alice, r.method, r.path, r.body); res.Code != want {
					t.Fatalf("%s %s %v: status %d, want %d; body %s", r.method, r.path, r.body, res.Code, want, res.Body)
				}
			}
			check := func(what string, ok bool, got any) {
				t.Helper()
				if !ok {
					s, _ := json.Marshal(got)
					t.Fatalf("%s: got %s", what, s)
				}
			}
			ofType := func(own fields) fields {
				body := fields{"type": typ}
				maps.Copy(body, own)
				return body
			}

			plan := todaysPlan(t, api, h.Alice, "Today")
			saved, block := addPlanBlock(t, api, h.Alice, plan.ID, ofType(fx.planCreate))
			check("saved plan block", len(saved.Blocks) == 1 && saved.Blocks[0].Type == string(typ) && fx.configured(saved.Blocks[0]), saved.Blocks)

			view := dayView(t, api, h.Alice)
			check("planned block in the day", len(view) == 1 && view[0].Type == string(typ) && fx.planned(view[0]), view)
			check("nothing logged yet", !fx.logged(view[0]), view)
			send(fx.log(view[0].ID), http.StatusOK)

			send(request{http.MethodPost, "/workout/logs/blocks", ofType(fx.logCreate)}, http.StatusCreated)
			view = dayView(t, api, h.Alice)
			check("planned block after logging", len(view) == 2 && fx.planned(view[0]) && fx.logged(view[0]), view)
			check("log-only block in the day", view[1].Type == string(typ) && view[1].PlanBlockID == nil && !fx.logged(view[1]), view)
			send(fx.log(view[1].ID), http.StatusOK)
			view = dayView(t, api, h.Alice)
			check("log-only block after logging", fx.logged(view[1]), view)

			planBlocks := fmt.Sprintf("/workout/plans/%d/blocks", plan.ID)
			planBlock := fmt.Sprintf("%s/%d", planBlocks, block.ID)
			logBlock := fmt.Sprintf("/workout/logs/blocks/%d", view[1].ID)

			// Its own fields pass, so the 400s below are about the type and not a bad value.
			send(request{http.MethodPatch, planBlock, fx.planPatch}, http.StatusOK)
			send(request{http.MethodPatch, logBlock, fx.logPatch}, http.StatusOK)

			for other, foreign := range fixtures {
				if other == typ {
					continue
				}
				for name, value := range foreign.planCreate {
					send(request{http.MethodPost, planBlocks, ofType(fields{name: value})}, http.StatusBadRequest)
				}
				for name, value := range foreign.planPatch {
					send(request{http.MethodPatch, planBlock, fields{name: value}}, http.StatusBadRequest)
				}
				for name, value := range foreign.logCreate {
					send(request{http.MethodPost, "/workout/logs/blocks", ofType(fields{name: value})}, http.StatusBadRequest)
				}
				for name, value := range foreign.logPatch {
					send(request{http.MethodPatch, logBlock, fields{name: value}}, http.StatusBadRequest)
				}
				send(foreign.log(view[1].ID), http.StatusBadRequest)
			}
			view = dayView(t, api, h.Alice)
			check("day after the refused requests", len(view) == 2 && fx.planned(view[0]) && fx.logged(view[0]) && fx.logged(view[1]), view)
		})
	}
}
