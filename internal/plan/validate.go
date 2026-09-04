package plan

import (
	"fmt"
	"sort"
	"strings"
)

// RampLimit is the largest week-over-week rise in total minutes.
const RampLimit = 1.10

var intensities = map[string]bool{"easy": true, "moderate": true, "hard": true, "rest": true}

// Validate returns every rule the plan breaks. An empty result means the plan is publishable.
// The whole list is returned, never the first failure, because the repair step needs all of it
// at once: fixing one rule in isolation reliably breaks another.
func Validate(pr Profile, p Plan) []Violation {
	var vs []Violation
	vs = append(vs, checkShape(p)...)
	vs = append(vs, checkRamp(pr, p)...)
	vs = append(vs, checkCapacity(pr, p)...)
	vs = append(vs, checkRestDay(p)...)
	vs = append(vs, checkHardAdjacency(p)...)
	return vs
}

func checkShape(p Plan) []Violation {
	var vs []Violation
	seen := map[int]bool{}
	for i, s := range p.Sessions {
		switch {
		case s.Week < 1 || s.Week > Weeks:
			vs = append(vs, Violation{"shape", s.Week,
				fmt.Sprintf("session %d has week %d, outside 1..%d", i, s.Week, Weeks)})
			continue
		case s.Day < 1 || s.Day > 7:
			vs = append(vs, Violation{"shape", s.Week,
				fmt.Sprintf("session %d has day %d, outside 1..7", i, s.Day)})
		case s.Minutes < 0:
			vs = append(vs, Violation{"shape", s.Week,
				fmt.Sprintf("session %d has negative minutes", i)})
		}
		if !intensities[strings.ToLower(s.Intensity)] {
			vs = append(vs, Violation{"shape", s.Week,
				fmt.Sprintf("session %d has intensity %q, want easy, moderate, hard or rest",
					i, s.Intensity)})
		}
		seen[s.Week] = true
	}
	for w := 1; w <= Weeks; w++ {
		if !seen[w] {
			vs = append(vs, Violation{"shape", w, fmt.Sprintf("week %d has no sessions", w)})
		}
	}
	return vs
}

func checkRamp(pr Profile, p Plan) []Violation {
	var vs []Violation
	mins := p.WeeklyMinutes()
	prev := pr.CurrentWeeklyMinutes
	for w := 1; w <= Weeks; w++ {
		if prev > 0 {
			if limit := int(float64(prev) * RampLimit); mins[w] > limit {
				vs = append(vs, Violation{"ramp", w, fmt.Sprintf(
					"week %d totals %d minutes against %d the week before, over the %d minute limit",
					w, mins[w], prev, limit)})
			}
		}
		prev = mins[w]
	}
	return vs
}

func checkCapacity(pr Profile, p Plan) []Violation {
	var vs []Violation
	budget := int(pr.WeeklyHours * 60)
	if budget <= 0 {
		return nil
	}
	mins := p.WeeklyMinutes()
	for w := 1; w <= Weeks; w++ {
		if mins[w] > budget {
			vs = append(vs, Violation{"capacity", w, fmt.Sprintf(
				"week %d totals %d minutes, over the %d minutes the athlete has",
				w, mins[w], budget)})
		}
	}
	return vs
}

func checkRestDay(p Plan) []Violation {
	var vs []Violation
	worked := map[int]map[int]bool{}
	for w := 1; w <= Weeks; w++ {
		worked[w] = map[int]bool{}
	}
	for _, s := range p.Sessions {
		if s.Week < 1 || s.Week > Weeks || s.Day < 1 || s.Day > 7 {
			continue
		}
		if strings.ToLower(s.Intensity) != "rest" && s.Minutes > 0 {
			worked[s.Week][s.Day] = true
		}
	}
	for w := 1; w <= Weeks; w++ {
		if len(worked[w]) >= 7 {
			vs = append(vs, Violation{"rest", w,
				fmt.Sprintf("week %d has a session on all 7 days, needs at least one full rest day", w)})
		}
	}
	return vs
}

func checkHardAdjacency(p Plan) []Violation {
	var hard []int
	seen := map[int]bool{}
	for _, s := range p.Sessions {
		if strings.ToLower(s.Intensity) != "hard" {
			continue
		}
		if s.Week < 1 || s.Week > Weeks || s.Day < 1 || s.Day > 7 {
			continue
		}
		abs := (s.Week-1)*7 + s.Day
		if !seen[abs] {
			seen[abs] = true
			hard = append(hard, abs)
		}
	}
	sort.Ints(hard)
	var vs []Violation
	for i := 1; i < len(hard); i++ {
		if hard[i]-hard[i-1] != 1 {
			continue
		}
		w, d := absToWeekDay(hard[i-1])
		w2, d2 := absToWeekDay(hard[i])
		vs = append(vs, Violation{"hard-adjacency", w, fmt.Sprintf(
			"hard sessions on week %d day %d and week %d day %d are back to back",
			w, d, w2, d2)})
	}
	return vs
}

func absToWeekDay(abs int) (week, day int) {
	return (abs-1)/7 + 1, (abs-1)%7 + 1
}

// Describe renders violations for a repair prompt and for the terminal.
func Describe(vs []Violation) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "- [%s] %s\n", v.Rule, v.Message)
	}
	return b.String()
}
