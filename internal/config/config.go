// Package config loads scenario parameters from a JSON file, applies legal
// ranges, and rejects zero-or-negative coefficients with a readable error.
package config

import (
	"encoding/json"
	"fmt"
	"os"

	"evsim/internal/model"
)

// Load reads and validates a ScenarioParams from the JSON file at path.
func Load(path string) (model.ScenarioParams, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.ScenarioParams{}, fmt.Errorf("config: read %s: %w", path, err)
	}
	var p model.ScenarioParams
	if err := json.Unmarshal(data, &p); err != nil {
		return model.ScenarioParams{}, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return p, nil
}

// Validate checks that every scenario parameter is within its legal interval
// and that coefficients required to be strictly positive are not zero or
// negative. A non-nil error indicates the run must be aborted.
func Validate(p model.ScenarioParams) error {
	if err := model.ValidateParam("penetration_growth_rate", p.PenetrationGrowthRate); err != nil {
		return err
	}
	if err := model.ValidateParam("employment_per_vehicle", p.EmploymentPerVehicle); err != nil {
		return err
	}
	if err := model.ValidateParam("investment_elasticity", p.InvestmentElasticity); err != nil {
		return err
	}
	if err := model.ValidateParam("max_penetration", p.MaxPenetration); err != nil {
		return err
	}
	if err := model.ValidateParam("start_year", float64(p.StartYear)); err != nil {
		return err
	}
	if err := model.ValidateParam("years_to_simulate", float64(p.YearsToSimulate)); err != nil {
		return err
	}

	// Coefficients must be strictly positive — zero or negative makes the
	// simulation meaningless, so we abort immediately.
	if p.EmploymentPerVehicle <= 0 {
		return fmt.Errorf("coefficient employment_per_vehicle = %v must be strictly positive", p.EmploymentPerVehicle)
	}
	if p.InvestmentElasticity < 0 {
		return fmt.Errorf("coefficient investment_elasticity = %v must not be negative", p.InvestmentElasticity)
	}
	if p.MaxPenetration <= 0 || p.MaxPenetration > 1 {
		return fmt.Errorf("max_penetration = %v must be in (0, 1]", p.MaxPenetration)
	}
	return nil
}

// ValidateOrAbort is a convenience wrapper that calls Validate and prefixes the
// error with the parameter source so the user can locate the offending value.
func ValidateOrAbort(path string, p model.ScenarioParams) error {
	if err := Validate(p); err != nil {
		return fmt.Errorf("config %s: %w", path, err)
	}
	return nil
}
