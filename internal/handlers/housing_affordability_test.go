package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestAffordabilityControls(t *testing.T) {
	measure, rangeParam := affordabilityControls(httptest.NewRequest("GET", "/housing-affordability/chart", nil))
	if measure != "income" || rangeParam != "max" {
		t.Fatalf("defaults = %q %q, want income max", measure, rangeParam)
	}

	measure, rangeParam = affordabilityControls(httptest.NewRequest("GET", "/housing-affordability/chart?measure=rent&range=20y", nil))
	if measure != "rent" || rangeParam != "20y" {
		t.Fatalf("params = %q %q, want rent 20y", measure, rangeParam)
	}

	measure, _ = affordabilityControls(httptest.NewRequest("GET", "/housing-affordability/chart?measure=other", nil))
	if measure != "income" {
		t.Fatalf("unknown measure = %q, want income", measure)
	}
}

func TestParseAffordabilityCSV(t *testing.T) {
	raw := []byte("date,pti_years,pti_threshold,pti_stress,ptr_years,ptr_threshold,ptr_stress\n" +
		"2000-01-01,5.500,4.250,0,20.000,25.000,1\n" +
		"2001-01-01,6.500,4.250,1,,,\n")

	rows, err := parseAffordabilityCSV(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].Year != 2000 || rows[0].PTI != 5.5 {
		t.Fatalf("first row = %+v", rows[0])
	}
	if !rows[0].PTIThresholdOK || rows[0].PTIThreshold != 4.25 {
		t.Fatalf("first row threshold = %+v", rows[0])
	}
	if !rows[0].PTROK || rows[0].PTR != 20 || !rows[0].PTRStress {
		t.Fatalf("first row rent = %+v", rows[0])
	}
	if rows[1].PTROK || rows[1].PTRThresholdOK {
		t.Fatalf("second row rent should be missing: %+v", rows[1])
	}
	if !rows[1].PTIStress {
		t.Fatalf("second row stress = %+v", rows[1])
	}
}

func TestAffordabilitySeriesMeasure(t *testing.T) {
	rows := []affordabilityYear{
		{
			Year:           2000,
			PTI:            5,
			PTIThreshold:   4,
			PTIThresholdOK: true,
			PTIStress:      true,
			PTR:            20,
			PTRThreshold:   25,
			PTRThresholdOK: true,
			PTRStress:      true,
			PTROK:          true,
		},
		{
			Year:           2001,
			PTI:            6,
			PTIThreshold:   4,
			PTIThresholdOK: true,
		},
	}

	income := affordabilitySeries(rows, "income", "max")
	if len(income) != 2 {
		t.Fatalf("income rows = %d, want 2", len(income))
	}
	if income[0].Value != 5 || !income[0].Highlight || income[0].Secondary == nil {
		t.Fatalf("income first = %+v", income[0])
	}
	if income[0].Gap {
		t.Fatalf("income first should not be a gap")
	}

	rent := affordabilitySeries(rows, "rent", "max")
	if len(rent) != 1 {
		t.Fatalf("rent rows = %d, want 1", len(rent))
	}
	if rent[0].Value != 20 || !rent[0].Highlight || rent[0].Secondary == nil {
		t.Fatalf("rent first = %+v", rent[0])
	}

	data := affordabilityDataRows(rows, "rent", "max")
	if len(data) != 1 {
		t.Fatalf("rent data rows = %d, want 1", len(data))
	}
}

func TestAffordabilitySeriesRentTrimsEdgesKeepsInteriorGap(t *testing.T) {
	rows := []affordabilityYear{
		{Year: 1999},
		{Year: 2000, PTR: 20, PTROK: true},
		{Year: 2001},
		{Year: 2002, PTR: 22, PTROK: true},
		{Year: 2003},
	}
	rent := affordabilitySeries(rows, "rent", "max")
	if len(rent) != 3 {
		t.Fatalf("rent rows = %d, want 3", len(rent))
	}
	if rent[0].Date != "2000-01-01" || rent[2].Date != "2002-01-01" {
		t.Fatalf("unexpected edge dates: %+v", rent)
	}
	if !rent[1].Gap {
		t.Fatalf("interior gap should remain: %+v", rent[1])
	}
}
