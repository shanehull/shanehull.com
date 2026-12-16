package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/shanehull/shanehull.com/internal/cache"
	"github.com/shanehull/shanehull.com/internal/charts"
	"github.com/shanehull/shanehull.com/internal/data"
	"github.com/shanehull/shanehull.com/internal/housecycles"
	"github.com/shanehull/shanehull.com/internal/templates"
)

// Housing affordability: the annual price-to-income ratio in years of income
// and the price-to-rent ratio in years of net rent, with the local threshold
// from a Huber moving average plus one standard deviation.

const (
	affordabilityTool = "housing-affordability"

	measureIncome = "income"
	measureRent   = "rent"
)

// affordabilityShade is a shaded band passed to the chart. The dates must
// match labels in the selected series.
type affordabilityShade struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
}

// affordabilityYear is one row of the annual series. Optional values are
// flagged because the rent series has a documented break and the threshold is
// undefined at the edges of the centred window.
type affordabilityYear struct {
	Year           int
	PTI            float64
	PTIThreshold   float64
	PTIThresholdOK bool
	PTIStress      bool
	PTR            float64
	PTRThreshold   float64
	PTRThresholdOK bool
	PTRStress      bool
	PTROK          bool
}

const (
	affordabilityCacheKey = "housing-affordability"
	affordabilityTTL      = 24 * time.Hour
)

var affordabilityCache = cache.New()

func loadAffordabilityYears(ctx context.Context) ([]affordabilityYear, error) {
	if cached, found := affordabilityCache.Get(affordabilityCacheKey); found {
		return cached.([]affordabilityYear), nil
	}

	fetchCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	raw := data.HousingCyclesCSV
	if res, err := housecycles.Fetch(fetchCtx); err != nil {
		log.Printf("housing affordability: live fetch failed, using embedded snapshot: %v", err)
	} else {
		raw = res.Annual
	}

	rows, err := parseAffordabilityCSV(raw)
	if err != nil {
		return nil, err
	}
	affordabilityCache.Set(affordabilityCacheKey, rows, affordabilityTTL)
	return rows, nil
}

func parseAffordabilityCSV(raw []byte) ([]affordabilityYear, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("housing affordability: no rows")
	}

	idx := make(map[string]int, len(records[0]))
	for i, h := range records[0] {
		idx[strings.TrimSpace(h)] = i
	}
	for _, name := range []string{
		"date", "pti_years", "pti_threshold", "pti_stress",
		"ptr_years", "ptr_threshold", "ptr_stress",
	} {
		if _, ok := idx[name]; !ok {
			return nil, fmt.Errorf("housing affordability: missing column %q", name)
		}
	}

	rows := make([]affordabilityYear, 0, len(records)-1)
	for _, rec := range records[1:] {
		cell := func(name string) string {
			i := idx[name]
			if i >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[i])
		}
		date := cell("date")
		if len(date) < 4 {
			continue
		}
		year, err := strconv.Atoi(date[:4])
		if err != nil {
			continue
		}

		row := affordabilityYear{Year: year}
		row.PTI, _ = strconv.ParseFloat(cell("pti_years"), 64)
		if v, ok := parseOptional(cell("pti_threshold")); ok {
			row.PTIThreshold, row.PTIThresholdOK = v, true
		}
		row.PTIStress = cell("pti_stress") == "1"
		if v, ok := parseOptional(cell("ptr_years")); ok {
			row.PTR, row.PTROK = v, true
		}
		if v, ok := parseOptional(cell("ptr_threshold")); ok {
			row.PTRThreshold, row.PTRThresholdOK = v, true
		}
		row.PTRStress = cell("ptr_stress") == "1"
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("housing affordability: no data rows")
	}
	return rows, nil
}

func parseOptional(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func affordabilityControls(r *http.Request) (measure, rangeParam string) {
	measure = r.URL.Query().Get("measure")
	if measure != measureRent {
		measure = measureIncome
	}
	rangeParam = r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "max"
	}
	return measure, rangeParam
}

func affordabilitySeries(rows []affordabilityYear, measure, rangeParam string) []templates.LineChartData {
	start := charts.CalculateRangeStart(rangeParam)
	out := make([]templates.LineChartData, 0, len(rows))
	for _, row := range rows {
		date := time.Date(row.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
		if start != nil && date.Before(*start) {
			continue
		}

		point := templates.LineChartData{Date: date.Format("2006-01-02")}
		if measure == measureRent {
			if !row.PTROK {
				if len(out) > 0 {
					point.Gap = true
					out = append(out, point)
				}
				continue
			}
			point.Value = row.PTR
			if row.PTRThresholdOK {
				v := row.PTRThreshold
				point.Secondary = &v
			}
			point.Highlight = row.PTRStress
		} else {
			point.Value = row.PTI
			if row.PTIThresholdOK {
				v := row.PTIThreshold
				point.Secondary = &v
			}
			point.Highlight = row.PTIStress
		}
		out = append(out, point)
	}
	for len(out) > 0 && out[len(out)-1].Gap {
		out = out[:len(out)-1]
	}
	return out
}

func affordabilityLabel(measure string) string {
	if measure == measureRent {
		return "Price in years of net rent"
	}
	return "Price in years of income"
}

func affordabilityDataRows(rows []affordabilityYear, measure, rangeParam string) []templates.LineChartData {
	series := affordabilitySeries(rows, measure, rangeParam)
	out := make([]templates.LineChartData, 0, len(series))
	for _, point := range series {
		if !point.Gap {
			out = append(out, point)
		}
	}
	return out
}

// HousingAffordabilityHandler renders the affordability chart for the selected
// measure and range.
func HousingAffordabilityHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	measure, rangeParam := affordabilityControls(r)
	rows, err := loadAffordabilityYears(r.Context())
	if err != nil {
		log.Print("failed to load housing affordability data:", err)
		renderError(w, "Unable to load chart data. Please try again later.")
		return
	}

	series := affordabilitySeries(rows, measure, rangeParam)
	if len(series) == 0 {
		renderError(w, "No data in the selected time range.")
		return
	}

	options := map[string]string{
		"mainLabel":      affordabilityLabel(measure),
		"yAxisLabel":     "Years",
		"showQuartiles":  "false",
		"showAverage":    "false",
		"showSecondary":  "true",
		"showHighlight":  "true",
		"secondaryLabel": "Local threshold",
	}

	shades := []affordabilityShade{
		{From: "1942-01-01", To: "1952-01-01", Label: "price control"},
	}
	if measure == measureRent {
		shades = append(shades, affordabilityShade{
			From: "1959-01-01", To: "1962-01-01", Label: "rent data break",
		})
	}
	if encoded, err := json.Marshal(shades); err == nil {
		options["shades"] = string(encoded)
	}
	component := templates.LineChart("chart-canvas", series, false, options)

	buf := new(bytes.Buffer)
	defer buf.Reset()

	if err := component.Render(r.Context(), buf); err != nil {
		log.Print("failed to render component:", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("HX-Trigger", "initChartFromData")
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Print("failed to write response:", err)
	}
}

// HousingAffordabilityDownloadsHandler renders the JSON and CSV download links.
func HousingAffordabilityDownloadsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	measure, rangeParam := affordabilityControls(r)
	component := templates.ChartDownloads(affordabilityTool, rangeParam, map[string]string{
		"measure": measure,
	})

	buf := new(bytes.Buffer)
	defer buf.Reset()

	if err := component.Render(r.Context(), buf); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Print("failed to write response:", err)
	}
}

// HousingAffordabilityDataHandler returns the selected measure as JSON.
func HousingAffordabilityDataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	measure, rangeParam := affordabilityControls(r)
	rows, err := loadAffordabilityYears(r.Context())
	if err != nil {
		log.Print("failed to load housing affordability data:", err)
		http.Error(w, "Unable to load chart data. Please try again later.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="housing-affordability-data.json"`)
	if err := json.NewEncoder(w).Encode(affordabilityDataRows(rows, measure, rangeParam)); err != nil {
		log.Print("failed to encode JSON:", err)
	}
}

// HousingAffordabilityCSVHandler returns the selected measure as CSV.
func HousingAffordabilityCSVHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	measure, rangeParam := affordabilityControls(r)
	rows, err := loadAffordabilityYears(r.Context())
	if err != nil {
		log.Print("failed to load housing affordability data:", err)
		http.Error(w, "Unable to load chart data. Please try again later.", http.StatusInternalServerError)
		return
	}

	column := "years_of_income"
	if measure == measureRent {
		column = "years_of_net_rent"
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="housing-affordability-data.csv"`)

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write([]string{"date", column, "threshold", "stress"}); err != nil {
		log.Print("failed to write CSV header:", err)
		return
	}
	for _, point := range affordabilityDataRows(rows, measure, rangeParam) {
		threshold := ""
		if point.Secondary != nil {
			threshold = fmt.Sprintf("%.3f", *point.Secondary)
		}
		stress := "0"
		if point.Highlight {
			stress = "1"
		}
		if err := writer.Write([]string{
			point.Date,
			fmt.Sprintf("%.3f", point.Value),
			threshold,
			stress,
		}); err != nil {
			log.Print("failed to write CSV row:", err)
			return
		}
	}
}
