package weight

import "testing"

func TestImported(t *testing.T) {
	if imported(&BodyWeightLog{WeightLbs: 180}) {
		t.Error("a manual entry counts as imported")
	}
	whr, remarks := 0.9, "after a run"
	for name, l := range map[string]BodyWeightLog{
		"a metric the list leaves out": {WHR: &whr},
		"a text column":                {Remarks: &remarks},
	} {
		if !toResponse(&l).Imported {
			t.Errorf("%s: not marked imported", name)
		}
	}
}
