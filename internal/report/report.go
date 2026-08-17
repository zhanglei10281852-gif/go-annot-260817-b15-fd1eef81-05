// Package report aggregates per-year simulation results into country
// summaries, produces the horizontal comparison across focus countries, and
// renders the unified output tables and difference summary.
package report

import (
	"fmt"
	"sort"
	"strings"

	"evsim/internal/model"
)

// FocusCountries is the default set of countries to compare horizontally.
var FocusCountries = []string{"France", "Germany", "Italy", "Spain"}

// Aggregate builds a CountrySummary for each country from the base metrics and
// the final simulation year.
func Aggregate(records []model.CountryRecord, metrics []model.BaseMetrics, allYears [][]model.YearResult, p model.ScenarioParams) []model.CountrySummary {
	if len(allYears) == 0 {
		return nil
	}
	finalYear := allYears[len(allYears)-1]

	summaries := make([]model.CountrySummary, 0, len(records))
	for i, rec := range records {
		base := metrics[i]
		yr := findResult(finalYear, rec.Country)

		var penDelta float64
		var prodDelta float64
		var empDelta float64
		var empPct float64
		if yr != nil {
			penDelta = yr.Penetration - base.PenetrationRate
			prodDelta = yr.BEVProduction - base.DomesticBEVProd
			empDelta = yr.EmploymentDelta
			if rec.Employment > 0 {
				empPct = empDelta / rec.Employment * 100
			}
		}

		s := model.CountrySummary{
			Country:              rec.Country,
			BasePenetration:      base.PenetrationRate,
			FinalPenetration:     base.PenetrationRate + penDelta,
			PenetrationDelta:     penDelta,
			BaseBEVProduction:    base.DomesticBEVProd,
			FinalBEVProduction:   base.DomesticBEVProd + prodDelta,
			ProductionDelta:      prodDelta,
			BaseEmployment:       rec.Employment,
			FinalEmployment:      rec.Employment + empDelta,
			EmploymentDelta:      empDelta,
			EmploymentPctChange:  empPct,
			ProductionShare:      base.ProductionShare,
			GovFunding:           rec.GovFunding,
			InvestmentEmployment: 0,
		}
		if yr != nil {
			s.FinalEmployment = yr.TotalEmployment
			s.InvestmentEmployment = yr.InvestmentEmployment
		}
		summaries = append(summaries, s)
	}
	return summaries
}

// Compare builds a Comparison across the focus countries for the final year.
func Compare(summaries []model.CountrySummary, focus []string, p model.ScenarioParams) model.Comparison {
	byName := make(map[string]model.CountrySummary, len(summaries))
	for _, s := range summaries {
		byName[s.Country] = s
	}

	var focusSummaries []model.CountrySummary
	for _, c := range focus {
		if s, ok := byName[c]; ok {
			focusSummaries = append(focusSummaries, s)
		}
	}

	sorted := make([]model.CountrySummary, len(focusSummaries))
	copy(sorted, focusSummaries)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].EmploymentDelta > sorted[j].EmploymentDelta
	})

	comp := model.Comparison{
		FocusCountries: focus,
		Year:           p.StartYear + p.YearsToSimulate,
		Rankings:       sorted,
	}

	if len(sorted) > 0 {
		comp.MaxEmploymentDelta = sorted[0]
		comp.MinEmploymentDelta = sorted[len(sorted)-1]
		comp.Spread = sorted[0].EmploymentDelta - sorted[len(sorted)-1].EmploymentDelta
	}
	return comp
}

// GenerateTable renders the unified results table as CSV-formatted text.
func GenerateTable(summaries []model.CountrySummary) string {
	var b strings.Builder
	b.WriteString("country,base_penetration,final_penetration,penetration_delta,")
	b.WriteString("base_bev_production,final_bev_production,production_delta,")
	b.WriteString("base_employment,final_employment,employment_delta,employment_pct_change,")
	b.WriteString("production_share,gov_funding,investment_employment\n")
	for _, s := range summaries {
		fmt.Fprintf(&b, "%s,%.6f,%.6f,%.6f,%.2f,%.2f,%.2f,%.2f,%.2f,%.2f,%.4f,%.6f,%.2f,%.2f\n",
			s.Country, s.BasePenetration, s.FinalPenetration, s.PenetrationDelta,
			s.BaseBEVProduction, s.FinalBEVProduction, s.ProductionDelta,
			s.BaseEmployment, s.FinalEmployment, s.EmploymentDelta, s.EmploymentPctChange,
			s.ProductionShare, s.GovFunding, s.InvestmentEmployment)
	}
	return b.String()
}

// GenerateYearTable renders the year-by-year results as CSV-formatted text.
func GenerateYearTable(allYears [][]model.YearResult) string {
	var b strings.Builder
	b.WriteString("country,year,penetration,bev_production,production_employment,")
	b.WriteString("investment_employment,total_employment,employment_delta\n")
	for _, yearResults := range allYears {
		for _, yr := range yearResults {
			fmt.Fprintf(&b, "%s,%d,%.6f,%.2f,%.2f,%.2f,%.2f,%.2f\n",
				yr.Country, yr.Year, yr.Penetration, yr.BEVProduction,
				yr.ProductionEmployment, yr.InvestmentEmployment,
				yr.TotalEmployment, yr.EmploymentDelta)
		}
	}
	return b.String()
}

// GenerateComparison renders the difference summary for the focus countries.
func GenerateComparison(comp model.Comparison) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Comparison Summary — Focus Countries (Year %d)\n", comp.Year)
	b.WriteString(strings.Repeat("=", 80))
	b.WriteByte('\n')
	fmt.Fprintf(&b, "%-12s %14s %14s %14s %14s %12s\n",
		"Country", "Penetration", "BEVProdDelta", "EmpDelta", "EmpPctChg", "ProdShare")
	b.WriteString(strings.Repeat("-", 80))
	b.WriteByte('\n')
	for _, s := range comp.Rankings {
		fmt.Fprintf(&b, "%-12s %14.6f %14.2f %14.2f %14.4f %12.6f\n",
			s.Country, s.FinalPenetration, s.ProductionDelta,
			s.EmploymentDelta, s.EmploymentPctChange, s.ProductionShare)
	}
	b.WriteString(strings.Repeat("-", 80))
	b.WriteByte('\n')
	if len(comp.Rankings) > 0 {
		fmt.Fprintf(&b, "Max employment delta : %s (%.2f)\n",
			comp.MaxEmploymentDelta.Country, comp.MaxEmploymentDelta.EmploymentDelta)
		fmt.Fprintf(&b, "Min employment delta : %s (%.2f)\n",
			comp.MinEmploymentDelta.Country, comp.MinEmploymentDelta.EmploymentDelta)
		fmt.Fprintf(&b, "Spread               : %.2f\n", comp.Spread)
	}
	return b.String()
}

// findResult returns the YearResult for country, or nil if not found.
func findResult(results []model.YearResult, country string) *model.YearResult {
	for i := range results {
		if results[i].Country == country {
			return &results[i]
		}
	}
	return nil
}
