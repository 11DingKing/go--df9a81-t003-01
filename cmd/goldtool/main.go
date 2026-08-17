package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/goldtool/goldtool/internal/reconcile"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return fmt.Errorf("no command provided")
	}
	switch args[0] {
	case "run":
		return runWith(args[1:], reconcile.ModeReal)
	case "preview":
		return runWith(args[1:], reconcile.ModeDryRun)
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func runWith(rest []string, mode reconcile.Mode) error {
	fs := flag.NewFlagSet(string(mode), flag.ContinueOnError)
	input := fs.String("input", "", "directory containing trade-in document JSON files")
	configPath := fs.String("config", "", "path to configuration JSON file")
	output := fs.String("out", "./out", "output directory")
	stateDir := fs.String("state", "./state", "state directory for idempotency and resume")
	workers := fs.Int("workers", 0, "number of worker goroutines (0 = NumCPU)")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if *input == "" || *configPath == "" {
		return fmt.Errorf("--input and --config are required")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	rep, err := reconcile.Run(ctx, reconcile.Options{
		InputDir:   *input,
		ConfigPath: *configPath,
		OutputDir:  *output,
		StateDir:   *stateDir,
		Mode:       mode,
		Workers:    *workers,
	})
	if rep != nil {
		b, _ := json.MarshalIndent(rep.Summary, "", "  ")
		fmt.Fprintln(os.Stdout, string(b))
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "done")
	return nil
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `goldtool - gold jewelry trade-in reconciliation & compliance tool

Usage:
  goldtool run     --input <dir> --config <file> [--out <dir>] [--state <dir>] [--workers N]
  goldtool preview --input <dir> --config <file> [--out <dir>] [--state <dir>] [--workers N]

Commands:
  run       Process documents and write the formal ledger/reports (marks batch entered).
  preview   Dry-run mode: compute results and write to <out>/preview without formal entry.

Flags:
  --input   directory with trade-in document JSON files (required)
  --config  path to configuration JSON file (required)
  --out     output directory (default ./out)
  --state   state directory for idempotency/resume (default ./state)
  --workers number of worker goroutines (default NumCPU)`)
}
