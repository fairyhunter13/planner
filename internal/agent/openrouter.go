package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/fairyhunter13/planner/internal/plan"
)

const endpoint = "https://openrouter.ai/api/v1/chat/completions"

// OpenRouter talks to the chat completions API over the standard library. No SDK: one POST and one
// JSON decode do not earn a dependency.
type OpenRouter struct {
	Key   string
	Model string
	HTTP  *http.Client
}

func NewOpenRouter(model string) (*OpenRouter, error) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY is not set (use -stub to run without a key)")
	}
	return &OpenRouter{Key: key, Model: model, HTTP: &http.Client{Timeout: 120 * time.Second}}, nil
}

func (o *OpenRouter) Generate(ctx context.Context, pr plan.Profile) (plan.Plan, error) {
	return o.ask(ctx, systemPrompt, generatePrompt(pr))
}

func (o *OpenRouter) Repair(ctx context.Context, pr plan.Profile, p plan.Plan, vs []plan.Violation) (plan.Plan, error) {
	return o.ask(ctx, systemPrompt, repairPrompt(pr, p, vs))
}

type chatReq struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResp struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (o *OpenRouter) ask(ctx context.Context, system, user string) (plan.Plan, error) {
	var out plan.Plan

	body, err := json.Marshal(chatReq{Model: o.Model, Messages: []message{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}})
	if err != nil {
		return out, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return out, err
	}
	req.Header.Set("Authorization", "Bearer "+o.Key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.HTTP.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return out, err
	}
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("openrouter %s: %s", resp.Status, string(raw))
	}

	var cr chatResp
	if err := json.Unmarshal(raw, &cr); err != nil {
		return out, fmt.Errorf("decode reply envelope: %w", err)
	}
	if cr.Error != nil {
		return out, fmt.Errorf("openrouter: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return out, fmt.Errorf("openrouter returned no choices")
	}

	obj, err := ExtractJSON(cr.Choices[0].Message.Content)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal([]byte(obj), &out); err != nil {
		return out, fmt.Errorf("decode plan: %w", err)
	}
	return out, nil
}
