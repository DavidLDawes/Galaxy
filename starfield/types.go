// Package starfield generates a procedural galaxy's worth of stars. It
// has no dependency on how (or whether) the result is displayed: callers
// pass a View and get back the Stars visible within it.
package starfield

import "image/color"

// Position is a location in light years within the galaxy.
type Position struct {
	X float32
	Y float32
	Z float32
}

// Sector identifies one sectorSize^3 ly cube of the galaxy. Star
// generation is deterministic per Sector (see getHash), which is what
// makes per-sector caching possible.
type Sector struct {
	X uint32
	Y uint32
	Z uint32
}

// Star describes a single generated star: its physical properties, its
// world position, its position within its own Sector, and (once resolved
// by GetGalaxyDetails) its position normalized into display space.
type Star struct {
	Class       string
	BrightColor color.RGBA
	MedColor    color.RGBA
	DimColor    color.RGBA
	Pixels      int32
	Mass        float32
	Radii       float32
	Luminance   float32

	// World position, in light years.
	X float32
	Y float32
	Z float32

	// Position within its sector, 0 <= SX, SY, SZ < sectorSize.
	SX float32
	SY float32
	SZ float32

	// Position normalized into the fixed displaySize display space.
	DX float32
	DY float32
	DZ float32
}

// Galaxy extents, in light years.
const (
	XMin = 0
	XMax = 100000
	YMin = 0
	YMax = 100000
	ZMin = 0
	ZMax = 25000
)

// sectorSize is the edge length, in light years, of one generation
// Sector, and displaySize is the fixed width of the normalized display
// space that GetGalaxyDetails projects DX/DY/DZ into.
const (
	sectorSize  = 100
	displaySize = 1000
)
