package agent

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"strings"
	"sync"
	"testing"

	"google.golang.org/adk/model"
	"google.golang.org/genai"
)

type recordingModel struct {
	mu        sync.Mutex
	requests  []string
	responses []string
}

func (m *recordingModel) Name() string { return "deterministic-test-model" }

func (m *recordingModel) GenerateContent(ctx context.Context, request *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		if err := ctx.Err(); err != nil {
			yield(nil, err)
			return
		}
		var text strings.Builder
		for _, content := range request.Contents {
			if content == nil {
				continue
			}
			for _, part := range content.Parts {
				if part != nil {
					text.WriteString(part.Text)
					text.WriteByte('\n')
				}
			}
		}

		m.mu.Lock()
		m.requests = append(m.requests, text.String())
		index := len(m.requests) - 1
		response := ""
		if index < len(m.responses) {
			response = m.responses[index]
		}
		m.mu.Unlock()
		if response == "" {
			yield(nil, fmt.Errorf("no fake response configured for call %d", index))
			return
		}
		yield(&model.LLMResponse{Content: genai.NewContentFromText(response, "model"), TurnComplete: true}, nil)
	}
}

func (m *recordingModel) recordedRequests() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.requests...)
}

func TestNewGeminiGeneratorRejectsUnavailableCredentials(t *testing.T) {
	generator, err := NewGeminiGenerator(context.Background(), " \t", "gemini-2.5-flash")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("NewGeminiGenerator() error = %v, want ErrMissingAPIKey", err)
	}
	if generator != nil {
		t.Fatalf("NewGeminiGenerator() = %#v, want nil without credentials", generator)
	}
}

func TestADKGeneratorUsesInMemorySessionHistoryAndIsolation(t *testing.T) {
	fake := &recordingModel{responses: []string{"response one", "response two", "other session one", "other session two"}}
	generator, err := newADKGenerator(fake)
	if err != nil {
		t.Fatalf("newADKGenerator() error = %v", err)
	}

	for _, call := range []struct {
		sessionID string
		prompt    string
		want      string
	}{
		{sessionID: "session-a", prompt: "first session A marker", want: "response one"},
		{sessionID: "session-a", prompt: "second session A marker", want: "response two"},
		{sessionID: "session-b", prompt: "first session B marker", want: "other session one"},
		{sessionID: "session-b", prompt: "second session B marker", want: "other session two"},
	} {
		got, err := generator.Generate(context.Background(), call.sessionID, call.prompt)
		if err != nil {
			t.Fatalf("Generate(%q) error = %v", call.prompt, err)
		}
		if got != call.want {
			t.Errorf("Generate(%q) = %q, want %q", call.prompt, got, call.want)
		}
	}

	requests := fake.recordedRequests()
	if len(requests) != 4 {
		t.Fatalf("model requests = %d, want 4", len(requests))
	}
	if !strings.Contains(requests[1], "first session A marker") || !strings.Contains(requests[1], "second session A marker") {
		t.Errorf("second request in session A lacks its history: %q", requests[1])
	}
	if strings.Contains(requests[2], "session A marker") || !strings.Contains(requests[2], "first session B marker") {
		t.Errorf("session B request contains leaked history or lacks its own prompt: %q", requests[2])
	}
	if !strings.Contains(requests[3], "first session B marker") || !strings.Contains(requests[3], "second session B marker") {
		t.Errorf("second request in session B lacks its history: %q", requests[3])
	}
}
