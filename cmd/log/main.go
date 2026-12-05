package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/euhenriquebalbino/log-analyzer/internal/logs"
	"github.com/euhenriquebalbino/log-analyzer/internal/tui"
)

const usage = "usage: log <file> [--fatal] [--error] [--warn] [--info] [--debug] [--others]"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "log:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout *os.File) error {
	path, categories, err := parseArgs(args)
	if err != nil {
		return err
	}

	entries, err := logs.ReadEntries(path)
	if err != nil {
		return err
	}

	info, err := stdout.Stat()
	if err != nil {
		return fmt.Errorf("inspect output: %w", err)
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return printEntries(stdout, logs.FilterEntries(entries, categories))
	}

	if !isTerminal(os.Stdin) {
		return fmt.Errorf("interactive navigation requires a terminal; redirect output to print the log")
	}

	return tui.Run(entries, categories, stdout)
}

func parseArgs(args []string) (string, map[string]struct{}, error) {
	flagCategories := map[string]string{
		"--fatal":  "FATAL",
		"--error":  "ERROR",
		"--warn":   "WARN",
		"--info":   "INFO",
		"--debug":  "DEBUG",
		"--others": "OUTROS",
	}
	categories := make(map[string]struct{})
	path := ""
	positionalOnly := false

	for _, arg := range args {
		if !positionalOnly && arg == "--" {
			positionalOnly = true
			continue
		}
		if !positionalOnly {
			if category, ok := flagCategories[arg]; ok {
				categories[category] = struct{}{}
				continue
			}
			if strings.HasPrefix(arg, "-") {
				return "", nil, fmt.Errorf("unknown flag %q\n%s", arg, usage)
			}
		}
		if path != "" {
			return "", nil, fmt.Errorf("only one log file may be specified\n%s", usage)
		}
		path = arg
	}

	if path == "" {
		return "", nil, fmt.Errorf("%s", usage)
	}
	return path, categories, nil
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func printEntries(out *os.File, entries []logs.Entry) error {
	idWidth := len(strconv.Itoa(len(entries)))
	for _, entry := range entries {
		if _, err := fmt.Fprintln(out, logs.PlainEntry(entry, idWidth)); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
	}
	return nil
}
