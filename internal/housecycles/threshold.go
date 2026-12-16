package housecycles

import (
	"math"
	"sort"
)

// affordabilityThreshold reproduces the detector used by Shmygel and Hoesli
// (2025): a Huber moving average over a centred 30-year window, plus one
// standard deviation of the same window. A ratio above the threshold is
// treated as affordability stress.
//
// The window runs from t-15 to t+14 inclusive, which is the convention in
// their Appendix E, and is clipped at the ends of the sample.
func affordabilityThreshold(x []float64, window int) (threshold []float64, stress []float64) {
	n := len(x)
	threshold = make([]float64, n)
	stress = make([]float64, n)
	half := window / 2
	for t := 0; t < n; t++ {
		lo := t - half
		hi := lo + window - 1
		if lo < 0 {
			lo = 0
		}
		if hi > n-1 {
			hi = n - 1
		}
		win := x[lo : hi+1]
		mu := huberLocation(win)
		threshold[t] = mu + sampleSD(win, mu)
		if x[t] > threshold[t] {
			stress[t] = 1
		}
	}
	return threshold, suppressIsolatedSignals(stress)
}

// huberLocation returns the Huber M-estimator of location with the tuning
// constant set to 1.5 times the median absolute deviation, solved by
// iteratively reweighted least squares.
func huberLocation(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	mu := median(v)
	dev := make([]float64, len(v))
	for i, x := range v {
		dev[i] = math.Abs(x - mu)
	}
	delta := 1.5 * median(dev)
	if delta <= 0 {
		return mu
	}
	for iter := 0; iter < 200; iter++ {
		var num, den float64
		for _, x := range v {
			d := math.Abs(x - mu)
			w := 1.0
			if d > delta {
				w = delta / d
			}
			num += w * x
			den += w
		}
		if den == 0 {
			return mu
		}
		next := num / den
		if math.Abs(next-mu) < 1e-12 {
			return next
		}
		mu = next
	}
	return mu
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := make([]float64, len(v))
	copy(s, v)
	sort.Float64s(s)
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}

func sampleSD(v []float64, mean float64) float64 {
	if len(v) < 2 {
		return 0
	}
	var sumSq float64
	for _, x := range v {
		d := x - mean
		sumSq += d * d
	}
	return math.Sqrt(sumSq / float64(len(v)-1))
}

// suppressIsolatedSignals drops a single stressed year that stands alone,
// matching the clean-up rule in the paper: a signal in one year with no
// signal in the two preceding and two following years is discarded.
func suppressIsolatedSignals(stress []float64) []float64 {
	out := make([]float64, len(stress))
	copy(out, stress)
	for i := range out {
		if out[i] != 1 {
			continue
		}
		neighbours := func(j int) bool {
			return j >= 0 && j < len(out) && out[j] == 1
		}
		if !neighbours(i-1) && !neighbours(i-2) && !neighbours(i+1) && !neighbours(i+2) {
			out[i] = 0
		}
	}
	return out
}
