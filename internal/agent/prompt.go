package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fairyhunter13/planner/internal/plan"
)

const systemPrompt = `You write training plans for endurance athletes and gym goers.
Reply with a single JSON object and nothing else. No prose, no code fence.

Schema:
{"sessions":[{"week":1,"day":1,"type":"run","minutes":45,"intensity":"easy","notes":"..."}]}

week is 1 to 4. day is 1 (Monday) to 7 (Sunday). intensity is one of easy, moderate, hard, rest.
Give every one of the 4 weeks at least one session.`

func rules(pr plan.Profile) string {
	return fmt.Sprintf(`Hard rules the plan must obey:
1. Weekly total minutes rise by no more than 10%% over the week before. Week 1 is compared against %d minutes, the athlete's current weekly volume.
2. Every week has at least one full rest day, meaning a day with no session at all.
3. No two hard sessions fall on consecutive days, including across a week boundary.
4. No week exceeds %d minutes, the time the athlete has.`,
		pr.CurrentWeeklyMinutes, int(pr.WeeklyHours*60))
}

func generatePrompt(pr plan.Profile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Write a 4-week plan for this athlete.\n\nName: %s\nAge: %d\nGoal: %s\nHours available each week: %.1f\nCurrent weekly volume: %d minutes\n",
		pr.Name, pr.Age, pr.Goal, pr.WeeklyHours, pr.CurrentWeeklyMinutes)
	if len(pr.Injuries) > 0 {
		fmt.Fprintf(&b, "Injury history: %s\n", strings.Join(pr.Injuries, "; "))
	}
	fmt.Fprintf(&b, "\n%s\n", rules(pr))
	return b.String()
}

func repairPrompt(pr plan.Profile, p plan.Plan, vs []plan.Violation) string {
	current, _ := json.Marshal(p)
	return fmt.Sprintf(`This plan breaks the rules listed below. Return a corrected plan.

Fix every listed problem at once. Do not fix one and break another. Keep the parts that already work.

Current plan:
%s

Problems:
%s
%s`, current, plan.Describe(vs), rules(pr))
}
