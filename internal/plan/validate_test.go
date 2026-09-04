package plan

import "testing"

var athlete = Profile{Name: "T", WeeklyHours: 6, CurrentWeeklyMinutes: 210}

// session builds one session, so a table row stays readable.
func s(week, day, minutes int, intensity string) Session {
	return Session{Week: week, Day: day, Type: "run", Minutes: minutes, Intensity: intensity}
}

// compliant is the shape every rule accepts: a rest Monday, hard on Tuesday and Saturday only,
// and a weekly rise well under the limit.
func compliant() Plan {
	var p Plan
	total := 210
	for w := 1; w <= Weeks; w++ {
		if w > 1 {
			total += total / 11
		}
		per := total / 6
		p.Sessions = append(p.Sessions,
			s(w, 1, 0, "rest"),
			s(w, 2, per, "hard"),
			s(w, 3, per, "easy"),
			s(w, 4, per, "moderate"),
			s(w, 5, per, "easy"),
			s(w, 6, per, "hard"),
			s(w, 7, total-5*per, "easy"),
		)
	}
	return p
}

func rules(vs []Violation) map[string]int {
	out := map[string]int{}
	for _, v := range vs {
		out[v.Rule]++
	}
	return out
}

func TestCompliantPlanPasses(t *testing.T) {
	if vs := Validate(athlete, compliant()); len(vs) != 0 {
		t.Fatalf("want no violations, got:\n%s", Describe(vs))
	}
}

func TestRampCaught(t *testing.T) {
	p := compliant()
	p.Sessions = append(p.Sessions, s(2, 3, 400, "easy"))
	if got := rules(Validate(athlete, p))["ramp"]; got == 0 {
		t.Fatal("a 400 minute addition in week 2 must break the ramp rule")
	}
}

func TestCapacityCaught(t *testing.T) {
	tight := athlete
	tight.WeeklyHours = 2 // 120 minutes, under the 210 the plan starts at
	if got := rules(Validate(tight, compliant()))["capacity"]; got == 0 {
		t.Fatal("a plan over the athlete's hours must break the capacity rule")
	}
}

func TestRestDayCaught(t *testing.T) {
	p := compliant()
	for i := range p.Sessions {
		if p.Sessions[i].Week == 1 && p.Sessions[i].Day == 1 {
			p.Sessions[i].Intensity = "easy"
			p.Sessions[i].Minutes = 30
		}
	}
	if got := rules(Validate(athlete, p))["rest"]; got == 0 {
		t.Fatal("a week that trains on all 7 days must break the rest rule")
	}
}

func TestHardAdjacencyCaught(t *testing.T) {
	p := compliant()
	for i := range p.Sessions {
		if p.Sessions[i].Week == 1 && p.Sessions[i].Day == 3 {
			p.Sessions[i].Intensity = "hard"
		}
	}
	if got := rules(Validate(athlete, p))["hard-adjacency"]; got == 0 {
		t.Fatal("hard on Tuesday and Wednesday must break the adjacency rule")
	}
}

// A hard Sunday followed by a hard Monday is still back to back. The rule must not reset at the
// week boundary.
func TestHardAdjacencyCrossesWeeks(t *testing.T) {
	p := compliant()
	for i := range p.Sessions {
		switch {
		case p.Sessions[i].Week == 1 && p.Sessions[i].Day == 7:
			p.Sessions[i].Intensity = "hard"
		case p.Sessions[i].Week == 2 && p.Sessions[i].Day == 1:
			p.Sessions[i].Intensity = "hard"
			p.Sessions[i].Minutes = 30
		}
	}
	if got := rules(Validate(athlete, p))["hard-adjacency"]; got == 0 {
		t.Fatal("week 1 Sunday and week 2 Monday are consecutive days")
	}
}

func TestMissingWeekCaught(t *testing.T) {
	p := compliant()
	var kept []Session
	for _, sn := range p.Sessions {
		if sn.Week != 3 {
			kept = append(kept, sn)
		}
	}
	p.Sessions = kept
	if got := rules(Validate(athlete, p))["shape"]; got == 0 {
		t.Fatal("a plan missing week 3 must break the shape rule")
	}
}

func TestBadIntensityCaught(t *testing.T) {
	p := compliant()
	p.Sessions[1].Intensity = "brutal"
	if got := rules(Validate(athlete, p))["shape"]; got == 0 {
		t.Fatal("an unknown intensity must break the shape rule")
	}
}

// Validate must return every broken rule, not the first. The repair step depends on it.
func TestValidateReturnsAllViolations(t *testing.T) {
	p := compliant()
	p.Sessions = append(p.Sessions, s(2, 3, 400, "brutal"))
	got := rules(Validate(athlete, p))
	for _, want := range []string{"ramp", "shape"} {
		if got[want] == 0 {
			t.Errorf("want a %s violation alongside the others, got %v", want, got)
		}
	}
}
