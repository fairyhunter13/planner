package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fairyhunter13/planner/internal/agent"
	"github.com/fairyhunter13/planner/internal/plan"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "planner:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		profilePath = flag.String("profile", "profile.json", "athlete profile to plan for")
		out         = flag.String("out", "docs/index.html", "page to write")
		model       = flag.String("model", "anthropic/claude-sonnet-4.5", "OpenRouter model id")
		maxRepairs  = flag.Int("max-repairs", 3, "repair rounds before the run gives up")
		stub        = flag.Bool("stub", false, "use the offline stub model, no API key needed")
	)
	flag.Parse()

	raw, err := os.ReadFile(*profilePath)
	if err != nil {
		return err
	}
	var pr plan.Profile
	if err := json.Unmarshal(raw, &pr); err != nil {
		return fmt.Errorf("read %s: %w", *profilePath, err)
	}

	var m agent.Model = agent.Stub{}
	if !*stub {
		or, err := agent.NewOpenRouter(*model)
		if err != nil {
			return err
		}
		m = or
	}

	res, runErr := agent.Run(context.Background(), m, pr, *maxRepairs)
	report(res)
	if runErr != nil {
		return runErr
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := plan.Render(f, pr, res.Plan, res.Repairs); err != nil {
		return err
	}

	fmt.Printf("\nwrote %s after %d repair round(s)\n", *out, res.Repairs)
	return nil
}

func report(res agent.Result) {
	for _, r := range res.Rounds {
		if len(r.Violations) == 0 {
			fmt.Printf("gate round %d: passed\n", r.N)
			continue
		}
		fmt.Printf("gate round %d: %d violation(s)\n%s", r.N, len(r.Violations),
			plan.Describe(r.Violations))
	}
}
