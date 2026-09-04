package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/fairyhunter13/planner/internal/plan"
)

var athlete = plan.Profile{Name: "T", WeeklyHours: 6, CurrentWeeklyMinutes: 210}

func TestStubPipelineConverges(t *testing.T) {
	res, err := Run(context.Background(), Stub{}, athlete, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Repairs != 1 {
		t.Errorf("want 1 repair round, got %d", res.Repairs)
	}
	if vs := plan.Validate(athlete, res.Plan); len(vs) != 0 {
		t.Errorf("the published plan must pass the gate, got:\n%s", plan.Describe(vs))
	}
	if len(res.Rounds) != 2 || len(res.Rounds[0].Violations) == 0 {
		t.Errorf("want a failing round then a passing one, got %d rounds", len(res.Rounds))
	}
}

// never repairs anything, so the loop must stop at the bound rather than spend forever.
type stuck struct{ calls int }

func (s *stuck) Generate(_ context.Context, pr plan.Profile) (plan.Plan, error) {
	return badPlan(pr), nil
}

func (s *stuck) Repair(_ context.Context, pr plan.Profile, _ plan.Plan, _ []plan.Violation) (plan.Plan, error) {
	s.calls++
	return badPlan(pr), nil
}

func TestRepairLoopIsBounded(t *testing.T) {
	m := &stuck{}
	_, err := Run(context.Background(), m, athlete, 2)
	if err == nil {
		t.Fatal("want an error when the gate never passes")
	}
	if m.calls != 2 {
		t.Errorf("want exactly 2 repair calls, got %d", m.calls)
	}
}

type failing struct{}

func (failing) Generate(_ context.Context, _ plan.Profile) (plan.Plan, error) {
	return plan.Plan{}, errors.New("upstream down")
}

func (failing) Repair(_ context.Context, _ plan.Profile, _ plan.Plan, _ []plan.Violation) (plan.Plan, error) {
	return plan.Plan{}, errors.New("upstream down")
}

func TestGenerateErrorSurfaces(t *testing.T) {
	if _, err := Run(context.Background(), failing{}, athlete, 3); err == nil {
		t.Fatal("a generate failure must reach the caller")
	}
}
