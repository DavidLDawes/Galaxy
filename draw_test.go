package main

import "testing"

func TestZoomToIndex(t *testing.T) {
	cases := []struct {
		zoomValue uint32
		want      uint32
	}{
		{10, 2},
		{31, 2},
		{32, 3},
		{99, 3},
		{100, 4},
		{199, 4},
		{200, 5},
		{300, 6},
		{500, 8},
		{800, 9},
		{1000, 10},
	}
	for _, c := range cases {
		if got := zoomToIndex(c.zoomValue); got != c.want {
			t.Errorf("zoomToIndex(%d) = %d, want %d", c.zoomValue, got, c.want)
		}
	}
}

// TestStepSelectionDoesNotAffectZoomIndex guards against the step
// dropdown and zoom slider being cross-wired again: selecting a step
// size must never change zoomIndex, since zoomIndex controls which star
// classes are culled and is derived solely from the zoom slider.
func TestStepSelectionDoesNotAffectZoomIndex(t *testing.T) {
	origZoomIndex := zoomIndex
	defer func() { zoomIndex = origZoomIndex }()

	zoomIndex = 7
	if got := stepNameToValue("1000"); got != 1000 {
		t.Errorf("stepNameToValue(%q) = %d, want 1000", "1000", got)
	}
	if zoomIndex != 7 {
		t.Errorf("stepNameToValue mutated zoomIndex to %d, want unchanged 7", zoomIndex)
	}

	if got := stepNameToValue("unknown"); got != defaultStep {
		t.Errorf("stepNameToValue(%q) = %d, want defaultStep %d", "unknown", got, defaultStep)
	}
	if zoomIndex != 7 {
		t.Errorf("stepNameToValue mutated zoomIndex to %d, want unchanged 7", zoomIndex)
	}
}
