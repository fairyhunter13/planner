package agent

import (
	"context"

	"github.com/fairyhunter13/planner/internal/plan"
)

// Stub is a deterministic Model. It exists so the whole pipeline runs with no API key and no
// network, which is what makes the gate and the repair loop testable.
//
// Generate deliberately returns a plan that breaks three rules, the way a real model does when the
// prompt alone is trusted to hold them. Repair returns a compliant one.
type Stub struct{}

func (Stub) Generate(_ context.Context, pr plan.Profile) (plan.Plan, error) {
	return badPlan(pr), nil
}

func (Stub) Repair(_ context.Context, pr plan.Profile, _ plan.Plan, _ []plan.Violation) (plan.Plan, error) {
	return goodPlan(pr), nil
}

// badPlan ramps far too fast, exceeds the athlete's hours, trains on all seven days and puts two
// hard sessions back to back.
func badPlan(_ plan.Profile) plan.Plan {
	var p plan.Plan
	totals := []int{240, 420, 560, 700}
	for w := 1; w <= plan.Weeks; w++ {
		each := totals[w-1] / 7
		for d := 1; d <= 7; d++ {
			in := "easy"
			if d == 2 || d == 3 {
				in = "hard"
			}
			p.Sessions = append(p.Sessions, plan.Session{
				Week: w, Day: d, Type: "run", Minutes: each, Intensity: in,
				Notes: "steady effort",
			})
		}
	}
	return p
}

// goodPlan holds every rule: a rest Monday, hard sessions on Tuesday and Saturday only, and a
// weekly rise of about 9%.
func goodPlan(pr plan.Profile) plan.Plan {
	start := pr.CurrentWeeklyMinutes
	if start <= 0 {
		start = 180
	}
	budget := int(pr.WeeklyHours * 60)

	var p plan.Plan
	total := start
	for w := 1; w <= plan.Weeks; w++ {
		if w > 1 {
			total += total / 11 // comfortably under the 10% ramp limit
		}
		if budget > 0 && total > budget {
			total = budget
		}
		p.Sessions = append(p.Sessions, week(w, total)...)
	}
	return p
}

func week(w, total int) []plan.Session {
	tue := total * 15 / 100
	wed := total * 20 / 100
	thu := total * 15 / 100
	fri := total * 15 / 100
	sat := total * 20 / 100
	sun := total - tue - wed - thu - fri - sat

	return []plan.Session{
		{Week: w, Day: 1, Type: "rest", Minutes: 0, Intensity: "rest", Notes: "full rest"},
		{Week: w, Day: 2, Type: "run", Minutes: tue, Intensity: "hard", Notes: "intervals"},
		{Week: w, Day: 3, Type: "run", Minutes: wed, Intensity: "easy", Notes: "conversational pace"},
		{Week: w, Day: 4, Type: "gym", Minutes: thu, Intensity: "moderate", Notes: "lower body strength"},
		{Week: w, Day: 5, Type: "run", Minutes: fri, Intensity: "easy", Notes: "conversational pace"},
		{Week: w, Day: 6, Type: "run", Minutes: sat, Intensity: "hard", Notes: "tempo"},
		{Week: w, Day: 7, Type: "run", Minutes: sun, Intensity: "easy", Notes: "long run"},
	}
}
