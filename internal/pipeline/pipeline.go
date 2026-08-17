// Package pipeline orchestrates the full simulation: parse → validate →
// configure → compute base metrics → simulate each year → aggregate → compare
// → report. Each step checkpoints its intermediate result so that a rerun
// after interruption resumes from the latest completed step rather than
// starting over.
package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"evsim/internal/compute"
	"evsim/internal/config"
	"evsim/internal/model"
	"evsim/internal/parser"
	"evsim/internal/report"
	"evsim/internal/store"
	"evsim/internal/validator"
)

// Pipeline step name constants. The numeric prefix guarantees alphabetical
// ordering matches chronological order.
const (
	StepParsed      = "01_parsed"
	StepValidated   = "02_validated"
	StepConfigured  = "03_configured"
	StepBaseMetrics = "04_base_metrics"
	StepSimYearFmt  = "05_sim_year_%02d"
	StepAggregated  = "06_aggregated"
	StepCompared    = "07_compared"
	StepReported    = "08_reported"
)

// Pipeline ties together all stages and manages checkpoint/resume logic.
type Pipeline struct {
	store          *store.Store
	inputPath      string
	configPath     string
	outputDir      string
	focusCountries []string
}

// New creates a Pipeline with the given paths.
func New(s *store.Store, inputPath, configPath, outputDir string) *Pipeline {
	return &Pipeline{
		store:          s,
		inputPath:      inputPath,
		configPath:     configPath,
		outputDir:      outputDir,
		focusCountries: report.FocusCountries,
	}
}

// SetFocusCountries overrides the default focus countries for comparison.
func (p *Pipeline) SetFocusCountries(countries []string) {
	p.focusCountries = append([]string(nil), countries...)
}

// Run executes the full pipeline, resuming from the latest checkpoint if one
// exists. The context allows cancellation of the simulation stage.
func (p *Pipeline) Run(ctx context.Context) error {
	if err := os.MkdirAll(p.outputDir, 0o755); err != nil {
		return fmt.Errorf("pipeline: mkdir output %s: %w", p.outputDir, err)
	}

	// Step 1: Parse
	records, err := p.parseStep()
	if err != nil {
		return err
	}

	// Step 2: Validate
	validated, err := p.validateStep(records)
	if err != nil {
		return err
	}

	// Step 3: Configure
	params, err := p.configStep()
	if err != nil {
		return err
	}

	// Step 4: Base metrics
	metrics, err := p.baseMetricsStep(validated)
	if err != nil {
		return err
	}

	// Step 5: Simulate each year (per-year checkpoint)
	allYears, err := p.simulateStep(ctx, validated, metrics, params)
	if err != nil {
		return err
	}

	// Step 6: Aggregate
	summaries, err := p.aggregateStep(validated, metrics, allYears, params)
	if err != nil {
		return err
	}

	// Step 7: Compare
	comparison, err := p.compareStep(summaries, params)
	if err != nil {
		return err
	}

	// Step 8: Report
	return p.reportStep(allYears, summaries, comparison)
}

// parseStep loads or computes the parsed records.
func (p *Pipeline) parseStep() ([]model.CountryRecord, error) {
	if p.store.Has(StepParsed) {
		var records []model.CountryRecord
		if err := p.store.Load(StepParsed, &records); err != nil {
			return nil, err
		}
		return records, nil
	}
	records, err := parser.ParseCSV(p.inputPath)
	if err != nil {
		return nil, err
	}
	if err := p.store.Save(StepParsed, records); err != nil {
		return nil, err
	}
	return records, nil
}

// validateStep loads or computes validated records.
func (p *Pipeline) validateStep(records []model.CountryRecord) ([]model.CountryRecord, error) {
	if p.store.Has(StepValidated) {
		var v []model.CountryRecord
		if err := p.store.Load(StepValidated, &v); err != nil {
			return nil, err
		}
		return v, nil
	}
	v, err := validator.Validate(records)
	if err != nil {
		return nil, err
	}
	if err := p.store.Save(StepValidated, v); err != nil {
		return nil, err
	}
	return v, nil
}

// configStep loads or computes the scenario parameters.
func (p *Pipeline) configStep() (model.ScenarioParams, error) {
	if p.store.Has(StepConfigured) {
		var params model.ScenarioParams
		if err := p.store.Load(StepConfigured, &params); err != nil {
			return model.ScenarioParams{}, err
		}
		return params, nil
	}
	params, err := config.Load(p.configPath)
	if err != nil {
		return model.ScenarioParams{}, err
	}
	if err := config.ValidateOrAbort(p.configPath, params); err != nil {
		return model.ScenarioParams{}, err
	}
	if err := p.store.Save(StepConfigured, params); err != nil {
		return model.ScenarioParams{}, err
	}
	return params, nil
}

// baseMetricsStep loads or computes base-year metrics.
func (p *Pipeline) baseMetricsStep(records []model.CountryRecord) ([]model.BaseMetrics, error) {
	if p.store.Has(StepBaseMetrics) {
		var m []model.BaseMetrics
		if err := p.store.Load(StepBaseMetrics, &m); err != nil {
			return nil, err
		}
		return m, nil
	}
	m, err := compute.ComputeAllBaseMetrics(records)
	if err != nil {
		return nil, err
	}
	if err := p.store.Save(StepBaseMetrics, m); err != nil {
		return nil, err
	}
	return m, nil
}

// simulateStep runs the multi-year simulation with per-year checkpoints.
func (p *Pipeline) simulateStep(ctx context.Context, records []model.CountryRecord, metrics []model.BaseMetrics, params model.ScenarioParams) ([][]model.YearResult, error) {
	allYears := make([][]model.YearResult, 0, params.YearsToSimulate)

	for y := 1; y <= params.YearsToSimulate; y++ {
		stepName := fmt.Sprintf(StepSimYearFmt, y)
		if p.store.Has(stepName) {
			var yr []model.YearResult
			if err := p.store.Load(stepName, &yr); err != nil {
				return nil, err
			}
			allYears = append(allYears, yr)
			continue
		}

		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("pipeline: cancelled at year %d: %w", y, err)
		}

		results, err := compute.SimulateAllCountries(ctx, records, metrics, params, y)
		if err != nil {
			return nil, err
		}
		if err := p.store.Save(stepName, results); err != nil {
			return nil, err
		}
		allYears = append(allYears, results)
	}
	return allYears, nil
}

// aggregateStep loads or computes the aggregated summaries.
func (p *Pipeline) aggregateStep(records []model.CountryRecord, metrics []model.BaseMetrics, allYears [][]model.YearResult, params model.ScenarioParams) ([]model.CountrySummary, error) {
	if p.store.Has(StepAggregated) {
		var s []model.CountrySummary
		if err := p.store.Load(StepAggregated, &s); err != nil {
			return nil, err
		}
		return s, nil
	}
	s := report.Aggregate(records, metrics, allYears, params)
	if err := p.store.Save(StepAggregated, s); err != nil {
		return nil, err
	}
	return s, nil
}

// compareStep loads or computes the comparison.
func (p *Pipeline) compareStep(summaries []model.CountrySummary, params model.ScenarioParams) (model.Comparison, error) {
	if p.store.Has(StepCompared) {
		var c model.Comparison
		if err := p.store.Load(StepCompared, &c); err != nil {
			return model.Comparison{}, err
		}
		return c, nil
	}
	c := report.Compare(summaries, p.focusCountries, params)
	if err := p.store.Save(StepCompared, c); err != nil {
		return model.Comparison{}, err
	}
	return c, nil
}

// reportStep writes the final output files. This is always re-executed to
// ensure the latest output is on disk, but the underlying data comes from
// earlier checkpoints.
func (p *Pipeline) reportStep(allYears [][]model.YearResult, summaries []model.CountrySummary, comparison model.Comparison) error {
	yearTable := report.GenerateYearTable(allYears)
	summaryTable := report.GenerateTable(summaries)
	comparisonText := report.GenerateComparison(comparison)

	files := map[string]string{
		"year_results.csv": yearTable,
		"summary.csv":      summaryTable,
		"comparison.txt":   comparisonText,
	}
	for name, content := range files {
		path := filepath.Join(p.outputDir, name)
		if err := atomicWriteFile(path, content); err != nil {
			return fmt.Errorf("pipeline: write %s: %w", name, err)
		}
	}

	checkpoint := map[string]any{
		"output_files": mapKeys(files),
		"step":         StepReported,
		"status":       "completed",
	}
	return p.store.Save(StepReported, checkpoint)
}

func mapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// atomicWriteFile writes content to a temp file then renames, ensuring the
// output file is never partially written.
func atomicWriteFile(path, content string) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return err
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, path)
}
