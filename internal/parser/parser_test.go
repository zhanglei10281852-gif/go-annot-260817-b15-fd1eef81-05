package parser

import (
	"strings"
	"testing"
)

const sampleCSV = `country,bev_registrations,hev_registrations,ice_registrations,domestic_production,domestic_share,employment,gov_funding
France,165000,320000,1100000,1400000,0.62,220000,9700000000
Germany,450000,650000,2200000,3700000,0.68,780000,6300000000
Italy,95000,215000,980000,670000,0.41,165000,8100000000
Spain,70000,145000,650000,540000,0.48,120000,4100000000
`

func TestParseCSVValid(t *testing.T) {
	records, err := ParseReader(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatalf("ParseReader returned error: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("expected 4 records, got %d", len(records))
	}
	if records[0].Country != "France" {
		t.Errorf("first record country = %q, want France", records[0].Country)
	}
	if records[0].BEVRegistrations != 165000 {
		t.Errorf("France BEV = %v, want 165000", records[0].BEVRegistrations)
	}
	if records[1].Employment != 780000 {
		t.Errorf("Germany employment = %v, want 780000", records[1].Employment)
	}
}

func TestParseMissingColumns(t *testing.T) {
	badCSV := `country,bev_registrations,employment
France,165000,220000
`
	_, err := ParseReader(strings.NewReader(badCSV))
	if err == nil {
		t.Fatal("expected error for missing columns")
	}
	if !strings.Contains(err.Error(), "missing required columns") {
		t.Errorf("error should mention missing columns, got: %v", err)
	}
}

func TestParseEmptyFile(t *testing.T) {
	_, err := ParseReader(strings.NewReader(""))
	if err == nil {
		t.Fatal("expected error for empty file")
	}
}

func TestParseNoDataRows(t *testing.T) {
	headerOnly := `country,bev_registrations,hev_registrations,ice_registrations,domestic_production,domestic_share,employment,gov_funding
`
	_, err := ParseReader(strings.NewReader(headerOnly))
	if err == nil {
		t.Fatal("expected error for header-only file")
	}
	if !strings.Contains(err.Error(), "no data rows") {
		t.Errorf("error should mention no data rows, got: %v", err)
	}
}

func TestParseEmptyCountry(t *testing.T) {
	badCSV := `country,bev_registrations,hev_registrations,ice_registrations,domestic_production,domestic_share,employment,gov_funding
,165000,320000,1100000,1400000,0.62,220000,9700000000
`
	_, err := ParseReader(strings.NewReader(badCSV))
	if err == nil {
		t.Fatal("expected error for empty country name")
	}
	if !strings.Contains(err.Error(), "country is empty") {
		t.Errorf("error should mention empty country, got: %v", err)
	}
}

func TestParseMissingValuesBecomeNaN(t *testing.T) {
	csvWithGaps := `country,bev_registrations,hev_registrations,ice_registrations,domestic_production,domestic_share,employment,gov_funding
France,165000,,1100000,1400000,,220000,
`
	records, err := ParseReader(strings.NewReader(csvWithGaps))
	if err != nil {
		t.Fatalf("ParseReader returned error: %v", err)
	}
	r := records[0]
	if !isNaN(r.HEVRegistrations) {
		t.Error("missing hev_registrations should be NaN")
	}
	if !isNaN(r.DomesticShare) {
		t.Error("missing domestic_share should be NaN")
	}
	if !isNaN(r.GovFunding) {
		t.Error("missing gov_funding should be NaN")
	}
}

func isNaN(f float64) bool {
	return f != f
}
