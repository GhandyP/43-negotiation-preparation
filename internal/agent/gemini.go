package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

var (
	ErrMissingAPIKey      = errors.New("Google API key is required")
	ErrMissingModelName   = errors.New("Gemini model name is required")
	ErrEmptyModelResponse = errors.New("Gemini returned an empty response")
)

const (
	adkAppName = "negotiation-preparation"
	adkUserID  = "individual-negotiator"
)

type ADKGenerator struct {
	runner *runner.Runner
}

func NewGeminiGenerator(ctx context.Context, apiKey, modelName string) (*ADKGenerator, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrMissingAPIKey
	}
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return nil, ErrMissingModelName
	}
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{APIKey: apiKey})
	if err != nil {
		return nil, fmt.Errorf("initialize Gemini model: %w", err)
	}
	return newADKGenerator(model)
}

func newADKGenerator(model model.LLM) (*ADKGenerator, error) {
	rootAgent, err := llmagent.New(llmagent.Config{
		Name:            "negotiation_brief_agent",
		Description:     "Prepares a structured negotiation brief from user-provided context.",
		Model:           model,
		Instruction:     "Return only the JSON object requested by the user prompt. Do not invent supplied facts or exceed stated authority.",
		IncludeContents: llmagent.IncludeContentsDefault,
	})
	if err != nil {
		return nil, fmt.Errorf("create ADK negotiation agent: %w", err)
	}
	adkRunner, err := runner.New(runner.Config{
		AppName:           adkAppName,
		Agent:             rootAgent,
		SessionService:    session.InMemoryService(),
		AutoCreateSession: true,
	})
	if err != nil {
		return nil, fmt.Errorf("create ADK runner: %w", err)
	}
	return &ADKGenerator{runner: adkRunner}, nil
}

func (g *ADKGenerator) Generate(ctx context.Context, sessionID, prompt string) (string, error) {
	if g == nil || g.runner == nil {
		return "", ErrGeneratorUnavailable
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return "", ErrInvalidSessionID
	}
	if strings.TrimSpace(prompt) == "" {
		return "", ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var response strings.Builder
	input := genai.NewContentFromText(prompt, "user")
	for event, err := range g.runner.Run(ctx, adkUserID, sessionID, input, agent.RunConfig{}) {
		if err != nil {
			return "", fmt.Errorf("run ADK negotiation agent: %w", err)
		}
		if event == nil || event.Author == "user" || !event.IsFinalResponse() || event.Content == nil {
			continue
		}
		for _, part := range event.Content.Parts {
			if part != nil && part.Text != "" {
				response.WriteString(part.Text)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	result := strings.TrimSpace(response.String())
	if result == "" {
		return "", ErrEmptyModelResponse
	}
	return result, nil
}
