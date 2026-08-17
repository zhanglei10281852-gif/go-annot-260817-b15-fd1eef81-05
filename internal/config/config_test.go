package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evsim/internal/model"
)

func writeConfig(t *testing.T, p model.ScenarioParams) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "scenario.json")
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadValidConfig(t *testing.T) {
	p := model.DefaultScenario()
	path := writeConfig(t, p)
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if loaded != p {
		t.Fatalf("loaded config does not match:\n got  %+v\n want %+v", loaded, p)
	}
}

func TestValidateValidParams(t *testing.T) {
	if err := Validate(model.DefaultScenario()); err != nil {
		t.Fatalf("Validate returned error for default scenario: %v", err)
	}
}

func TestValidateZeroCoefficient(t *testing.T) {
	p := model.DefaultScenario()
	p.EmploymentPerVehicle = 0
	if err := Validate(p); err == nil {
		t.Fatal("Validate should reject zero employment_per_vehicle")
	}
}

func TestValidateNegativeCoefficient(t *testing.T) {
	p := model.DefaultScenario()
	p.InvestmentElasticity = -0.001
	if err := Validate(p); err == nil {
		t.Fatal("Validate should reject negative investment_elasticity")
	}
}

func TestValidateOutOfRangeParam(t *testing.T) {
	p := model.DefaultScenario()
	p.PenetrationGrowthRate = 1.5
	if err := Validate(p); err == nil {
		t.Fatal("Validate should reject penetration_growth_rate > 1")
	}
}

func TestValidateOrAbortIncludesPath(t *testing.T) {
	p := model.DefaultScenario()
	p.EmploymentPerVehicle = 0
	err := ValidateOrAbort("scenario.json", p)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "scenario.json") {
		t.Errorf("error should include config path, got: %v", err)
	}
}
