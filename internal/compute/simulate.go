package compute

import (
	"context"
	"fmt"
	"math"
	"sync"

	"evsim/internal/model"
)

// SimulateYear simulates a single future year for one country.
//
// Model:
//
//	penetration(t) = min(penetration_0 * (1+g)^t, max_penetration)
//	bev_production(t) = domestic_production * penetration(t)
//	production_employment_delta = (bev_production(t) - bev_production(0)) * emp_per_vehicle
//	investment_employment = gov_funding * investment_elasticity
//	total_employment(t) = employment_base + production_employment_delta + investment_employment
func SimulateYear(rec model.CountryRecord, base model.BaseMetrics, p model.ScenarioParams, year int) model.YearResult {
	growth := math.Pow(1+p.PenetrationGrowthRate, float64(year))
	pen := base.PenetrationRate * growth
	if pen > p.MaxPenetration {
		pen = p.MaxPenetration
	}

	bevProd := rec.DomesticProduction * pen
	bevProdDelta := bevProd - base.DomesticBEVProd
	prodEmp := bevProdDelta * p.EmploymentPerVehicle
	invEmp := rec.GovFunding * p.InvestmentElasticity
	totalEmp := rec.Employment + prodEmp + invEmp

	return model.YearResult{
		Country:              rec.Country,
		Year:                 p.StartYear + year,
		Penetration:          pen,
		BEVProduction:        bevProd,
		ProductionEmployment: prodEmp,
		InvestmentEmployment: invEmp,
		TotalEmployment:      totalEmp,
		EmploymentDelta:      prodEmp + invEmp,
	}
}

// SimulateAllCountries runs SimulateYear for every country in parallel using
// a worker pool. The context allows cancellation of long-running simulations;
// if the context is cancelled the function returns the context error.
func SimulateAllCountries(ctx context.Context, records []model.CountryRecord, metrics []model.BaseMetrics, p model.ScenarioParams, year int) ([]model.YearResult, error) {
	if len(records) != len(metrics) {
		return nil, fmt.Errorf("compute: records (%d) and metrics (%d) length mismatch",
			len(records), len(metrics))
	}

	results := make([]model.YearResult, len(records))
	errs := make([]error, len(records))
	var wg sync.WaitGroup

	for i := range records {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("compute: cancelled before country %s: %w",
				records[i].Country, ctx.Err())
		default:
		}
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				errs[idx] = ctx.Err()
				return
			default:
				results[idx] = SimulateYear(records[idx], metrics[idx], p, year)
			}
		}(i)
	}
	wg.Wait()

	for _, e := range errs {
		if e != nil {
			return nil, e
		}
	}
	return results, nil
}

// SimulateMultiYear runs the full multi-year simulation for all countries and
// all simulation years, returning a 2-D slice indexed [year][country].
func SimulateMultiYear(ctx context.Context, records []model.CountryRecord, metrics []model.BaseMetrics, p model.ScenarioParams) ([][]model.YearResult, error) {
	all := make([][]model.YearResult, 0, p.YearsToSimulate)
	for y := 1; y <= p.YearsToSimulate; y++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("compute: cancelled at year %d: %w", y, err)
		}
		results, err := SimulateAllCountries(ctx, records, metrics, p, y)
		if err != nil {
			return nil, err
		}
		all = append(all, results)
	}
	return all, nil
}
