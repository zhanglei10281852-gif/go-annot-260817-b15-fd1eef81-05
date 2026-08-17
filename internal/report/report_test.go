package report

import (
	"strings"
	"testing"

	"evsim/internal/model"
)

func sampleRecords() []model.CountryRecord {
	return []model.CountryRecord{
		{Country: "France", BEVRegistrations: 100000, HEVRegistrations: 200000, ICERegistrations: 700000,
			DomesticProduction: 500000, DomesticShare: 0.5, Employment: 100000, GovFunding: 1000000},
		{Country: "Germany", BEVRegistrations: 200000, HEVRegistrations: 300000, ICERegistrations: 500000,
			DomesticProduction: 800000, DomesticShare: 0.7, Employment: 200000, GovFunding: 2000000},
	}
}

func sampleMetrics() []model.BaseMetrics {
	return []model.BaseMetrics{
		{Country: "France", PenetrationRate: 0.1, ProductionShare: 0.5, TotalRegistrations: 1000000, DomesticBEVProd: 50000},
		{Country: "Germany", PenetrationRate: 0.2, ProductionShare: 0.7, TotalRegistrations: 1000000, DomesticBEVProd: 160000},
	}
}

func sampleYearResults() [][]model.YearResult {
	return [][]model.YearResult{
		{
			{Country: "France", Year: 2026, Penetration: 0.115, BEVProduction: 57500,
				ProductionEmployment: 6000, InvestmentEmployment: 8, TotalEmployment: 106008, EmploymentDelta: 6008},
			{Country: "Germany", Year: 2026, Penetration: 0.23, BEVProduction: 184000,
				ProductionEmployment: 19200, InvestmentEmployment: 16, TotalEmployment: 219216, EmploymentDelta: 19216},
		},
	}
}

func TestAggregate(t *testing.T) {
	records := sampleRecords()
	metrics := sampleMetrics()
	years := sampleYearResults()
	p := model.ScenarioParams{StartYear: 2025, YearsToSimulate: 1}

	summaries := Aggregate(records, metrics, years, p)
	if len(summaries) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(summaries))
	}
	france := summaries[0]
	if france.Country != "France" {
		t.Errorf("expected France, got %s", france.Country)
	}
	if france.FinalPenetration != 0.115 {
		t.Errorf("final penetration = %v, want 0.115", france.FinalPenetration)
	}
	if france.FinalEmployment != 106008 {
		t.Errorf("final employment = %v, want 106008", france.FinalEmployment)
	}
}

func TestCompare(t *testing.T) {
	records := sampleRecords()
	metrics := sampleMetrics()
	years := sampleYearResults()
	p := model.ScenarioParams{StartYear: 2025, YearsToSimulate: 1}

	summaries := Aggregate(records, metrics, years, p)
	comp := Compare(summaries, []string{"France", "Germany"}, p)

	if len(comp.Rankings) != 2 {
		t.Fatalf("expected 2 rankings, got %d", len(comp.Rankings))
	}
	if comp.Rankings[0].Country != "Germany" {
		t.Errorf("top-ranked country should be Germany (higher delta), got %s", comp.Rankings[0].Country)
	}
	if comp.Spread <= 0 {
		t.Error("spread should be positive")
	}
}

func TestGenerateTable(t *testing.T) {
	records := sampleRecords()
	metrics := sampleMetrics()
	years := sampleYearResults()
	p := model.ScenarioParams{StartYear: 2025, YearsToSimulate: 1}

	summaries := Aggregate(records, metrics, years, p)
	table := GenerateTable(summaries)

	lines := strings.Split(strings.TrimSpace(table), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 countries), got %d", len(lines))
	}
	if !strings.Contains(lines[0], "country") {
		t.Error("header should contain 'country'")
	}
	if !strings.Contains(lines[1], "France") {
		t.Error("second line should contain France")
	}
}

func TestGenerateYearTable(t *testing.T) {
	years := sampleYearResults()
	table := GenerateYearTable(years)

	lines := strings.Split(strings.TrimSpace(table), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
}

func TestGenerateComparison(t *testing.T) {
	records := sampleRecords()
	metrics := sampleMetrics()
	years := sampleYearResults()
	p := model.ScenarioParams{StartYear: 2025, YearsToSimulate: 1}

	summaries := Aggregate(records, metrics, years, p)
	comp := Compare(summaries, []string{"France", "Germany"}, p)
	text := GenerateComparison(comp)

	if !strings.Contains(text, "Comparison Summary") {
		t.Error("comparison text should contain 'Comparison Summary'")
	}
	if !strings.Contains(text, "Max employment delta") {
		t.Error("comparison text should contain max delta")
	}
}
