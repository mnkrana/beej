package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type LogEntry struct {
	Timestamp string         `json:"timestamp"`
	SessionID string         `json:"session_id"`
	Type      string         `json:"type"`
	Content   string         `json:"content,omitempty"`
	Meta      map[string]any `json:"meta,omitempty"`
}

type ConversationLogger struct {
	sessionID string
	file      *os.File
}

func NewConversationLogger(sessionID string) (*ConversationLogger, error) {
	logDir := filepath.Join(os.Getenv("HOME"), ".beej", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(logDir, time.Now().Format("2006-01-02")+".jsonl"),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &ConversationLogger{sessionID: sessionID, file: f}, nil
}

func (l *ConversationLogger) Log(entryType, content string, meta map[string]any) {
	if l == nil || l.file == nil {
		return
	}
	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		SessionID: l.sessionID,
		Type:      entryType,
		Content:   content,
		Meta:      meta,
	}
	data, _ := json.Marshal(entry)
	l.file.Write(data)
	l.file.Write([]byte("\n"))
}

func (l *ConversationLogger) Close(msgCount int, duration time.Duration) {
	if l == nil || l.file == nil {
		return
	}
	l.Log("session_end", "", map[string]any{
		"message_count": msgCount,
		"duration":      duration.Truncate(time.Second).String(),
	})
	l.file.Close()
}
