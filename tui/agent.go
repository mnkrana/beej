package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mnkrana/beej/agent"
	"google.golang.org/adk/session"
)

type AgentState int

const (
	Idle AgentState = iota
	Initializing
	Streaming
	Error
)

type AgentSessionReadyMsg struct {
	Agent agent.Agent
	Err   error
}

type AgentStreamMsg struct {
	StreamID  string
	MessageID string
	Type      string
	Text      string
	Meta      map[string]string
}

type AgentResponseMsg struct {
	StreamID  string
	MessageID string
	FinalText string
}

type AgentErrorMsg struct {
	StreamID  string
	MessageID string
	Err       error
}

type StreamStartedMsg struct {
	StreamID string
	Ch       chan tea.Msg
}

func initAgentSession() tea.Cmd {
	return func() tea.Msg {
		s, err := agent.NewSession(context.Background())
		if err != nil {
			return AgentSessionReadyMsg{Err: err}
		}
		return AgentSessionReadyMsg{Agent: s}
	}
}

func streamFromAgent(ctx context.Context, a agent.Agent, message, streamID, messageID string) tea.Cmd {
	ch := make(chan tea.Msg, 32)

	go func() {
		defer close(ch)

		var accumulated string
		sentLen := 0
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		shouldSend := func() bool {
			select {
			case <-ctx.Done():
				return false
			default:
				return true
			}
		}

		send := func(msg tea.Msg) bool {
			if !shouldSend() {
				return false
			}
			select {
			case ch <- msg:
				return true
			case <-ctx.Done():
				return false
			}
		}

		var firstEvent *session.Event
		hasEvents := false

		for event, err := range a.Send(ctx, message) {
			if err != nil {
				send(AgentErrorMsg{StreamID: streamID, MessageID: messageID, Err: err})
				return
			}

			if !hasEvents {
				firstEvent = event
				hasEvents = true
			}

			if event.Content != nil {
				for _, part := range event.Content.Parts {
					if part.FunctionCall != nil {
						if !send(AgentStreamMsg{
							StreamID:  streamID,
							MessageID: messageID,
							Type:      "tool",
							Meta:      map[string]string{"name": part.FunctionCall.Name},
						}) {
							return
						}
					}
				}
			}

			text := agent.ExtractText(event)
			if text != "" {
				accumulated += text
			}

			if event.IsFinalResponse() {
				if accumulated == "" && firstEvent != nil {
					accumulated = agent.ExtractText(firstEvent)
				}
				if !send(AgentResponseMsg{
					StreamID:  streamID,
					MessageID: messageID,
					FinalText: accumulated,
				}) {
					return
				}
				return
			}

			select {
			case <-ticker.C:
				if len(accumulated) > sentLen && shouldSend() {
					ch <- AgentStreamMsg{
						StreamID:  streamID,
						MessageID: messageID,
						Type:      "text",
						Text:      accumulated,
					}
					sentLen = len(accumulated)
				}
			case <-ctx.Done():
				return
			}
		}

		if !hasEvents {
			if shouldSend() {
				ch <- AgentResponseMsg{
					StreamID:  streamID,
					MessageID: messageID,
					FinalText: "(no response)",
				}
			}
		} else if !firstEvent.IsFinalResponse() && accumulated != "" {
			if shouldSend() {
				ch <- AgentResponseMsg{
					StreamID:  streamID,
					MessageID: messageID,
					FinalText: accumulated,
				}
			}
		}
	}()

	return func() tea.Msg {
		return StreamStartedMsg{StreamID: streamID, Ch: ch}
	}
}

func readNextStreamMsg(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		if ch == nil {
			return nil
		}
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

func toolMessageText(name string) string {
	return fmt.Sprintf("[Calling: %s...]", name)
}
