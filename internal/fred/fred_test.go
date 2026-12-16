package fred

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchSeries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("series_id") != "GDP" {
			t.Errorf("series_id = %q", r.URL.Query().Get("series_id"))
		}
		if r.URL.Query().Get("api_key") != "test-key" {
			t.Errorf("api_key = %q", r.URL.Query().Get("api_key"))
		}
		if r.URL.Query().Get("frequency") != "q" {
			t.Errorf("frequency = %q", r.URL.Query().Get("frequency"))
		}
		_, _ = fmt.Fprint(w, `{"observations":[{"date":"2025-01-01","value":"100.5"},{"date":"2025-04-01","value":"."}]}`)
	}))
	defer srv.Close()

	client := New(WithBaseURL(srv.URL), WithAPIKey("test-key"))
	points, err := client.FetchSeries(context.Background(), "GDP", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 1 || points[0].Value != 100.5 {
		t.Fatalf("unexpected points: %+v", points)
	}
}

func TestFetchSeriesRequiresAPIKey(t *testing.T) {
	client := New(WithAPIKey(""))
	if _, err := client.FetchSeries(context.Background(), "GDP", nil); err == nil {
		t.Fatal("expected an error without an API key")
	}
}
