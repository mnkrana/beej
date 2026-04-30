# beej

A beautiful terminal user interface for interacting with Google's Agent Development Kit (ADK) and Gemini models. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and powered by [Google ADK](https://github.com/google/adk).

## Features

- **Interactive TUI** — Clean, responsive terminal interface with Bubble Tea
- **Streaming Responses** — Real-time streaming from Gemini models
- **Tool Call Visualization** — Live view of agent tool calls (Google Search, etc.)
- **Markdown Rendering** — Beautiful markdown rendering in terminal with Glamour
- **Session Management** — Persistent sessions with unique IDs
- **Debug Mode** — Toggle debug view to inspect message flow
- **Dual Mode** — Run as TUI or headless agent

## Installation

```bash
go install github.com/mnkrana/beej@latest
```

Or clone and build:

```bash
git clone git@github.com:mnkrana/beej.git
cd beej
go build -o beej main.go
```

## Usage

### TUI Mode (default)

```bash
./beej tui
```

Launch the interactive terminal interface. Features:
- Type messages and press `Shift+Enter` to send
- `Ctrl+C` to quit
- `Escape` to toggle focus between input and viewport
- `Ctrl+D` to toggle debug mode

### Headless Agent Mode

```bash
./beej
```

Run the agent in headless mode using Google ADK's full launcher.

## Setup

1. Copy the example env file:
   ```bash
   cp .env.example .env
   ```

2. Add your Google API key to `.env`:
   ```
   GOOGLE_API_KEY=your_api_key_here
   ```

   Get your API key from [Google AI Studio](https://aistudio.google.com/apikey).

## Project Structure

```
beej/
├── main.go           # Entry point, CLI mode selection
├── agent/           # ADK agent setup and session management
│   ├── agent.go     # Headless agent runner
│   └── session.go   # Session management with Gemini
└── tui/             # Bubble Tea TUI components
    ├── model.go      # Model and state management
    ├── update.go     # Message handling and update logic
    ├── view.go       # View rendering
    ├── styles.go     # Lipgloss styling
    ├── keymap.go     # Key bindings
    ├── agent.go      # Agent integration
    └── logger.go     # Conversation logging
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Styling
- [Glamour](https://github.com/charmbracelet/glamour) — Markdown rendering
- [Google ADK](https://github.com/google/adk) — Agent Development Kit
- [Google GenAI](https://github.com/google/generative-ai-go) — Gemini API

## License

MIT — see [LICENSE](LICENSE)

## Author

**Mayank** ([@mnkrana](https://github.com/mnkrana))

---

> Built with Go and ❤️ for the terminal
