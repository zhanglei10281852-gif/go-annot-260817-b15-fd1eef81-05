package model

import "testing"

func TestDefaultScenario(t *testing.T) {
	s := DefaultScenario()
	if s.PenetrationGrowthRate <= 0 {
		t.Fatalf("default penetration_growth_rate must be positive, got %v", s.PenetrationGrowthRate)
	}
	if s.EmploymentPerVehicle <= 0 {
		t.Fatalf("default employment_per_vehicle must be positive, got %v", s.EmploymentPerVehicle)
	}
	if s.YearsToSimulate < 1 {
		t.Fatalf("default years_to_simulate must be >= 1, got %d", s.YearsToSimulate)
	}
	if s.MaxPenetration <= 0 || s.MaxPenetration > 1 {
		t.Fatalf("default max_penetration must be in (0,1], got %v", s.MaxPenetration)
	}
}

func TestValidateParamInRange(t *testing.T) {
	cases := []struct {
		name  string
		value float64
	}{
		{"penetration_growth_rate", 0.15},
		{"employment_per_vehicle", 0.8},
		{"investment_elasticity", 0.000008},
		{"start_year", 2025},
		{"years_to_simulate", 5},
		{"max_penetration", 0.95},
	}
	for _, c := range cases {
		if err := ValidateParam(c.name, c.value); err != nil {
			t.Errorf("ValidateParam(%q, %v) returned error: %v", c.name, c.value, err)
		}
	}
}

func TestValidateParamOutOfRange(t *testing.T) {
	cases := []struct {
		name  string
		value float64
	}{
		{"penetration_growth_rate", 1.5},
		{"penetration_growth_rate", -0.1},
		{"employment_per_vehicle", 11},
		{"max_penetration", 1.5},
		{"start_year", 1999},
		{"years_to_simulate", 51},
	}
	for _, c := range cases {
		if err := ValidateParam(c.name, c.value); err == nil {
			t.Errorf("ValidateParam(%q, %v) should have returned an error", c.name, c.value)
		}
	}
}

func TestValidateParamUnknown(t *testing.T) {
	if err := ValidateParam("nonexistent", 1.0); err == nil {
		t.Error("ValidateParam with unknown name should return error")
	}
}

func TestRequiredColumnsComplete(t *testing.T) {
	if len(RequiredColumns) < 8 {
		t.Fatalf("expected at least 8 required columns, got %d", len(RequiredColumns))
	}
	seen := make(map[string]bool)
	for _, c := range RequiredColumns {
		if seen[c] {
			t.Errorf("duplicate required column: %s", c)
		}
		seen[c] = true
	}
	for _, expected := range []string{"country", "bev_registrations", "employment"} {
		if !seen[expected] {
			t.Errorf("required column %q is missing", expected)
		}
	}
}
