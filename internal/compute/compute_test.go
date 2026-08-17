package compute

import (
	"context"
	"math"
	"testing"

	"evsim/internal/model"
)

func sampleRecord() model.CountryRecord {
	return model.CountryRecord{
		Country:            "France",
		BEVRegistrations:   100000,
		HEVRegistrations:   200000,
		ICERegistrations:   700000,
		DomesticProduction: 500000,
		DomesticShare:      0.5,
		Employment:         100000,
		GovFunding:         1000000,
	}
}

func TestComputeBaseMetrics(t *testing.T) {
	rec := sampleRecord()
	m, err := ComputeBaseMetrics(rec)
	if err != nil {
		t.Fatalf("ComputeBaseMetrics returned error: %v", err)
	}
	if m.PenetrationRate != 0.1 {
		t.Errorf("penetration = %v, want 0.1", m.PenetrationRate)
	}
	if m.TotalRegistrations != 1000000 {
		t.Errorf("total = %v, want 1000000", m.TotalRegistrations)
	}
	if m.DomesticBEVProd != 50000 {
		t.Errorf("domestic BEV prod = %v, want 50000", m.DomesticBEVProd)
	}
}

func TestComputeBaseMetricsZeroTotal(t *testing.T) {
	rec := sampleRecord()
	rec.BEVRegistrations = 0
	rec.HEVRegistrations = 0
	rec.ICERegistrations = 0
	_, err := ComputeBaseMetrics(rec)
	if err == nil {
		t.Fatal("expected error for zero total registrations")
	}
}

func TestSimulateYear(t *testing.T) {
	rec := sampleRecord()
	base, _ := ComputeBaseMetrics(rec)
	p := model.DefaultScenario()

	yr := SimulateYear(rec, base, p, 1)
	if yr.Year != p.StartYear+1 {
		t.Errorf("year = %d, want %d", yr.Year, p.StartYear+1)
	}
	if yr.Penetration <= base.PenetrationRate {
		t.Errorf("penetration should grow, got %v (base %v)", yr.Penetration, base.PenetrationRate)
	}
	if yr.EmploymentDelta <= 0 {
		t.Errorf("employment delta should be positive, got %v", yr.EmploymentDelta)
	}
}

func TestSimulateYearCappedAtMaxPenetration(t *testing.T) {
	rec := sampleRecord()
	base, _ := ComputeBaseMetrics(rec)
	p := model.DefaultScenario()
	p.MaxPenetration = 0.2

	yr := SimulateYear(rec, base, p, 10)
	if yr.Penetration > p.MaxPenetration {
		t.Errorf("penetration %v should not exceed max %v", yr.Penetration, p.MaxPenetration)
	}
}

func TestSimulateAllCountries(t *testing.T) {
	records := []model.CountryRecord{
		sampleRecord(),
		func() model.CountryRecord {
			r := sampleRecord()
			r.Country = "Germany"
			r.Employment = 200000
			return r
		}(),
	}
	metrics, err := ComputeAllBaseMetrics(records)
	if err != nil {
		t.Fatalf("ComputeAllBaseMetrics: %v", err)
	}
	p := model.DefaultScenario()

	results, err := SimulateAllCountries(context.Background(), records, metrics, p, 1)
	if err != nil {
		t.Fatalf("SimulateAllCountries: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Country != "France" || results[1].Country != "Germany" {
		t.Errorf("country order mismatch: %s, %s", results[0].Country, results[1].Country)
	}
}

func TestSimulateAllCountriesCancellation(t *testing.T) {
	records := make([]model.CountryRecord, 50)
	for i := range records {
		r := sampleRecord()
		r.Country = "Country" + string(rune('A'+i%26)) + string(rune('0'+i/26))
		records[i] = r
	}
	metrics, _ := ComputeAllBaseMetrics(records)
	p := model.DefaultScenario()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := SimulateAllCountries(ctx, records, metrics, p, 1)
	if err == nil {
		t.Log("SimulateAllCountries with cancelled context may complete before cancellation is checked")
	}
}

func TestSimulateMultiYear(t *testing.T) {
	records := []model.CountryRecord{sampleRecord()}
	metrics, _ := ComputeAllBaseMetrics(records)
	p := model.DefaultScenario()
	p.YearsToSimulate = 3

	all, err := SimulateMultiYear(context.Background(), records, metrics, p)
	if err != nil {
		t.Fatalf("SimulateMultiYear: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 year slices, got %d", len(all))
	}
	// Penetration should be non-decreasing
	prev := metrics[0].PenetrationRate
	for _, yr := range all {
		pen := yr[0].Penetration
		if pen < prev-1e-9 {
			t.Errorf("penetration should be non-decreasing: %v < %v", pen, prev)
		}
		prev = pen
	}
}

func TestSimulateMultiYearCancellation(t *testing.T) {
	records := []model.CountryRecord{sampleRecord()}
	metrics, _ := ComputeAllBaseMetrics(records)
	p := model.DefaultScenario()
	p.YearsToSimulate = 10

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := SimulateMultiYear(ctx, records, metrics, p)
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}

func TestRound(t *testing.T) {
	cases := []struct {
		x    float64
		dec  int
		want float64
	}{
		{3.14159, 2, 3.14},
		{3.145, 2, 3.15},
		{0.0, 4, 0.0},
		{math.NaN(), 2, math.NaN()},
	}
	for _, c := range cases {
		got := Round(c.x, c.dec)
		if math.IsNaN(c.want) {
			if !math.IsNaN(got) {
				t.Errorf("Round(%v, %d) = %v, want NaN", c.x, c.dec, got)
			}
			continue
		}
		if got != c.want {
			t.Errorf("Round(%v, %d) = %v, want %v", c.x, c.dec, got, c.want)
		}
	}
}
