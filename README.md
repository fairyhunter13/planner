# planner

Turns an athlete profile into a published 4-week training plan. Three steps, two of them agent
calls, with a deterministic gate between them.

```
generate  ->  validate  ->  publish
 (agent)      (rules)       (HTML)
                 |
                 +-- repair (agent), bounded at 3 rounds
```

## Run it

No API key needed. The stub model is deterministic and offline:

```
go run . -stub
```

Against a real model:

```
export OPENROUTER_API_KEY=...
go run . -model anthropic/claude-sonnet-4.5
```

The page lands at `docs/index.html`, which GitHub Pages serves.

## Why a gate

A model writes a plausible plan. Plausible is not safe. Four rules decide whether a plan is
publishable, and none of them can be left to the prompt:

1. Weekly volume rises by no more than 10% over the week before.
2. Every week has at least one full rest day.
3. No two hard sessions on consecutive days, including across a week boundary.
4. No week exceeds the hours the athlete said they have.

`plan.Validate` returns **every** broken rule, never the first. The repair step sends the whole list
back with the whole plan, because a model asked to fix one rule in isolation reliably breaks
another.

The loop is bounded at 3 rounds. An unbounded repair loop against a paid model is an unbounded bill,
and a model that has failed the same gate three times is not converging on the fourth.

## Two failures this design exists to absorb

- **The model wraps its JSON in prose or a fence.** `agent.ExtractJSON` counts braces rather than
  stripping a fence, because a reply that opens with prose and never fences is just as common. It
  tracks string state, so a `}` inside a note does not end the object early.
- **A repair fixes one rule and breaks another.** Sending the full violation list plus the full plan
  makes each repair a whole-plan edit rather than a local patch.

## Layout

```
main.go                      flags, profile load, report, write
internal/plan/types.go       Profile, Session, Plan, Violation
internal/plan/validate.go    the gate
internal/plan/render.go      the published page
internal/agent/pipeline.go   generate -> gate -> repair, bounded
internal/agent/openrouter.go the real model, standard library only
internal/agent/stub.go       the offline model
internal/agent/json.go       brace-counting JSON extraction
```

No third-party dependencies.

## Tests

```
go test ./...
```

Each gate rule has a test that fails without it, including the week-boundary case for rule 3. The
pipeline tests cover convergence, the repair bound, and an upstream error.
