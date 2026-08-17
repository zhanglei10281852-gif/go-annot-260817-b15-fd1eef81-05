// Package validator inspects parsed country records, cleans missing and
// out-of-bounds values, and aborts with a readable error when a critical
// constraint is violated (missing required column data, penetration out of
// range, etc.).
package validator

import (
	"fmt"
	"math"
	"sort"

	"evsim/internal/model"
)

// Validate checks and cleans each record. Records are returned sorted by
// country name to guarantee deterministic downstream processing.
//
// Cleaning rules:
//   - gov_funding: NaN or negative → 0
//   - hev_registrations: NaN or negative → 0
//   - domestic_share: NaN → 0; clamped to [0, 1]
//
// Hard errors (abort immediately):
//   - country name empty
//   - bev/ice registrations NaN or negative
//   - domestic_production NaN or negative
//   - employment NaN or <= 0
//   - total registrations == 0 (penetration undefined)
//   - computed penetration < 0 or > 1
func Validate(records []model.CountryRecord) ([]model.CountryRecord, error) {
	cleaned := make([]model.CountryRecord, 0, len(records))
	for i, rec := range records {
		c, err := cleanRecord(rec, i)
		if err != nil {
			return nil, err
		}
		cleaned = append(cleaned, c)
	}
	sort.Slice(cleaned, func(i, j int) bool {
		return cleaned[i].Country < cleaned[j].Country
	})
	return cleaned, nil
}

// cleanRecord applies the cleaning rules to a single record and validates
// critical constraints.
func cleanRecord(rec model.CountryRecord, idx int) (model.CountryRecord, error) {
	loc := func(field string) string {
		return fmt.Sprintf("record %d (%s): field %s", idx+1, rec.Country, field)
	}

	if rec.Country == "" {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: country name is empty", loc("country"))
	}

	// BEV registrations — critical, must be present and non-negative.
	if math.IsNaN(rec.BEVRegistrations) {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: value is missing", loc("bev_registrations"))
	}
	if rec.BEVRegistrations < 0 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: negative value %v", loc("bev_registrations"), rec.BEVRegistrations)
	}

	// ICE registrations — critical.
	if math.IsNaN(rec.ICERegistrations) {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: value is missing", loc("ice_registrations"))
	}
	if rec.ICERegistrations < 0 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: negative value %v", loc("ice_registrations"), rec.ICERegistrations)
	}

	// HEV registrations — cleanable: missing or negative defaults to 0.
	if math.IsNaN(rec.HEVRegistrations) || rec.HEVRegistrations < 0 {
		rec.HEVRegistrations = 0
	}

	// Domestic production — critical.
	if math.IsNaN(rec.DomesticProduction) {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: value is missing", loc("domestic_production"))
	}
	if rec.DomesticProduction < 0 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: negative value %v", loc("domestic_production"), rec.DomesticProduction)
	}

	// Domestic share — cleanable: missing → 0; out-of-bounds → clamp to [0,1].
	if math.IsNaN(rec.DomesticShare) {
		rec.DomesticShare = 0
	}
	if rec.DomesticShare < 0 {
		rec.DomesticShare = 0
	}
	if rec.DomesticShare > 1 {
		rec.DomesticShare = 1
	}

	// Employment — critical, must be positive.
	if math.IsNaN(rec.Employment) {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: value is missing", loc("employment"))
	}
	if rec.Employment <= 0 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: must be positive, got %v", loc("employment"), rec.Employment)
	}

	// Government funding — cleanable: missing or negative defaults to 0.
	if math.IsNaN(rec.GovFunding) || rec.GovFunding < 0 {
		rec.GovFunding = 0
	}

	// Penetration check — abort if > 100 % or negative.
	total := rec.BEVRegistrations + rec.HEVRegistrations + rec.ICERegistrations
	if total == 0 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: total registrations is zero, penetration undefined", loc("total"))
	}
	pen := rec.BEVRegistrations / total
	if pen < 0 || pen > 1 {
		return model.CountryRecord{}, fmt.Errorf("validator: %s: penetration rate %.4f is out of range [0, 1]", loc("penetration"), pen)
	}

	return rec, nil
}
