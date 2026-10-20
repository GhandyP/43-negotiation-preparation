package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

type generationCall struct {
	sessionID string
	prompt    string
}

type fakeGenerator struct {
	mu        sync.Mutex
	calls     []generationCall
	responses []string
	err       error
	generate  func(context.Context, string, string) (string, error)
}

func (f *fakeGenerator) Generate(ctx context.Context, sessionID, prompt string) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, generationCall{sessionID: sessionID, prompt: prompt})
	index := len(f.calls) - 1
	response := ""
	if index < len(f.responses) {
		response = f.responses[index]
	}
	generate := f.generate
	providerErr := f.err
	f.mu.Unlock()

	if generate != nil {
		return generate(ctx, sessionID, prompt)
	}
	if providerErr != nil {
		return "", providerErr
	}
	return response, nil
}

func (f *fakeGenerator) recordedCalls() []generationCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]generationCall(nil), f.calls...)
}

func TestDraftBuildsLocalizedPromptAndReturnsStructuredBrief(t *testing.T) {
	for _, test := range []struct {
		name        string
		locale      domain.Locale
		instruction string
	}{
		{name: "Spanish", locale: domain.LocaleSpanish, instruction: "español"},
		{name: "English", locale: domain.LocaleEnglish, instruction: "English"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := validInput()
			input.Language.Response = test.locale
			generator := &fakeGenerator{responses: []string{validBriefJSON()}}
			service := NewService(generator)

			brief, err := service.Draft(context.Background(), "session-localized", input)
			if err != nil {
				t.Fatalf("Draft() error = %v", err)
			}
			if len(brief.Positions) != 1 || len(brief.Evidence) != 1 || len(brief.ConcessionMatrix) != 1 {
				t.Fatalf("Draft() brief = %#v, expected decoded positions, evidence, and concession", brief)
			}

			calls := generator.recordedCalls()
			if len(calls) != 1 {
				t.Fatalf("Generate calls = %d, want 1", len(calls))
			}
			if calls[0].sessionID != "session-localized" {
				t.Errorf("session ID = %q, want session-localized", calls[0].sessionID)
			}
			for _, expected := range []string{test.instruction, input.Objective, input.Facts[0].Statement, input.Facts[0].Source, input.Constraints[0].Description} {
				if !strings.Contains(calls[0].prompt, expected) {
					t.Errorf("prompt %q does not contain %q", calls[0].prompt, expected)
				}
			}
		})
	}
}

func TestDraftRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	valid := validBriefJSON()
	for _, test := range []struct {
		name     string
		response string
	}{
		{name: "unknown top-level field", response: strings.TrimSuffix(valid, "}") + `,"extra":true}`},
		{name: "trailing JSON value", response: valid + ` {}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(&fakeGenerator{responses: []string{test.response}})
			if _, err := service.Draft(context.Background(), "session-strict-output", validInput()); !errors.Is(err, ErrInvalidModelOutput) {
				t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
			}
		})
	}
}

func TestDraftRejectsMissingOrNullRequiredArrays(t *testing.T) {
	for _, field := range []string{"positions", "priorities", "scenarios", "questions", "concessionMatrix", "evidence", "assumptions"} {
		for _, mode := range []string{"missing", "null"} {
			t.Run(field+"/"+mode, func(t *testing.T) {
				var response map[string]any
				if err := json.Unmarshal([]byte(validBriefJSON()), &response); err != nil {
					t.Fatal(err)
				}
				if mode == "missing" {
					delete(response, field)
				} else {
					response[field] = nil
				}
				encoded, err := json.Marshal(response)
				if err != nil {
					t.Fatal(err)
				}
				service := NewService(&fakeGenerator{responses: []string{string(encoded)}})
				_, err = service.Draft(context.Background(), "session-invalid", validInput())
				if !errors.Is(err, ErrInvalidModelOutput) {
					t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
				}
			})
		}
	}
}

func TestDraftRejectsIncompleteNestedEntries(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value any
	}{
		{name: "position statement", field: "positions", value: []any{map[string]any{"statement": " ", "rationale": "supported"}}},
		{name: "position rationale", field: "positions", value: []any{map[string]any{"statement": "Renew", "rationale": ""}}},
		{name: "priority name", field: "priorities", value: []any{map[string]any{"name": "", "rationale": "supported"}}},
		{name: "priority rationale", field: "priorities", value: []any{map[string]any{"name": "continuity", "rationale": " "}}},
		{name: "scenario name", field: "scenarios", value: []any{map[string]any{"name": "", "description": "supported", "assumptions": []any{}}}},
		{name: "scenario description", field: "scenarios", value: []any{map[string]any{"name": "base", "description": " ", "assumptions": []any{}}}},
		{name: "scenario assumptions missing", field: "scenarios", value: []any{map[string]any{"name": "base", "description": "supported"}}},
		{name: "scenario assumptions null", field: "scenarios", value: []any{map[string]any{"name": "base", "description": "supported", "assumptions": nil}}},
		{name: "question question", field: "questions", value: []any{map[string]any{"question": "", "purpose": "supported"}}},
		{name: "question purpose", field: "questions", value: []any{map[string]any{"question": "What matters?", "purpose": " "}}},
		{name: "concession proposal", field: "concessionMatrix", value: []any{map[string]any{"proposal": "", "authorityLimit": "up to 3% discount"}}},
		{name: "concession authority limit", field: "concessionMatrix", value: []any{map[string]any{"proposal": "Offer a discount", "authorityLimit": ""}}},
		{name: "evidence claim", field: "evidence", value: []any{map[string]any{"claim": "", "factStatement": "Current term ends in June", "source": "signed agreement"}}},
		{name: "evidence fact", field: "evidence", value: []any{map[string]any{"claim": "The term ends in June", "factStatement": "", "source": "signed agreement"}}},
		{name: "evidence source", field: "evidence", value: []any{map[string]any{"claim": "The term ends in June", "factStatement": "Current term ends in June", "source": " "}}},
		{name: "blank assumption", field: "assumptions", value: []any{"  "}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var response map[string]any
			if err := json.Unmarshal([]byte(validBriefJSON()), &response); err != nil {
				t.Fatal(err)
			}
			response[test.field] = test.value
			encoded, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			service := NewService(&fakeGenerator{responses: []string{string(encoded)}})
			_, err = service.Draft(context.Background(), "session-invalid", validInput())
			if !errors.Is(err, ErrInvalidModelOutput) {
				t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
			}
		})
	}
}

func TestDraftRejectsEmptyStructuredBrief(t *testing.T) {
	service := NewService(&fakeGenerator{responses: []string{`{"positions":[],"priorities":[],"scenarios":[],"questions":[],"concessionMatrix":[],"evidence":[],"assumptions":[]}`}})
	_, err := service.Draft(context.Background(), "session-empty", validInput())
	if !errors.Is(err, ErrInvalidModelOutput) {
		t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
	}
}

func TestDraftRejectsConcessionWithoutAuthority(t *testing.T) {
	input := validInput()
	input.Authority = nil
	service := NewService(&fakeGenerator{responses: []string{briefJSONFor(input)}})
	if _, err := service.Draft(context.Background(), "session-no-authority", input); !errors.Is(err, ErrInvalidModelOutput) {
		t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
	}
}

func TestDraftEnforcesEvidenceAndAuthorityDomainContracts(t *testing.T) {
	cases := []struct {
		name     string
		response string
	}{
		{
			name:     "unsupported fact evidence",
			response: `{"positions":[{"statement":"Renew","rationale":"supported"}],"priorities":[],"scenarios":[],"questions":[],"concessionMatrix":[],"evidence":[{"claim":"A new fact","factStatement":"Never supplied","source":"unknown source"}],"assumptions":[]}`,
		},
		{
			name:     "unsupported authority limit",
			response: `{"positions":[{"statement":"Renew","rationale":"supported"}],"priorities":[],"scenarios":[],"questions":[],"concessionMatrix":[{"proposal":"Offer more","authorityLimit":"unapproved 20% discount"}],"evidence":[],"assumptions":[]}`,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(&fakeGenerator{responses: []string{test.response}})
			_, err := service.Draft(context.Background(), "session-invalid", validInput())
			if !errors.Is(err, ErrInvalidModelOutput) {
				t.Fatalf("Draft() error = %v, want ErrInvalidModelOutput", err)
			}
		})
	}
}

func TestDraftRejectsInvalidInputAndSessionIDWithoutCallingGenerator(t *testing.T) {
	generator := &fakeGenerator{responses: []string{validBriefJSON()}}
	service := NewService(generator)

	invalid := validInput()
	invalid.Objective = "  "
	if _, err := service.Draft(context.Background(), "session-invalid", invalid); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("Draft(invalid input) error = %v, want ErrInvalidInput", err)
	}
	if _, err := service.Draft(context.Background(), " ", validInput()); !errors.Is(err, ErrInvalidSessionID) {
		t.Errorf("Draft(blank session ID) error = %v, want ErrInvalidSessionID", err)
	}
	if calls := generator.recordedCalls(); len(calls) != 0 {
		t.Fatalf("Generate calls = %d, want 0", len(calls))
	}
}

func TestDraftAndRefinePropagateProviderErrors(t *testing.T) {
	providerErr := errors.New("provider unavailable")
	service := NewService(&fakeGenerator{err: providerErr})
	if _, err := service.Draft(context.Background(), "session-provider-error", validInput()); !errors.Is(err, providerErr) {
		t.Fatalf("Draft() error = %v, want wrapped provider error", err)
	}

	working := NewService(&fakeGenerator{responses: []string{validBriefJSON()}})
	if _, err := working.Draft(context.Background(), "session-refine-error", validInput()); err != nil {
		t.Fatalf("initial Draft() error = %v", err)
	}
	working.generator = &fakeGenerator{err: providerErr}
	if _, err := working.Refine(context.Background(), "session-refine-error", "Ask for a revised position"); !errors.Is(err, providerErr) {
		t.Fatalf("Refine() error = %v, want wrapped provider error", err)
	}
}

func TestDraftPropagatesCancellation(t *testing.T) {
	started := make(chan struct{})
	generator := &fakeGenerator{generate: func(ctx context.Context, _, _ string) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}}
	service := NewService(generator)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := service.Draft(ctx, "session-canceled", validInput())
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("generator was not called")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Draft() error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Draft() did not return after context cancellation")
	}
}

func TestSessionContextIsIsolatedAcrossIDs(t *testing.T) {
	inputA := validInput()
	inputA.Objective = "Negotiate renewal A"
	inputA.Facts[0].Statement = "Fact only from session A"
	inputB := validInput()
	inputB.Objective = "Negotiate renewal B"
	inputB.Facts[0].Statement = "Fact only from session B"
	generator := &fakeGenerator{responses: []string{briefJSONFor(inputA), briefJSONFor(inputB), briefJSONFor(inputA)}}
	service := NewService(generator)

	if _, err := service.Draft(context.Background(), "session-A", inputA); err != nil {
		t.Fatalf("Draft(session A) error = %v", err)
	}
	if _, err := service.Draft(context.Background(), "session-B", inputB); err != nil {
		t.Fatalf("Draft(session B) error = %v", err)
	}
	if _, err := service.Refine(context.Background(), "session-A", "Keep the June deadline in view"); err != nil {
		t.Fatalf("Refine(session A) error = %v", err)
	}

	calls := generator.recordedCalls()
	if len(calls) != 3 {
		t.Fatalf("Generate calls = %d, want 3", len(calls))
	}
	if !strings.Contains(calls[2].prompt, inputA.Facts[0].Statement) || strings.Contains(calls[2].prompt, inputB.Facts[0].Statement) {
		t.Fatalf("session A refinement prompt leaked or lost context: %q", calls[2].prompt)
	}
	if !strings.Contains(calls[2].prompt, "Keep the June deadline in view") {
		t.Errorf("refinement prompt omits the follow-up: %q", calls[2].prompt)
	}
}

func TestServiceAndADKSessionHistoryStayIsolatedAcrossIDs(t *testing.T) {
	inputA, inputB := validInput(), validInput()
	inputA.Facts[0].Statement = "A-only fact"
	inputB.Facts[0].Statement = "B-only fact"
	model := &recordingModel{responses: []string{briefJSONFor(inputA), briefJSONFor(inputB), briefJSONFor(inputA)}}
	generator, err := newADKGenerator(model)
	if err != nil {
		t.Fatalf("newADKGenerator() error = %v", err)
	}
	service := NewService(generator)
	if _, err := service.Draft(context.Background(), "session-A", inputA); err != nil {
		t.Fatalf("Draft(session A) error = %v", err)
	}
	if _, err := service.Draft(context.Background(), "session-B", inputB); err != nil {
		t.Fatalf("Draft(session B) error = %v", err)
	}
	if _, err := service.Refine(context.Background(), "session-A", "A follow-up"); err != nil {
		t.Fatalf("Refine(session A) error = %v", err)
	}

	requests := model.recordedRequests()
	if len(requests) != 3 || !strings.Contains(requests[2], "A-only fact") ||
		!strings.Contains(requests[2], "A follow-up") || strings.Contains(requests[2], "B-only fact") {
		t.Fatalf("session A refinement history leaked or was lost: %#v", requests)
	}
}

func TestRefinePromptUsesConfiguredResponseLanguage(t *testing.T) {
	input := validInput()
	input.Language.Response = domain.LocaleEnglish
	response := briefJSONFor(input)
	service := NewService(&fakeGenerator{responses: []string{response, response}})
	if _, err := service.Draft(context.Background(), "session-language", input); err != nil {
		t.Fatalf("Draft() error = %v", err)
	}
	if _, err := service.Refine(context.Background(), "session-language", "Follow up"); err != nil {
		t.Fatalf("Refine() error = %v", err)
	}
	calls := service.generator.(*fakeGenerator).recordedCalls()
	if len(calls) != 2 || !strings.Contains(calls[1].prompt, "Write all user-facing text in English.") ||
		strings.Contains(calls[1].prompt, "Spanish (español)") {
		t.Fatalf("refinement prompt did not honor English preference: %#v", calls)
	}
}

func TestRefineRejectsUnknownSessionAndBlankMessage(t *testing.T) {
	service := NewService(&fakeGenerator{responses: []string{validBriefJSON()}})
	if _, err := service.Refine(context.Background(), "unknown", "follow up"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("Refine(unknown session) error = %v, want ErrSessionNotFound", err)
	}
	if _, err := service.Draft(context.Background(), "session-refine", validInput()); err != nil {
		t.Fatalf("Draft() error = %v", err)
	}
	if _, err := service.Refine(context.Background(), "session-refine", " "); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("Refine(blank message) error = %v, want ErrInvalidInput", err)
	}
}

func validInput() domain.NegotiationInput {
	return domain.NegotiationInput{
		Objective:   "Renew the service agreement",
		Facts:       []domain.Fact{{Statement: "Current term ends in June", Source: "signed agreement"}},
		Constraints: []domain.Constraint{{Description: "Keep service uninterrupted"}},
		Authority:   &domain.Authority{ConcessionLimits: []string{"up to 3% discount"}},
		Language:    domain.LanguagePreference{Interface: domain.LocaleSpanish, Response: domain.LocaleSpanish},
	}
}

func validBriefJSON() string {
	return briefJSONFor(validInput())
}

func briefJSONFor(input domain.NegotiationInput) string {
	brief := domain.Brief{
		Positions:        []domain.Position{{Statement: "Renew before June", Rationale: "The stated objective is renewal"}},
		Priorities:       []domain.Priority{{Name: "continuity", Rationale: "The user requires uninterrupted service"}},
		Scenarios:        []domain.Scenario{{Name: "base", Description: "Renew on current terms", Assumptions: []string{"The counterparty is open to renewal"}}},
		Questions:        []domain.Question{{Question: "What renewal term works?", Purpose: "Clarify timing"}},
		ConcessionMatrix: []domain.Concession{{Proposal: "Offer a discount", AuthorityLimit: "up to 3% discount"}},
		Evidence:         []domain.Evidence{{Claim: "The supplied fact", FactStatement: input.Facts[0].Statement, Source: input.Facts[0].Source}},
		Assumptions:      []string{"The counterparty may prioritize continuity"},
	}
	encoded, err := json.Marshal(brief)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func TestGetBriefReturnsDefensiveCopy(t *testing.T) {
	service := NewService(&fakeGenerator{responses: []string{validBriefJSON()}})
	if _, err := service.Draft(context.Background(), "session-readable", validInput()); err != nil {
		t.Fatalf("Draft() error = %v", err)
	}

	reader, ok := any(service).(interface {
		GetBrief(string) (domain.Brief, error)
	})
	if !ok {
		t.Fatal("Service does not implement GetBrief(string)")
	}
	brief, err := reader.GetBrief("session-readable")
	if err != nil {
		t.Fatalf("GetBrief() error = %v", err)
	}
	brief.Positions[0].Statement = "caller mutation"
	brief.Scenarios[0].Assumptions[0] = "caller mutation"

	stored, err := reader.GetBrief("session-readable")
	if err != nil {
		t.Fatalf("GetBrief() after mutation error = %v", err)
	}
	if got, want := stored.Positions[0].Statement, "Renew before June"; got != want {
		t.Errorf("stored position statement = %q, want %q", got, want)
	}
	if got, want := stored.Scenarios[0].Assumptions[0], "The counterparty is open to renewal"; got != want {
		t.Errorf("stored scenario assumption = %q, want %q", got, want)
	}
	if _, err := reader.GetBrief("missing-session"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("GetBrief(missing session) error = %v, want ErrSessionNotFound", err)
	}
	if _, err := reader.GetBrief(" "); !errors.Is(err, ErrInvalidSessionID) {
		t.Errorf("GetBrief(blank session) error = %v, want ErrInvalidSessionID", err)
	}
}
