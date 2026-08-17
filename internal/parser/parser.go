// Package parser reads the structured country data table (CSV) and converts
// each row into a model.CountryRecord. It verifies that all required columns
// are present and reports readable errors for structural problems.
package parser

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"evsim/internal/model"
)

// ParseCSV reads the file at path and returns a slice of CountryRecords.
// The records are returned in input order; callers that need deterministic
// ordering should sort the result.
func ParseCSV(path string) ([]model.CountryRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("parser: open %s: %w", path, err)
	}
	defer f.Close()
	return ParseReader(f)
}

// ParseReader parses CSV data from any io.Reader.
func ParseReader(r io.Reader) ([]model.CountryRecord, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable columns, we validate headers ourselves
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("parser: read header: %w", err)
	}

	colIndex := buildColumnIndex(header)
	if missing := findMissingColumns(colIndex); len(missing) > 0 {
		return nil, fmt.Errorf("parser: missing required columns: %s",
			strings.Join(missing, ", "))
	}

	var records []model.CountryRecord
	lineNum := 1
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parser: line %d: %w", lineNum+1, err)
		}
		lineNum++

		rec, err := rowToRecord(row, colIndex, lineNum)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("parser: file contains no data rows")
	}
	return records, nil
}

// buildColumnIndex maps lowercased column names to their zero-based index.
func buildColumnIndex(header []string) map[string]int {
	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	return idx
}

// findMissingColumns returns any required columns absent from the header.
func findMissingColumns(colIndex map[string]int) []string {
	var missing []string
	for _, col := range model.RequiredColumns {
		if _, ok := colIndex[col]; !ok {
			missing = append(missing, col)
		}
	}
	return missing
}

// rowToRecord converts a single CSV row to a CountryRecord.
func rowToRecord(row []string, colIndex map[string]int, lineNum int) (model.CountryRecord, error) {
	get := func(col string) string {
		i, ok := colIndex[col]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	country := get("country")
	if country == "" {
		return model.CountryRecord{}, fmt.Errorf("parser: line %d: country is empty", lineNum)
	}

	rec := model.CountryRecord{
		Country:            country,
		BEVRegistrations:   parseFloatOrNaN(get("bev_registrations"), lineNum, "bev_registrations"),
		HEVRegistrations:   parseFloatOrNaN(get("hev_registrations"), lineNum, "hev_registrations"),
		ICERegistrations:   parseFloatOrNaN(get("ice_registrations"), lineNum, "ice_registrations"),
		DomesticProduction: parseFloatOrNaN(get("domestic_production"), lineNum, "domestic_production"),
		DomesticShare:      parseFloatOrNaN(get("domestic_share"), lineNum, "domestic_share"),
		Employment:         parseFloatOrNaN(get("employment"), lineNum, "employment"),
		GovFunding:         parseFloatOrNaN(get("gov_funding"), lineNum, "gov_funding"),
	}
	return rec, nil
}

// parseFloatOrNaN converts a string to float64. Empty strings become NaN so
// the validator can distinguish "missing" from a legitimate zero.
func parseFloatOrNaN(s string, lineNum int, col string) float64 {
	if s == "" {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		// Non-numeric garbage is treated as missing (NaN) so the validator
		// can decide whether to clean or reject.
		return math.NaN()
	}
	return v
}
