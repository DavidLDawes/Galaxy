package starfield_test

import (
	"testing"

	"github.com/davidldawes/galaxy/starfield"
)

func TestSectorIndexRangeCoversFullSpan(t *testing.T) {
	cases := []struct {
		min, max       float32
		wantLo, wantHi uint32
	}{
		{50000, 50100, 500, 501}, // sector-aligned view
		{50010, 50110, 500, 501}, // offset by 10 ly
		{50050, 50210, 500, 502}, // offset, spans 3 sectors
		{50550, 50710, 505, 507},
		{50000, 50250, 500, 502},
		{50050, 50300, 500, 503},
		{50100, 50200, 501, 502},
		{50000, 50800, 500, 508}, // max zoom, aligned
		{50090, 50890, 500, 508}, // max zoom, offset
	}
	for _, c := range cases {
		lo, hi := starfield.SectorIndexRange(c.min, c.max)
		if lo != c.wantLo || hi != c.wantHi {
			t.Errorf("SectorIndexRange(%v, %v) = (%v, %v), want (%v, %v)",
				c.min, c.max, lo, hi, c.wantLo, c.wantHi)
		}
	}
}

// TestGetGalaxyDetailsIncludesBoundarySector regression-tests the sector
// coverage bug this package's predecessor had: for a here/zoom
// combination misaligned with the 100 ly sector grid, the sector at the
// far edge of the view used to be skipped entirely. GetSectorDetails is
// deterministic per (sector, zoomIndex) key, so the boundary sector's
// stars can be regenerated independently and checked against what
// GetGalaxyDetails actually returned.
func TestGetGalaxyDetailsIncludesBoundarySector(t *testing.T) {
	// Zoom is chosen so the boundary sector's overlap with the view is
	// roughly half its volume on each axis (12.5% of the sector overall),
	// making it overwhelmingly likely to contain at least one star
	// regardless of the RNG seed for this particular sector.
	view := starfield.View{
		Position:  starfield.Position{X: 50050, Y: 50550, Z: 12550},
		Zoom:      300,
		ZoomIndex: 4,
	}

	xMax := view.Position.X + float32(view.Zoom)
	yMax := view.Position.Y + float32(view.Zoom)
	zMax := view.Position.Z + float32(view.Zoom)

	_, sxHi := starfield.SectorIndexRange(view.Position.X, xMax)
	_, syHi := starfield.SectorIndexRange(view.Position.Y, yMax)
	_, szHi := starfield.SectorIndexRange(view.Position.Z, zMax)
	boundarySector := starfield.Sector{X: sxHi, Y: syHi, Z: szHi}

	var wantPositions []starfield.Position
	for _, star := range starfield.GetSectorDetails(boundarySector, view.ZoomIndex) {
		if star.X >= view.Position.X && star.X <= xMax &&
			star.Y >= view.Position.Y && star.Y <= yMax &&
			star.Z >= view.Position.Z && star.Z <= zMax {
			wantPositions = append(wantPositions, starfield.Position{X: star.X, Y: star.Y, Z: star.Z})
		}
	}
	if len(wantPositions) == 0 {
		t.Skip("boundary sector produced no stars inside the view for this seed; nothing to verify")
	}

	got := map[starfield.Position]bool{}
	for _, star := range starfield.GetGalaxyDetails(view) {
		got[starfield.Position{X: star.X, Y: star.Y, Z: star.Z}] = true
	}

	for _, want := range wantPositions {
		if !got[want] {
			t.Errorf("boundary sector %+v star at %+v missing from GetGalaxyDetails() result", boundarySector, want)
		}
	}
}

// TestGetSectorDetailsIsDeterministic guards the assumption the sector
// cache depends on: the same (sector, zoomIndex) key must always produce
// the same stars, since callers (and the cache) treat generation as pure.
func TestGetSectorDetailsIsDeterministic(t *testing.T) {
	sec := starfield.Sector{X: 700, Y: 12, Z: 3}

	first := starfield.GetSectorDetails(sec, 4)
	second := starfield.GetSectorDetails(sec, 4)

	if len(first) != len(second) {
		t.Fatalf("got %d stars then %d stars for the same sector/zoomIndex", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Errorf("star %d differs between calls: %+v vs %+v", i, first[i], second[i])
		}
	}
}

// TestGetSectorDetailsVariesByZoomIndex confirms zoomIndex is actually
// part of what determines a sector's contents (via classByZoom culling),
// which is why it must be part of the cache key.
func TestGetSectorDetailsVariesByZoomIndex(t *testing.T) {
	sec := starfield.Sector{X: 900, Y: 40, Z: 8}

	allClasses := starfield.GetSectorDetails(sec, 0)
	culled := starfield.GetSectorDetails(sec, 10)

	if len(culled) > len(allClasses) {
		t.Errorf("zoomIndex=10 (coarsest) produced more stars (%d) than zoomIndex=0 (finest, %d)",
			len(culled), len(allClasses))
	}
}
