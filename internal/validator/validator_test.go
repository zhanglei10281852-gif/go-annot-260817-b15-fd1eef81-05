package validator

import (
	"math"
	"testing"

	"evsim/internal/model"
)

func validRecord(country string) model.CountryRecord {
	return model.CountryRecord{
		Country:            country,
		BEVRegistrations:   100000,
		HEVRegistrations:   200000,
		ICERegistrations:   700000,
		DomesticProduction: 500000,
		DomesticShare:      0.5,
		Employment:         100000,
		GovFunding:         1000000,
	}
}

func TestValidateValidRecords(t *testing.T) {
	records := []model.CountryRecord{
		validRecord("France"),
		validRecord("Germany"),
	}
	v, err := Validate(records)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if len(v) != 2 {
		t.Fatalf("expected 2 validated records, got %d", len(v))
	}
}

func TestValidateCleansMissingValues(t *testing.T) {
	rec := validRecord("France")
	rec.HEVRegistrations = math.NaN()
	rec.GovFunding = math.NaN()
	rec.DomesticShare = math.NaN()

	v, err := Validate([]model.CountryRecord{rec})
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	cleaned := v[0]
	if cleaned.HEVRegistrations != 0 {
		t.Errorf("missing HEV should be cleaned to 0, got %v", cleaned.HEVRegistrations)
	}
	if cleaned.GovFunding != 0 {
		t.Errorf("missing gov_funding should be cleaned to 0, got %v", cleaned.GovFunding)
	}
	if cleaned.DomesticShare != 0 {
		t.Errorf("missing domestic_share should be cleaned to 0, got %v", cleaned.DomesticShare)
	}
}

func TestValidateClampsShare(t *testing.T) {
	rec := validRecord("France")
	rec.DomesticShare = 1.5

	v, err := Validate([]model.CountryRecord{rec})
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if v[0].DomesticShare != 1 {
		t.Errorf("domestic_share > 1 should be clamped to 1, got %v", v[0].DomesticShare)
	}
}

func TestValidatePenetrationOutOfBounds(t *testing.T) {
	rec := validRecord("France")
	// BEV > total is impossible with non-negative values, so test penetration
	// > 1 by making BEV + HEV + ICE < BEV — but that can't happen with
	// non-negative values. Instead test with an extremely high BEV relative
	// to others, which gives penetration close to 1 but valid. The real
	// out-of-bounds check is for negative BEV.
	rec.BEVRegistrations = -5000
	_, err := Validate([]model.CountryRecord{rec})
	if err == nil {
		t.Fatal("expected error for negative BEV registrations")
	}
}

func TestValidateNegativeEmployment(t *testing.T) {
	rec := validRecord("France")
	rec.Employment = -100
	_, err := Validate([]model.CountryRecord{rec})
	if err == nil {
		t.Fatal("expected error for negative employment")
	}
}

func TestValidateMissingCriticalField(t *testing.T) {
	rec := validRecord("France")
	rec.BEVRegistrations = math.NaN()
	_, err := Validate([]model.CountryRecord{rec})
	if err == nil {
		t.Fatal("expected error for missing BEV registrations")
	}
}

func TestValidateSorting(t *testing.T) {
	records := []model.CountryRecord{
		validRecord("Spain"),
		validRecord("France"),
		validRecord("Germany"),
	}
	v, err := Validate(records)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if v[0].Country != "France" {
		t.Errorf("expected France first, got %s", v[0].Country)
	}
	if v[1].Country != "Germany" {
		t.Errorf("expected Germany second, got %s", v[1].Country)
	}
	if v[2].Country != "Spain" {
		t.Errorf("expected Spain third, got %s", v[2].Country)
	}
}

func TestValidateZeroTotalRegistrations(t *testing.T) {
	rec := validRecord("France")
	rec.BEVRegistrations = 0
	rec.HEVRegistrations = 0
	rec.ICERegistrations = 0
	_, err := Validate([]model.CountryRecord{rec})
	if err == nil {
		t.Fatal("expected error for zero total registrations")
	}
}
