package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evsim/internal/model"
	"evsim/internal/store"
)

const testCSV = `country,bev_registrations,hev_registrations,ice_registrations,domestic_production,domestic_share,employment,gov_funding
France,165000,320000,1100000,1400000,0.62,220000,9700000000
Germany,450000,650000,2200000,3700000,0.68,780000,6300000000
Italy,95000,215000,980000,670000,0.41,165000,8100000000
Spain,70000,145000,650000,540000,0.48,120000,4100000000
`

func setupPipeline(t *testing.T) (inputPath, configPath, outputDir, ckptDir string) {
	t.Helper()
	dir := t.TempDir()
	inputPath = filepath.Join(dir, "data.csv")
	if err := os.WriteFile(inputPath, []byte(testCSV), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	p := model.DefaultScenario()
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	configPath = filepath.Join(dir, "scenario.json")
	if err := os.WriteFile(configPath, raw, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	outputDir = filepath.Join(dir, "output")
	ckptDir = filepath.Join(dir, "checkpoints")
	return
}

// TestPipelineFullRun verifies the complete pipeline produces output files.
func TestPipelineFullRun(t *testing.T) {
	inputPath, configPath, outputDir, ckptDir := setupPipeline(t)

	st, err := store.New(ckptDir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}

	p := New(st, inputPath, configPath, outputDir)
	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, name := range []string{"year_results.csv", "summary.csv", "comparison.txt"} {
		path := filepath.Join(outputDir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("output file %s not created: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("output file %s is empty", name)
		}
	}

	if !st.Has(StepReported) {
		t.Error("final checkpoint should exist")
	}
}

// TestPipelineResume verifies that deleting a mid-pipeline checkpoint and
// rerunning produces the same output (resume from earlier checkpoint).
func TestPipelineResume(t *testing.T) {
	inputPath, configPath, outputDir, ckptDir := setupPipeline(t)

	st, err := store.New(ckptDir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}

	p := New(st, inputPath, configPath, outputDir)
	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	// Capture the original output
	origSummary, _ := os.ReadFile(filepath.Join(outputDir, "summary.csv"))
	origComparison, _ := os.ReadFile(filepath.Join(outputDir, "comparison.txt"))

	// Delete a mid-pipeline checkpoint to simulate interruption
	for _, step := range []string{"05_sim_year_03", "05_sim_year_04", "05_sim_year_05", "06_aggregated", "07_compared", "08_reported"} {
		ckptPath := filepath.Join(ckptDir, "checkpoint_"+step+".json")
		_ = os.Remove(ckptPath)
	}

	// Rerun — should resume from year 2 and recompute year 3+
	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("resume Run: %v", err)
	}

	// Output should be identical
	newSummary, _ := os.ReadFile(filepath.Join(outputDir, "summary.csv"))
	newComparison, _ := os.ReadFile(filepath.Join(outputDir, "comparison.txt"))

	if string(origSummary) != string(newSummary) {
		t.Error("summary output differs after resume — results must be identical")
	}
	if string(origComparison) != string(newComparison) {
		t.Error("comparison output differs after resume — results must be identical")
	}
}

// TestPipelineIdempotency verifies that two clean runs produce identical output.
func TestPipelineIdempotency(t *testing.T) {
	inputPath, configPath, _, ckptDir := setupPipeline(t)
	dir := filepath.Dir(inputPath)

	// First clean run
	st1, _ := store.New(ckptDir)
	st1.Clean()
	out1Dir := filepath.Join(dir, "out1")
	p1 := New(st1, inputPath, configPath, out1Dir)
	if err := p1.Run(context.Background()); err != nil {
		t.Fatalf("first run: %v", err)
	}
	out1, _ := os.ReadFile(filepath.Join(out1Dir, "summary.csv"))

	// Second clean run
	st2, _ := store.New(ckptDir)
	st2.Clean()
	out2Dir := filepath.Join(dir, "out2")
	p2 := New(st2, inputPath, configPath, out2Dir)
	if err := p2.Run(context.Background()); err != nil {
		t.Fatalf("second run: %v", err)
	}
	out2, _ := os.ReadFile(filepath.Join(out2Dir, "summary.csv"))

	if string(out1) != string(out2) {
		t.Error("two clean runs produced different results — must be identical")
	}
}

// TestPipelineResumeSkipsCompletedSteps verifies that a rerun with all
// checkpoints in place skips recomputation (idempotent no-op).
func TestPipelineResumeSkipsCompletedSteps(t *testing.T) {
	inputPath, configPath, outputDir, ckptDir := setupPipeline(t)

	st, _ := store.New(ckptDir)
	p := New(st, inputPath, configPath, outputDir)

	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	// All checkpoints exist — second run should be a no-op
	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("second Run: %v", err)
	}

	if !st.Has(StepReported) {
		t.Error("final checkpoint should still exist")
	}
}

func TestReportFailureLeavesNoTemporaryFiles(t *testing.T) {
	inputPath, configPath, outputDir, ckptDir := setupPipeline(t)
	st, err := store.New(ckptDir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("create output directory: %v", err)
	}
	for _, name := range []string{"year_results.csv", "summary.csv", "comparison.txt"} {
		if err := os.Mkdir(filepath.Join(outputDir, name), 0o755); err != nil {
			t.Fatalf("create output obstruction %s: %v", name, err)
		}
	}

	p := New(st, inputPath, configPath, outputDir)
	if err := p.Run(context.Background()); err == nil {
		t.Fatal("Run should fail while output paths are unavailable")
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("read output directory: %v", err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("temporary output left after failed report: %s", entry.Name())
		}
	}
}
