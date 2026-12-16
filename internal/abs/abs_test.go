package abs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const aweFixture = `{
  "data": {
    "structure": {
      "dimensions": {
        "observation": [
          {"id":"TIME_PERIOD","values":[{"id":"2024-S1"},{"id":"2024-S2"}]}
        ]
      }
    },
    "dataSets": [{
      "series": {
        "0:0": {"observations": {"0":[1600.0],"1":[1650.0]}}
      }
    }]
  }
}`

func TestParseSDMX(t *testing.T) {
	observations, err := parseSDMX([]byte(aweFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 2 || observations["2024-S2"] != 1650 {
		t.Fatalf("unexpected observations: %+v", observations)
	}
	points, err := toPoints(observations)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 2 || points[1].Value != 1650 {
		t.Fatalf("unexpected points: %+v", points)
	}
}

func TestParsePeriod(t *testing.T) {
	cases := map[string]time.Time{
		"2026-Q2": time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		"1994-S2": time.Date(1994, 11, 1, 0, 0, 0, 0, time.UTC),
		"1994-S1": time.Date(1994, 5, 1, 0, 0, 0, 0, time.UTC),
	}
	for in, want := range cases {
		got, err := parsePeriod(in)
		if err != nil {
			t.Fatalf("parsePeriod(%q): %v", in, err)
		}
		if !got.Equal(want) {
			t.Fatalf("parsePeriod(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestCellDate(t *testing.T) {
	for in, want := range map[string]string{
		"2026-06-01":          "2026-06-01",
		"2026-06-01 00:00:00": "2026-06-01",
	} {
		got, ok := cellDate(in)
		if !ok || got.Format("2006-01-02") != want {
			t.Fatalf("cellDate(%q) = %v %v, want %s", in, got, ok, want)
		}
	}
	if _, ok := cellDate("nonsense"); ok {
		t.Fatal("expected not ok for nonsense")
	}
}

func TestFindColumnSA(t *testing.T) {
	rows := [][]string{
		{"Date", "GROSS DISPOSABLE INCOME ;", "GROSS DISPOSABLE INCOME ;"},
		{"Unit", "$ Millions", "$ Millions"},
		{"Series Type", "Trend", "Seasonally Adjusted"},
	}
	if got := findColumnSA(rows, "GROSS DISPOSABLE INCOME"); got != 2 {
		t.Fatalf("findColumnSA = %d, want 2", got)
	}
	if got := findColumnSA(rows, "Missing"); got != -1 {
		t.Fatalf("findColumnSA missing = %d, want -1", got)
	}
}

func TestFetchTable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/data/test" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
  "data": {
    "structure": {
      "dimensions": {
        "series": [
          {"id": "AGE", "values": [{"id": "A20"}, {"id": "TOT"}]}
        ],
        "observation": [
          {"id": "TIME_PERIOD", "values": [{"id": "2025-Q1"}, {"id": "2025-Q2"}]}
        ]
      }
    },
    "dataSets": [{
      "series": {
        "0": {"observations": {"0": [10.0], "1": [11.0]}},
        "1": {"observations": {"0": [100.0], "1": [110.0]}}
      }
    }]
  }
}`))
	}))
	defer server.Close()

	table, err := New(WithAPIURL(server.URL)).FetchTable(context.Background(), "/rest/data/test")
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Series) != 2 || len(table.Series[0].Observations) != 2 {
		t.Fatalf("unexpected table: %+v", table)
	}
	if table.Series[0].Dimensions["AGE"] != "A20" || table.Series[1].Dimensions["AGE"] != "TOT" {
		t.Fatalf("unexpected dimensions: %+v", table.Series)
	}
	if got := table.Series[0].Observations[1].Value; got != 11 {
		t.Fatalf("unexpected value: %v", got)
	}
}
