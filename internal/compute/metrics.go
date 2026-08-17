// Package compute implements the core numerical algorithms: base-year
// metric computation (penetration rate, production structure share) and the
// multi-year scenario simulation with employment and production effects.
package compute

import (
	"fmt"
	"math"

	"evsim/internal/model"
)

// ComputeBaseMetrics derives the base-year metrics for one country record.
func ComputeBaseMetrics(rec model.CountryRecord) (model.BaseMetrics, error) {
	total := rec.BEVRegistrations + rec.HEVRegistrations + rec.ICERegistrations
	if total <= 0 {
		return model.BaseMetrics{}, fmt.Errorf(
			"compute: country %s: total registrations must be positive", rec.Country)
	}
	pen := rec.BEVRegistrations / total
	if pen < 0 || pen > 1 {
		return model.BaseMetrics{}, fmt.Errorf(
			"compute: country %s: penetration %.6f out of range [0,1]", rec.Country, pen)
	}
	return model.BaseMetrics{
		Country:            rec.Country,
		PenetrationRate:    pen,
		ProductionShare:    rec.DomesticShare,
		TotalRegistrations: total,
		DomesticBEVProd:    rec.DomesticProduction * pen,
	}, nil
}

// ComputeAllBaseMetrics computes base metrics for a slice of records.
func ComputeAllBaseMetrics(records []model.CountryRecord) ([]model.BaseMetrics, error) {
	metrics := make([]model.BaseMetrics, len(records))
	for i, rec := range records {
		m, err := ComputeBaseMetrics(rec)
		if err != nil {
			return nil, err
		}
		metrics[i] = m
	}
	return metrics, nil
}

// Round rounds x to the given number of decimal places.
func Round(x float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Round(x*factor) / factor
}
