package housecycles

import (
	"math"
	"testing"
)

func TestFindTurningPointsDetectsPeakAndTrough(t *testing.T) {
	years := []int{1990, 1991, 1992, 1993, 1994, 1995, 1996, 1997, 1998, 1999}
	values := []float64{10, 12, 15, 20, 25, 22, 18, 14, 16, 19}
	points := findTurningPoints(years, values)
	if len(points) != 2 {
		t.Fatalf("got %d turning points, want 2: %+v", len(points), points)
	}
	if points[0].Kind != "P" || points[0].Year != 1994 {
		t.Fatalf("first point %+v, want peak at 1994", points[0])
	}
	if points[1].Kind != "T" || points[1].Year != 1997 {
		t.Fatalf("second point %+v, want trough at 1997", points[1])
	}
}

func TestFindTurningPointsKeepLargerMove(t *testing.T) {
	years := []int{1990, 1991, 1992, 1993, 1994, 1995, 1996, 1997, 1998, 1999, 2000, 2001}
	// Two nearby peaks; the later one is larger from the preceding trough.
	values := []float64{5, 6, 10, 8, 9, 14, 9, 8, 7, 6, 7, 8}
	points := findTurningPoints(years, values)
	for i := 1; i < len(points); i++ {
		if points[i].Kind == points[i-1].Kind {
			t.Fatalf("points not alternating: %+v", points)
		}
	}
	if len(points) < 2 {
		t.Fatalf("too few points: %+v", points)
	}
}

func TestBuildPhasesAlternates(t *testing.T) {
	points := []turningPoint{
		{Year: 2000, Kind: "P", Value: 100},
		{Year: 2003, Kind: "T", Value: 80},
		{Year: 2008, Kind: "P", Value: 140},
	}
	stress := map[int]float64{2008: 1}
	phases := buildPhases(points, stress, 1942, 1952)
	if len(phases) != 2 {
		t.Fatalf("got %d phases, want 2", len(phases))
	}
	if phases[0].Kind != "contraction" || math.Abs(phases[0].ChangePct+20) > 1e-9 {
		t.Fatalf("first phase %+v", phases[0])
	}
	if phases[1].Kind != "expansion" || math.Abs(phases[1].ChangePct-75) > 1e-9 {
		t.Fatalf("second phase %+v", phases[1])
	}
	if !phases[1].ContainsStress {
		t.Fatal("expansion should contain stress")
	}
	if phases[0].ContainsStress {
		t.Fatal("contraction should not contain stress")
	}
}
