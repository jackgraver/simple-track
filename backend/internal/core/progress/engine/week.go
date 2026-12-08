package engine

import "math"

func (c *calc) week() WeekSummary {
	w := WeekSummary{}
	h := c.in.Habits
	if h != nil {
		w.SessionsTarget, w.StepsTarget, w.CardioTarget = h.SessionsPerWeek, h.StepsPerDay, h.CardioMinutesPerWeek
	}
	stepSum := 0
	for _, f := range c.weekDays() {
		w.Sessions += f.Sessions
		w.CardioMinutes += f.CardioMinutes
		if f.Steps != nil {
			stepSum += *f.Steps
			w.StepsDaysLogged++
		}
	}
	if w.StepsDaysLogged > 0 {
		w.StepsAvg = ptr(math.Round(float64(stepSum) / float64(w.StepsDaysLogged)))
	}
	w.Diet = c.diet()
	return w
}

func (c *calc) diet() DietSummary {
	d := DietSummary{Rating: c.in.DietRating}
	var kcal, protein float64
	var proteinDays int
	for _, f := range c.weekDays() {
		d.DaysElapsed++
		if f.KcalTarget != nil {
			d.KcalTarget, d.ProteinTarget = ptrR(*f.KcalTarget, r1), nil
			if f.ProteinTarget != nil {
				d.ProteinTarget = ptrR(*f.ProteinTarget, r1)
			}
		}
		if f.KcalLogged == nil || f.KcalTarget == nil || *f.KcalTarget <= 0 || *f.KcalLogged < CompleteDayFraction**f.KcalTarget {
			continue
		}
		d.CompleteDays++
		kcal += *f.KcalLogged
		if f.ProteinLogged != nil {
			protein += *f.ProteinLogged
			proteinDays++
		}
	}
	if d.CompleteDays > 0 {
		d.KcalAvg = ptrR(kcal/float64(d.CompleteDays), math.Round)
	}
	if proteinDays > 0 {
		d.ProteinAvg = ptrR(protein/float64(proteinDays), math.Round)
	}
	d.Enough = d.CompleteDays >= MinCompleteDays
	return d
}
