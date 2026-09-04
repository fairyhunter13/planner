package agent

import (
	"context"
	"fmt"

	"github.com/fairyhunter13/planner/internal/plan"
)

// Model is the one thing the pipeline needs from an LLM. Two implementations exist: OpenRouter,
// and a deterministic stub that lets the whole pipeline run with no API key and no network.
type Model interface {
	Generate(ctx context.Context, pr plan.Profile) (plan.Plan, error)
	Repair(ctx context.Context, pr plan.Profile, p plan.Plan, vs []plan.Violation) (plan.Plan, error)
}

// Round records one pass of the gate, so the run can be explained afterwards rather than guessed at.
type Round struct {
	N          int
	Violations []plan.Violation
	Err        error
}

type Result struct {
	Plan    plan.Plan
	Rounds  []Round
	Repairs int
}

// Run is the pipeline: generate, then gate, then repair until the gate passes.
//
// The loop is bounded. An unbounded repair loop against a paid model is an unbounded bill, and a
// model that has failed the same gate three times is not converging on the fourth.
func Run(ctx context.Context, m Model, pr plan.Profile, maxRepairs int) (Result, error) {
	var res Result

	p, err := m.Generate(ctx, pr)
	if err != nil {
		return res, fmt.Errorf("generate: %w", err)
	}

	for i := 0; ; i++ {
		vs := plan.Validate(pr, p)
		res.Rounds = append(res.Rounds, Round{N: i, Violations: vs})
		if len(vs) == 0 {
			res.Plan = p
			res.Repairs = i
			return res, nil
		}
		if i >= maxRepairs {
			res.Plan = p
			res.Repairs = i
			return res, fmt.Errorf("plan still breaks %d rule(s) after %d repair round(s):\n%s",
				len(vs), maxRepairs, plan.Describe(vs))
		}
		// The whole violation list goes back, with the whole plan. Sending only the first one
		// makes the model patch locally, and a local patch reliably breaks a different rule.
		repaired, err := m.Repair(ctx, pr, p, vs)
		if err != nil {
			res.Rounds[len(res.Rounds)-1].Err = err
			res.Plan = p
			res.Repairs = i
			return res, fmt.Errorf("repair round %d: %w", i+1, err)
		}
		p = repaired
	}
}
