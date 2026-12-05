package tui

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/euhenriquebalbino/log-analyzer/internal/logs"
)

var counterCategories = []string{"FATAL", "ERROR", "WARN", "INFO", "DEBUG", "OUTROS"}

type counterToken struct {
	category string
	text     string
}

type tableLine struct {
	content       string
	entryPosition int
	divider       bool
}

type listModel struct {
	entries      []logs.Entry
	levelFilters map[string]struct{}
	filtered     []int
	counts       map[string]int
	query        string
	searching    bool
	cursor       int
	offset       int
	height       int
	width        int
	body         []tableLine
	recordStart  []int
	recordEnd    []int
}

func newListModel(entries []logs.Entry, levelFilters map[string]struct{}) listModel {
	m := listModel{entries: entries, levelFilters: levelFilters, width: 80}
	m.rebuildResults()
	return m
}

func Run(entries []logs.Entry, levelFilters map[string]struct{}, output io.Writer) error {
	program := tea.NewProgram(newListModel(entries, levelFilters), tea.WithOutput(output))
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
		m.width = message.Width
		m.rebuildTableRows()
		m.keepCursorVisible()
	case tea.KeyPressMsg:
		key := message.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.searching {
			m.handleSearchKey(message, key)
			return m, nil
		}
		if key == "q" {
			return m, tea.Quit
		}
		switch key {
		case "/":
			m.searching = true
		case "esc":
			if m.query != "" {
				m.query = ""
				m.rebuildResults()
			}
		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case "pgup":
			m.movePage(-1)
		case "pgdown":
			m.movePage(1)
		}
		m.keepCursorVisible()
	}
	return m, nil
}

func (m *listModel) handleSearchKey(message tea.KeyPressMsg, key string) {
	switch key {
	case "enter":
		m.searching = false
	case "esc":
		m.searching = false
		m.query = ""
		m.rebuildResults()
	case "backspace":
		query := []rune(m.query)
		if len(query) > 0 {
			m.query = string(query[:len(query)-1])
			m.rebuildResults()
		}
	default:
		text := message.Key().Text
		if text == "" && key == "space" {
			text = " "
		}
		if text != "" {
			m.query += text
			m.rebuildResults()
		}
	}
}

func (m *listModel) rebuildResults() {
	m.filtered = make([]int, 0, len(m.entries))
	m.counts = make(map[string]int, len(counterCategories))
	for _, category := range counterCategories {
		m.counts[category] = 0
	}

	query := strings.ToLower(m.query)
	for index, entry := range m.entries {
		if len(m.levelFilters) > 0 {
			if _, ok := m.levelFilters[logs.CounterCategory(entry.Level)]; !ok {
				continue
			}
		}
		if query != "" && !strings.Contains(strings.ToLower(entry.Source), query) {
			continue
		}
		m.filtered = append(m.filtered, index)
		m.counts[logs.CounterCategory(entry.Level)]++
	}
	m.cursor = 0
	m.offset = 0
	m.rebuildTableRows()
}

func (m *listModel) rebuildTableRows() {
	m.body = nil
	m.recordStart = make([]int, len(m.filtered))
	m.recordEnd = make([]int, len(m.filtered))
	if len(m.filtered) == 0 {
		message := "Arquivo sem registros."
		if len(m.entries) > 0 {
			message = "Nenhum registro corresponde aos filtros."
		}
		m.body = []tableLine{{content: message, entryPosition: -1}}
		return
	}

	idWidth := len(strconv.Itoa(len(m.entries)))
	for position, index := range m.filtered {
		if position > 0 {
			m.body = append(m.body, tableLine{entryPosition: position, divider: true})
		}
		m.recordStart[position] = len(m.body)
		entry := m.entries[index]
		for _, line := range m.wrapEntry(entry, idWidth) {
			m.body = append(m.body, tableLine{content: line, entryPosition: position})
		}
		m.recordEnd[position] = len(m.body)
	}
}

func (m listModel) wrapEntry(entry logs.Entry, idWidth int) []string {
	prefix := fmt.Sprintf("%*d  %s  [%s] ", idWidth, entry.ID, entry.DisplayTimestamp(), entry.VisibleLevel())
	prefixWidth := ansi.StringWidth(prefix)
	messageWidth := m.tableWidth() - 4 - prefixWidth
	if messageWidth < 1 {
		messageWidth = 1
	}

	message := strings.ReplaceAll(entry.Message, "\n", " ↳ ")
	wrapped := ansi.Hardwrap(message, messageWidth, true)
	lines := strings.Split(wrapped, "\n")
	if len(lines) == 0 {
		return []string{prefix}
	}

	result := make([]string, 0, len(lines))
	for index, line := range lines {
		if index == 0 {
			result = append(result, prefix+line)
		} else {
			result = append(result, strings.Repeat(" ", prefixWidth)+line)
		}
	}
	return result
}

func (m listModel) View() tea.View {
	width := m.tableWidth()
	margin := strings.Repeat(" ", m.tableMargin())
	var output strings.Builder
	for _, line := range m.counterGrid() {
		output.WriteString(margin)
		output.WriteString(line)
		output.WriteByte('\n')
	}

	bodyHeight := m.bodyHeight()
	end := m.offset + bodyHeight
	if end > len(m.body) {
		end = len(m.body)
	}
	for lineIndex := m.offset; lineIndex < end; lineIndex++ {
		line := m.body[lineIndex]
		if line.divider {
			output.WriteString(margin)
			output.WriteString(horizontalBorder("├", "─", "┤", width-2))
			output.WriteByte('\n')
			continue
		}

		innerWidth := width - 4
		lineWidth := ansi.StringWidth(line.content)
		padding := innerWidth - lineWidth
		if padding < 0 {
			padding = 0
		}
		output.WriteString(margin)
		output.WriteString("│")
		if line.entryPosition >= 0 && line.entryPosition == m.cursor {
			output.WriteString("\x1b[7m ")
			output.WriteString(line.content)
			output.WriteString(strings.Repeat(" ", padding+1))
			output.WriteString("\x1b[0m│\n")
			continue
		}

		output.WriteString(" ")
		level := ""
		if line.entryPosition >= 0 {
			entry := m.entries[m.filtered[line.entryPosition]]
			level = entry.Level
		}
		output.WriteString(colorLevel(level))
		output.WriteString(line.content)
		output.WriteString("\x1b[0m")
		output.WriteString(strings.Repeat(" ", padding))
		output.WriteString(" │\n")
	}
	for lineIndex := end - m.offset; lineIndex < bodyHeight; lineIndex++ {
		output.WriteString(margin)
		output.WriteString("│")
		output.WriteString(strings.Repeat(" ", width-2))
		output.WriteString("│\n")
	}

	output.WriteString(margin)
	output.WriteString(horizontalBorder("├", "─", "┤", width-2))
	output.WriteByte('\n')
	footer := m.footerText()
	footerWidth := width - 4
	footer = ansi.Truncate(footer, footerWidth, "…")
	output.WriteString(margin)
	output.WriteString("│ ")
	output.WriteString(footer)
	output.WriteString(strings.Repeat(" ", max(0, footerWidth-ansi.StringWidth(footer))))
	output.WriteString(" │\n")
	output.WriteString(margin)
	output.WriteString(horizontalBorder("└", "─", "┘", width-2))

	return tea.NewView(output.String())
}

func (m listModel) counterGrid() []string {
	tokens, columns, cellWidth, _ := m.counterLayout()
	segments := make([]int, columns)
	for column := range segments {
		segments[column] = cellWidth
	}
	rows := make([][]counterToken, 0, (len(tokens)+columns-1)/columns)
	for start := 0; start < len(tokens); start += columns {
		end := min(start+columns, len(tokens))
		rows = append(rows, tokens[start:end])
	}

	lines := make([]string, 0, len(rows)*2+1)
	for rowIndex, row := range rows {
		if rowIndex == 0 {
			lines = append(lines, borderWithSegments("┌", "┬", "┐", segments))
		} else {
			lines = append(lines, borderWithSegments("├", "┼", "┤", segments))
		}

		var content strings.Builder
		content.WriteString("│")
		for column := range segments {
			text := ""
			category := ""
			if column < len(row) {
				text = row[column].text
				category = row[column].category
			}
			contentWidth := cellWidth
			if contentWidth < 0 {
				contentWidth = 0
			}
			text = ansi.Truncate(text, contentWidth, "…")
			textWidth := ansi.StringWidth(text)
			leftPadding := max(0, (contentWidth-textWidth)/2)
			rightPadding := max(0, contentWidth-textWidth-leftPadding)
			content.WriteString(strings.Repeat(" ", leftPadding))
			content.WriteString(colorLevel(category))
			content.WriteString(text)
			content.WriteString("\x1b[0m")
			content.WriteString(strings.Repeat(" ", rightPadding))
			content.WriteRune('│')
		}
		lines = append(lines, content.String())
	}
	lines = append(lines, borderWithSegments("├", "┴", "┤", segments))
	return lines
}

func (m listModel) counterLayout() ([]counterToken, int, int, int) {
	tokens := make([]counterToken, 0, len(counterCategories))
	maxTextWidth := 0
	for _, category := range counterCategories {
		text := category + ": " + strconv.Itoa(m.counts[category])
		tokens = append(tokens, counterToken{category: category, text: text})
		maxTextWidth = max(maxTextWidth, ansi.StringWidth(text))
	}

	width := m.terminalWidth()
	columns := 1
	for candidate := len(tokens); candidate > 1; candidate-- {
		if len(tokens)%candidate != 0 {
			continue
		}
		segmentTotal := width - candidate - 1
		if segmentTotal/candidate >= maxTextWidth+2 {
			columns = candidate
			break
		}
	}
	cellWidth := max(0, (width-columns-1)/columns)
	tableWidth := columns*cellWidth + columns + 1
	return tokens, columns, cellWidth, tableWidth
}

func (m listModel) footerText() string {
	switch {
	case m.searching:
		return "/" + m.query + "▏  Enter: manter  Esc: limpar"
	case m.query != "":
		return "/" + m.query + "  (/ editar · Esc limpar)"
	default:
		return "/ buscar  ↑/↓ navegar  PgUp/PgDown página  q sair"
	}
}

func (m listModel) tableWidth() int {
	_, _, _, width := m.counterLayout()
	return width
}

func (m listModel) tableMargin() int {
	return max(0, (m.terminalWidth()-m.tableWidth())/2)
}

func (m listModel) terminalWidth() int {
	if m.width < 12 {
		return 12
	}
	return m.width
}

func (m listModel) bodyHeight() int {
	if m.height <= 0 {
		return 12
	}
	available := m.height - len(m.counterGrid()) - 3 // footer divider, footer, and bottom border
	if available < 1 {
		return 1
	}
	return available
}

func (m *listModel) movePage(direction int) {
	if len(m.body) == 0 {
		return
	}
	m.offset += direction * m.bodyHeight()
	maxOffset := max(0, len(m.body)-m.bodyHeight())
	m.offset = min(max(m.offset, 0), maxOffset)
	if position := m.recordAtLine(m.offset); position >= 0 {
		m.cursor = position
	}
}

func (m listModel) recordAtLine(line int) int {
	for index := line; index < len(m.body); index++ {
		if m.body[index].entryPosition >= 0 {
			return m.body[index].entryPosition
		}
	}
	for index := line - 1; index >= 0; index-- {
		if m.body[index].entryPosition >= 0 {
			return m.body[index].entryPosition
		}
	}
	return -1
}

func (m *listModel) keepCursorVisible() {
	if len(m.filtered) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	height := m.bodyHeight()
	start := m.recordStart[m.cursor]
	end := m.recordEnd[m.cursor]
	if end <= m.offset {
		m.offset = start
	} else if start >= m.offset+height {
		rowHeight := end - start
		if rowHeight <= height {
			m.offset = end - height
		} else {
			m.offset = start
		}
	}
	maxOffset := max(0, len(m.body)-height)
	m.offset = min(max(m.offset, 0), maxOffset)
}

func borderWithSegments(left, join, right string, segments []int) string {
	var border strings.Builder
	border.WriteString(left)
	for index, width := range segments {
		border.WriteString(strings.Repeat("─", max(0, width)))
		if index < len(segments)-1 {
			border.WriteString(join)
		}
	}
	border.WriteString(right)
	return border.String()
}

func horizontalBorder(left, fill, right string, insideWidth int) string {
	return left + strings.Repeat(fill, max(0, insideWidth)) + right
}

func colorLevel(level string) string {
	switch logs.NormalizeLevel(level) {
	case "FATAL":
		return "\x1b[38;5;129m"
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
		return "\x1b[90m"
	}
}
