package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/euhenriquebalbino/log-analyzer/internal/logs"
	"github.com/euhenriquebalbino/log-analyzer/internal/tui"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "log:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout *os.File) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: log <file>")
	}

	entries, err := logs.ReadEntries(args[0])
	if err != nil {
		return err
	}

	info, err := stdout.Stat()
	if err != nil {
		return fmt.Errorf("inspect output: %w", err)
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return printEntries(stdout, entries)
	}

	if !isTerminal(os.Stdin) {
		return fmt.Errorf("interactive navigation requires a terminal; redirect output to print the log")
	}

	return tui.Run(entries, stdout)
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
