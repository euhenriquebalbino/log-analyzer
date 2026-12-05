package main

import (
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type listModel struct {
	entries []Entry
	cursor  int
	offset  int
	height  int
}

func runUI(entries []Entry, output io.Writer) error {
	program := tea.NewProgram(listModel{entries: entries}, tea.WithOutput(output))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run terminal interface: %w", err)
	}
	return nil
}

func (m listModel) Init() tea.Cmd { return nil }

func (m listModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		m.height = message.Height
		m.keepCursorVisible()
	case tea.KeyPressMsg:
		key := message.String()
		if key == "q" || key == "ctrl+c" {
			return m, tea.Quit
		}
		if len(m.entries) == 0 {
			return m, nil
		}
		switch key {
		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			}
		case "pgup":
			m.cursor -= m.pageSize()
			if m.cursor < 0 {
				m.cursor = 0
			}
		case "pgdown":
			m.cursor += m.pageSize()
			if last := len(m.entries) - 1; m.cursor > last {
				m.cursor = last
			}
		}
		m.keepCursorVisible()
	}
	return m, nil
}

func (m listModel) View() tea.View {
	var output strings.Builder
	output.WriteString(fmt.Sprintf(" LOG  ·  %d registros\n\n", len(m.entries)))

	if len(m.entries) == 0 {
		output.WriteString(" Arquivo sem registros.\n")
	} else {
		first := m.offset
		last := first + m.pageSize()
		if last > len(m.entries) {
			last = len(m.entries)
		}
		for index := first; index < last; index++ {
			entry := m.entries[index]
			row := fmt.Sprintf("%s  %-8s %s", displayTimestamp(entry), visibleLevel(entry), strings.ReplaceAll(entry.Message, "\n", " ↳ "))
			if index == m.cursor {
				row = "\x1b[7m" + row + "\x1b[0m"
			} else {
				row = colorLevel(entry.Level) + row + "\x1b[0m"
			}
			output.WriteString(row)
			output.WriteByte('\n')
		}
	}

	output.WriteString("\n ↑/↓ navegar  PgUp/PgDown página  q sair")
	return tea.NewView(output.String())
}

func (m listModel) pageSize() int {
	if m.height <= 0 {
		return 15
	}
	if m.height <= 3 {
		return 1
	}
	return m.height - 3
}

func (m *listModel) keepCursorVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.pageSize() {
		m.offset = m.cursor - m.pageSize() + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func visibleLevel(entry Entry) string {
	if entry.Level != "" {
		return entry.Level
	}
	return "—"
}

func colorLevel(level string) string {
	switch normalizedLevel(level) {
	case "FATAL":
		return "\x1b[35m"
	case "ERROR":
		return "\x1b[31m"
	case "WARN":
		return "\x1b[33m"
	case "INFO":
		return "\x1b[32m"
	case "DEBUG":
		return "\x1b[96m"
	case "TRACE":
		return "\x1b[90m"
	case "SUCCESS":
		return "\x1b[32m"
	default:
		return "\x1b[0m"
	}
}
