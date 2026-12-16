package housecycles

import "math"

// phase is one leg of a housing cycle between two turning points.
type phase struct {
	Kind           string // expansion or contraction
	StartYear      int
	EndYear        int
	Years          int
	ChangePct      float64
	ContainsStress bool
	SpansSplice    bool
}

type turningPoint struct {
	Year  int
	Kind  string // P or T
	Value float64
}

// findTurningPoints applies the Harding-Pagan rule used by Bracke (2013) and
// adopted by Shmygel and Hoesli (2025): a local maximum if the two years on
// each side are lower, a local minimum if they are higher. Consecutive points
// of the same kind are reduced to one, keeping the larger absolute change from
// the preceding opposite point.
func findTurningPoints(years []int, values []float64) []turningPoint {
	n := len(values)
	var candidates []turningPoint
	for t := 2; t < n-2; t++ {
		v := values[t]
		if v > values[t-1] && v > values[t-2] && v > values[t+1] && v > values[t+2] {
			candidates = append(candidates, turningPoint{Year: years[t], Kind: "P", Value: v})
			continue
		}
		if v < values[t-1] && v < values[t-2] && v < values[t+1] && v < values[t+2] {
			candidates = append(candidates, turningPoint{Year: years[t], Kind: "T", Value: v})
		}
	}

	var out []turningPoint
	for _, c := range candidates {
		if len(out) == 0 {
			out = append(out, c)
			continue
		}
		last := out[len(out)-1]
		if last.Kind != c.Kind {
			if c.Year-last.Year < 1 {
				continue
			}
			out = append(out, c)
			continue
		}
		// Same kind twice: keep the larger absolute move from the preceding
		// opposite turning point. With no such point, keep the more extreme.
		keep := c
		if len(out) >= 2 {
			base := out[len(out)-2].Value
			if base > 0 && c.Value > 0 {
				if math.Abs(math.Log(last.Value/base)) >= math.Abs(math.Log(c.Value/base)) {
					keep = last
				}
			}
		} else if (c.Kind == "P" && last.Value > c.Value) || (c.Kind == "T" && last.Value < c.Value) {
			keep = last
		}
		out[len(out)-1] = keep
	}
	return out
}

// buildPhases turns an alternating sequence of turning points into expansions
// and contractions, and records whether a phase contains an affordability
// stress year and whether it crosses a data-quality window.
func buildPhases(points []turningPoint, stress map[int]float64, spliceFirst, spliceLast int) []phase {
	var out []phase
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		kind := "expansion"
		if a.Kind == "P" {
			kind = "contraction"
		}
		change := (b.Value/a.Value - 1) * 100
		if kind == "contraction" {
			// Report contractions as a negative change.
			change = -math.Abs(change)
		} else {
			change = math.Abs(change)
		}
		containsStress := false
		for y := a.Year; y <= b.Year; y++ {
			if stress[y] == 1 {
				containsStress = true
				break
			}
		}
		spans := a.Year <= spliceLast && b.Year >= spliceFirst
		out = append(out, phase{
			Kind:           kind,
			StartYear:      a.Year,
			EndYear:        b.Year,
			Years:          b.Year - a.Year,
			ChangePct:      change,
			ContainsStress: containsStress,
			SpansSplice:    spans,
		})
	}
	return out
}
