// Package model defines the core data structures exchanged between the
// parsing, validation, computation, checkpoint and reporting stages of the
// European EV transition simulation pipeline.
package model

import "fmt"

// CountryRecord holds the raw input fields for a single country as parsed
// from the structured data table.
type CountryRecord struct {
	Country            string  `json:"country"`
	BEVRegistrations   float64 `json:"bev_registrations"`   // pure-electric registrations
	HEVRegistrations   float64 `json:"hev_registrations"`   // hybrid registrations
	ICERegistrations   float64 `json:"ice_registrations"`   // internal-combustion registrations
	DomesticProduction float64 `json:"domestic_production"` // domestic production volume
	DomesticShare      float64 `json:"domestic_share"`      // domestic production share [0,1]
	Employment         float64 `json:"employment"`          // automotive employment base
	GovFunding         float64 `json:"gov_funding"`         // government special-program funding
}

// RequiredColumns lists every column header that must be present in the input
// table. Missing any of these is a fatal error.
var RequiredColumns = []string{
	"country",
	"bev_registrations",
	"hev_registrations",
	"ice_registrations",
	"domestic_production",
	"domestic_share",
	"employment",
	"gov_funding",
}

// ScenarioParams holds the configurable scenario parameters that drive the
// multi-year numerical simulation.
type ScenarioParams struct {
	PenetrationGrowthRate float64 `json:"penetration_growth_rate"` // annual penetration growth rate
	EmploymentPerVehicle  float64 `json:"employment_per_vehicle"`  // jobs per BEV produced
	InvestmentElasticity  float64 `json:"investment_elasticity"`   // jobs per unit of gov funding
	StartYear             int     `json:"start_year"`
	YearsToSimulate       int     `json:"years_to_simulate"`
	MaxPenetration        float64 `json:"max_penetration"`
}

// DefaultScenario returns a baseline parameter set that callers can override.
func DefaultScenario() ScenarioParams {
	return ScenarioParams{
		PenetrationGrowthRate: 0.15,
		EmploymentPerVehicle:  0.8,
		InvestmentElasticity:  0.000008,
		StartYear:             2025,
		YearsToSimulate:       5,
		MaxPenetration:        0.95,
	}
}

// ParamRanges defines the inclusive legal interval for every scenario
// parameter. Values outside these intervals are rejected during validation.
type ParamRange struct {
	Min float64
	Max float64
}

// ParamRanges maps each scalar parameter name to its legal interval.
var ParamRanges = map[string]ParamRange{
	"penetration_growth_rate": {Min: 0, Max: 1},
	"employment_per_vehicle":  {Min: 0, Max: 10},
	"investment_elasticity":   {Min: 0, Max: 1},
	"start_year":              {Min: 2000, Max: 2100},
	"years_to_simulate":       {Min: 1, Max: 50},
	"max_penetration":         {Min: 0, Max: 1},
}

// BaseMetrics holds the derived base-year metrics for one country.
type BaseMetrics struct {
	Country            string  `json:"country"`
	PenetrationRate    float64 `json:"penetration_rate"` // BEV / total registrations
	ProductionShare    float64 `json:"production_share"` // domestic share of market
	TotalRegistrations float64 `json:"total_registrations"`
	DomesticBEVProd    float64 `json:"domestic_bev_production"` // domestic_production * penetration
}

// YearResult holds the simulation output for a single country in a single year.
type YearResult struct {
	Country              string  `json:"country"`
	Year                 int     `json:"year"`
	Penetration          float64 `json:"penetration"`
	BEVProduction        float64 `json:"bev_production"`
	ProductionEmployment float64 `json:"production_employment"`
	InvestmentEmployment float64 `json:"investment_employment"`
	TotalEmployment      float64 `json:"total_employment"`
	EmploymentDelta      float64 `json:"employment_delta"`
}

// CountrySummary aggregates the base and final-year figures for one country.
type CountrySummary struct {
	Country              string  `json:"country"`
	BasePenetration      float64 `json:"base_penetration"`
	FinalPenetration     float64 `json:"final_penetration"`
	PenetrationDelta     float64 `json:"penetration_delta"`
	BaseBEVProduction    float64 `json:"base_bev_production"`
	FinalBEVProduction   float64 `json:"final_bev_production"`
	ProductionDelta      float64 `json:"production_delta"`
	BaseEmployment       float64 `json:"base_employment"`
	FinalEmployment      float64 `json:"final_employment"`
	EmploymentDelta      float64 `json:"employment_delta"`
	EmploymentPctChange  float64 `json:"employment_pct_change"`
	ProductionShare      float64 `json:"production_share"`
	GovFunding           float64 `json:"gov_funding"`
	InvestmentEmployment float64 `json:"investment_employment"`
}

// Comparison captures the horizontal comparison across focus countries.
type Comparison struct {
	FocusCountries     []string         `json:"focus_countries"`
	Year               int              `json:"year"`
	Rankings           []CountrySummary `json:"rankings"`
	MaxEmploymentDelta CountrySummary   `json:"max_employment_delta"`
	MinEmploymentDelta CountrySummary   `json:"min_employment_delta"`
	Spread             float64          `json:"spread"`
}

// StepStatus records the completion state of a pipeline step.
type StepStatus struct {
	Step   string `json:"step"`
	Status string `json:"status"`
}

// ValidateParam checks whether a named parameter value falls within its legal
// interval and returns a descriptive error if it does not.
func ValidateParam(name string, value float64) error {
	r, ok := ParamRanges[name]
	if !ok {
		return fmt.Errorf("unknown parameter %q", name)
	}
	if value < r.Min || value > r.Max {
		return fmt.Errorf("parameter %q = %v is outside legal range [%.4f, %.4f]",
			name, value, r.Min, r.Max)
	}
	return nil
}
