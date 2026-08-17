// Command evsim is a local command-line tool that quantifies the production
// and employment reallocation effects of electrification transition across
// European countries, providing decision support for subsidy and investment
// site selection.
//
// Usage:
//
//	evsim -input data.csv -config scenario.json -output results/
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"evsim/internal/pipeline"
	"evsim/internal/store"
)

func main() {
	inputPath := flag.String("input", "", "path to the input CSV data file (required)")
	configPath := flag.String("config", "", "path to the scenario config JSON file (required)")
	outputDir := flag.String("output", "output", "directory for result files")
	checkpointDir := flag.String("checkpoints", "checkpoints", "directory for intermediate checkpoint files")
	clean := flag.Bool("clean", false, "remove existing checkpoints before running (full recompute)")
	flag.Parse()

	if *inputPath == "" || *configPath == "" {
		fmt.Fprintln(os.Stderr, "error: -input and -config are required")
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*inputPath, *configPath, *outputDir, *checkpointDir, *clean); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(inputPath, configPath, outputDir, checkpointDir string, clean bool) error {
	st, err := store.New(checkpointDir)
	if err != nil {
		return err
	}

	if clean {
		if err := st.Clean(); err != nil {
			return fmt.Errorf("clean checkpoints: %w", err)
		}
		fmt.Fprintf(os.Stderr, "cleared checkpoint directory: %s\n", checkpointDir)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	p := pipeline.New(st, inputPath, configPath, outputDir)

	start := time.Now()
	if err := p.Run(ctx); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "simulation complete in %s\n", time.Since(start).Round(time.Millisecond))
	fmt.Fprintf(os.Stderr, "results written to: %s\n", outputDir)
	fmt.Fprintf(os.Stderr, "checkpoints in: %s\n", checkpointDir)
	return nil
}
