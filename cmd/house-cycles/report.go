package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
)

// cycleRow is one complete peak-to-peak housing cycle.
type cycleRow struct {
	Peak             int
	Trough           int
	NextPeak         int
	Years            int
	ExpansionYears   int
	ContractionYears int
	RisePct          float64
	FallPct          float64
	InitialFallPct   float64
	ContainsStress   bool
	SpansSplice      bool
	Reliable         bool
}

// robustRow reports the stress detector under one window length.
type robustRow struct {
	Window           int
	StressYears      int
	Episodes         int
	MeanEpisodeYears float64
	StressCycles     int
}

// buildCycles assembles peak-to-peak cycles from the alternating turning
// points and the real price level, so the initial one-year post-peak fall can
// be computed.
func buildCycles(years []int, values []float64, points []turningPoint, stress map[int]float64, spliceFirst, spliceLast int) []cycleRow {
	byYear := make(map[int]float64, len(years))
	for i, y := range years {
		byYear[y] = values[i]
	}
	var out []cycleRow
	for i := 0; i+2 < len(points); i++ {
		p, tr, np := points[i], points[i+1], points[i+2]
		if p.Kind != "P" || tr.Kind != "T" || np.Kind != "P" {
			continue
		}
		c := cycleRow{
			Peak:             p.Year,
			Trough:           tr.Year,
			NextPeak:         np.Year,
			Years:            np.Year - p.Year,
			ContractionYears: tr.Year - p.Year,
			ExpansionYears:   np.Year - tr.Year,
			FallPct:          (tr.Value/p.Value - 1) * 100,
			RisePct:          (np.Value/tr.Value - 1) * 100,
		}
		if next, ok := byYear[p.Year+1]; ok && p.Value > 0 {
			c.InitialFallPct = (next/p.Value - 1) * 100
		}
		c.SpansSplice = p.Year <= spliceLast && np.Year >= spliceFirst
		c.Reliable = !c.SpansSplice
		for y := p.Year; y <= np.Year; y++ {
			if stress[y] == 1 {
				c.ContainsStress = true
				break
			}
		}
		out = append(out, c)
	}
	return out
}

// windowRobustness re-runs the stress detector across window lengths and
// reports how many years and cycles it flags.
func windowRobustness(x []float64, years []int, cycles []cycleRow, spliceFirst, spliceLast int) []robustRow {
	var out []robustRow
	for _, w := range []int{20, 30, 40, 50} {
		_, stress := affordabilityThreshold(x, w)
		byYear := make(map[int]float64, len(years))
		stressYears := 0
		for i, y := range years {
			if y >= spliceFirst && y <= spliceLast {
				continue
			}
			byYear[y] = stress[i]
			if stress[i] == 1 {
				stressYears++
			}
		}
		// Count contiguous episodes.
		episodes, run := 0, 0
		for i, y := range years {
			if y >= spliceFirst && y <= spliceLast {
				run = 0
				continue
			}
			if stress[i] == 1 {
				run++
				continue
			}
			if run > 0 {
				episodes++
				run = 0
			}
		}
		if run > 0 {
			episodes++
		}
		meanEpisode := 0.0
		if episodes > 0 {
			meanEpisode = float64(stressYears) / float64(episodes)
		}
		stressCycles := 0
		for _, c := range cycles {
			if !c.Reliable {
				continue
			}
			for y := c.Peak; y <= c.NextPeak; y++ {
				if byYear[y] == 1 {
					stressCycles++
					break
				}
			}
		}
		out = append(out, robustRow{
			Window:           w,
			StressYears:      stressYears,
			Episodes:         episodes,
			MeanEpisodeYears: meanEpisode,
			StressCycles:     stressCycles,
		})
	}
	return out
}

func writePhases(path string, phases []phase) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"phase", "start_year", "end_year", "years", "change_pct", "contains_stress", "spans_splice"}); err != nil {
		return err
	}
	for _, p := range phases {
		rec := []string{
			p.Kind,
			strconv.Itoa(p.StartYear),
			strconv.Itoa(p.EndYear),
			strconv.Itoa(p.Years),
			fmt.Sprintf("%.1f", p.ChangePct),
			flagStr(p.ContainsStress),
			flagStr(p.SpansSplice),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	return w.Error()
}

func writeCycles(path string, cycles []cycleRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	w := csv.NewWriter(f)
	defer w.Flush()

	header := []string{
		"peak", "trough", "next_peak", "years", "contraction_years", "expansion_years",
		"fall_pct", "rise_pct", "initial_fall_pct",
		"contains_stress", "spans_splice", "reliable",
	}
	if err := w.Write(header); err != nil {
		return err
	}
	round := func(v float64) string {
		if math.IsNaN(v) {
			return ""
		}
		return fmt.Sprintf("%.1f", v)
	}
	for _, c := range cycles {
		rec := []string{
			strconv.Itoa(c.Peak),
			strconv.Itoa(c.Trough),
			strconv.Itoa(c.NextPeak),
			strconv.Itoa(c.Years),
			strconv.Itoa(c.ContractionYears),
			strconv.Itoa(c.ExpansionYears),
			round(c.FallPct),
			round(c.RisePct),
			round(c.InitialFallPct),
			flagStr(c.ContainsStress),
			flagStr(c.SpansSplice),
			flagStr(c.Reliable),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	return w.Error()
}

func writeRobustness(path string, rows []robustRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"window_years", "stress_years", "episodes", "mean_episode_years", "stress_cycles"}); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{
			strconv.Itoa(r.Window),
			strconv.Itoa(r.StressYears),
			strconv.Itoa(r.Episodes),
			fmt.Sprintf("%.1f", r.MeanEpisodeYears),
			strconv.Itoa(r.StressCycles),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	return w.Error()
}

func flagStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
