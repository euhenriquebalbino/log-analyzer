package logs

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

type Entry struct {
	ID        int
	Timestamp string
	Level     string
	Message   string
	Source    string
}

var (
	fabricLine = regexp.MustCompile(`^\[([^\]]+)\]\s+\[[^/\]]+/([^\]]+)\](?:\s+\([^)]*\))?:\s*(.*)$`)
	isoLine    = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2}))\s+([[:alpha:]_]+)\s+(.*)$`)
)

var weekdaysShortPT = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}

func ReadEntries(path string) ([]Entry, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	return parseEntries(string(content)), nil
}

func parseEntries(content string) []Entry {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	entries := make([]Entry, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if line == "" && len(entries) == 0 && content == "" {
			continue
		}

		if matches := fabricLine.FindStringSubmatch(line); matches != nil {
			entries = append(entries, Entry{
				ID:        len(entries) + 1,
				Source:    line,
				Timestamp: matches[1],
				Level:     strings.TrimSpace(matches[2]),
				Message:   matches[3],
			})
			continue
		}

		if matches := isoLine.FindStringSubmatch(line); matches != nil {
			entry := Entry{
				ID:        len(entries) + 1,
				Source:    line,
				Timestamp: matches[1],
				Level:     strings.TrimSpace(matches[2]),
				Message:   matches[3],
			}
			entries = append(entries, entry)
			continue
		}

		if len(entries) == 0 {
			entries = append(entries, Entry{ID: 1, Message: line, Source: line})
			continue
		}
		last := &entries[len(entries)-1]
		last.Message += "\n" + line
		last.Source += "\n" + line
	}

	return entries
}

func PlainEntry(entry Entry, idWidth int) string {
	timestamp := entry.DisplayTimestamp()
	level := entry.VisibleLevel()
	prefix := fmt.Sprintf("%*d  %s  %-8s ", idWidth, entry.ID, timestamp, level)
	return prefix + strings.ReplaceAll(entry.Message, "\n", "\n"+strings.Repeat(" ", len(prefix)))
}

func (entry Entry) DisplayTimestamp() string {
	if entry.Timestamp == "" {
		return "—"
	}
	if timestamp, err := time.Parse(time.RFC3339Nano, entry.Timestamp); err == nil {
		weekday := weekdaysShortPT[timestamp.Weekday()]
		return weekday + " " + timestamp.Format("2006-01-02 15:04:05.999999999Z07:00")
	}
	return entry.Timestamp
}

func NormalizeLevel(level string) string {
	value := strings.ToUpper(strings.TrimSpace(level))
	switch value {
	case "FATAL", "CRITICAL", "CRIT", "PANIC":
		return "FATAL"
	case "ERROR", "ERR":
		return "ERROR"
	case "WARN", "WARNING":
		return "WARN"
	case "INFO", "INFORMATION", "NOTICE":
		return "INFO"
	case "DEBUG":
		return "DEBUG"
	case "TRACE", "VERBOSE":
		return "TRACE"
	case "SUCCESS", "SUCCEEDED", "OK":
		return "SUCCESS"
	default:
		return ""
	}
}

func CounterCategory(level string) string {
	normalized := NormalizeLevel(level)
	switch normalized {
	case "FATAL", "ERROR", "WARN", "INFO", "DEBUG":
		return normalized
	default:
		return "OUTROS"
	}
}

func FilterEntries(entries []Entry, categories map[string]struct{}) []Entry {
	if len(categories) == 0 {
		return entries
	}

	filtered := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if _, ok := categories[CounterCategory(entry.Level)]; ok {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

func (entry Entry) VisibleLevel() string {
	if entry.Level != "" {
		return entry.Level
	}
	return "—"
}
