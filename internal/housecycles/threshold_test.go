package housecycles

import (
	"math"
	"testing"
)

func TestHuberLocationIgnoresOutlier(t *testing.T) {
	v := []float64{10, 10, 10, 10, 10, 10, 10, 10, 10, 1000}
	got := huberLocation(v)
	if math.Abs(got-10) > 0.5 {
		t.Fatalf("got %v, want close to 10", got)
	}
}

func TestHuberLocationMatchesMedianForSymmetricWindow(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5}
	got := huberLocation(v)
	if math.Abs(got-3) > 0.2 {
		t.Fatalf("got %v, want close to 3", got)
	}
}

func TestAffordabilityThresholdFlagsSpike(t *testing.T) {
	x := make([]float64, 60)
	for i := range x {
		x[i] = 3
	}
	// Two consecutive elevated years survive the clean-up rule; a single year
	// would be suppressed as an isolated signal.
	x[30] = 9
	x[31] = 9
	threshold, stress := affordabilityThreshold(x, 30)
	if x[30] <= threshold[30] {
		t.Fatalf("threshold %v did not sit below the spike", threshold[30])
	}
	if stress[30] != 1 {
		t.Fatal("spike not flagged as stress")
	}
	if stress[10] != 0 {
		t.Fatal("flat region flagged as stress")
	}
}

func TestSuppressIsolatedSignals(t *testing.T) {
	in := make([]float64, 20)
	in[5] = 1
	in[10] = 1
	in[11] = 1
	out := suppressIsolatedSignals(in)
	if out[5] != 0 {
		t.Fatal("isolated signal should be removed")
	}
	if out[10] != 1 || out[11] != 1 {
		t.Fatal("run of two should be retained")
	}
}
