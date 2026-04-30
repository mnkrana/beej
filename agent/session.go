// Package agent provides the ADK-based LLM agent session management,
// including text extraction and smart stream accumulation.
package agent

import (
	"context"
	"fmt"
	"iter"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"google.golang.org/genai"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

type Agent interface {
	Send(ctx context.Context, message string) iter.Seq2[*session.Event, error]
	GetSessionID() string
}

type Session struct {
	r         *runner.Runner
	userID    string
	sessionID string
}

func NewSession(ctx context.Context) (*Session, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("no .env file found")
	}

	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "beej_agent",
		Model:       model,
		Description: "General-purpose assistant agent.",
		Instruction: "You are a helpful, concise assistant. Answer questions clearly and directly.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	r, err := runner.New(runner.Config{
		AppName:           "beej",
		Agent:             a,
		SessionService:    session.InMemoryService(),
		AutoCreateSession: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create runner: %w", err)
	}

	return &Session{
		r:         r,
		userID:    "tui-user",
		sessionID: uuid.New().String(),
	}, nil
}

func (s *Session) GetSessionID() string { return s.sessionID }

func (s *Session) Send(ctx context.Context, message string) iter.Seq2[*session.Event, error] {
	content := genai.NewContentFromText(message, genai.RoleUser)
	return s.r.Run(ctx, s.userID, s.sessionID, content, agent.RunConfig{
		StreamingMode: agent.StreamingModeSSE,
	})
}

func ExtractText(event *session.Event) string {
	if event == nil || event.Content == nil {
		return ""
	}
	var text string
	for _, part := range event.Content.Parts {
		if part.Text != "" && !part.Thought {
			text += part.Text
		}
	}
	return text
}

func AccumulateText(accumulated, newText string) string {
	if strings.HasPrefix(newText, accumulated) && len(newText) >= len(accumulated) {
		return newText
	}
	return accumulated + newText
}
