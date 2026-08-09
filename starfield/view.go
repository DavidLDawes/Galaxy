package starfield

// View describes the observer's current position and level of detail.
// ZoomIndex selects which star classes are generated (see classByZoom)
// and is derived from Zoom by the caller.
type View struct {
	Position  Position
	Zoom      uint32
	ZoomIndex uint32
}

// SectorIndexRange returns the inclusive range of sector indices (each
// sectorSize ly wide) that together cover the span [min, max].
func SectorIndexRange(min, max float32) (uint32, uint32) {
	return uint32(min) / sectorSize, uint32(max) / sectorSize
}

// GetGalaxyDetails returns every star visible in v, with DX/DY/DZ set to
// its position normalized into [0, displaySize) for rendering.
func GetGalaxyDetails(v View) []Star {
	xMin := v.Position.X
	yMin := v.Position.Y
	zMin := v.Position.Z
	xMax := v.Position.X + float32(v.Zoom)
	yMax := v.Position.Y + float32(v.Zoom)
	zMax := v.Position.Z + float32(v.Zoom)

	result := make([]Star, 0)

	sxMin, sxMax := SectorIndexRange(xMin, xMax)
	syMin, syMax := SectorIndexRange(yMin, yMax)
	szMin, szMax := SectorIndexRange(zMin, zMax)

	for sx := sxMin; sx <= sxMax; sx++ {
		for sy := syMin; sy <= syMax; sy++ {
			for sz := szMin; sz <= szMax; sz++ {
				for _, star := range GetSectorDetails(Sector{sx, sy, sz}, v.ZoomIndex) {
					if !(star.X < xMin) && !(star.X > xMax) &&
						!(star.Y < yMin) && !(star.Y > yMax) &&
						!(star.Z < zMin) && !(star.Z > zMax) {
						star.DX = (star.X - xMin) * displaySize / (xMax - xMin)
						star.DY = (star.Y - yMin) * displaySize / (yMax - yMin)
						star.DZ = (star.Z - zMin) * displaySize / (zMax - zMin)
						result = append(result, star)
					}
				}
			}
		}
	}

	return result
}
