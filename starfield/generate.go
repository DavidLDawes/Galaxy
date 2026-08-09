package starfield

import "math/rand/v2"

func getStarDetails(details classDetails, sec Sector, rng *rand.Rand) []Star {
	stars := make([]Star, 0)
	loopSize := int32(423.728813559 * (details.odds - details.fudge + 2*details.fudge*rng.Float32()))
	for i := 0; i < int(loopSize); i++ {
		nextStar := Star{}
		random1 := rng.Float32()
		nextStar.SX = rng.Float32() * sectorSize
		nextStar.SY = rng.Float32() * sectorSize
		nextStar.SZ = rng.Float32() * sectorSize
		nextStar.X = float32(sec.X)*sectorSize + nextStar.SX
		nextStar.Y = float32(sec.Y)*sectorSize + nextStar.SY
		nextStar.Z = float32(sec.Z)*sectorSize + nextStar.SZ
		nextStar.Class = details.class
		nextStar.BrightColor = details.brightColor
		nextStar.DimColor = details.dimColor
		nextStar.Mass = details.minMass + details.deltaMass*random1
		nextStar.Radii = details.minRadii + random1*details.deltaRadii
		nextStar.Luminance = details.minLum + random1*details.deltaLum
		nextStar.Pixels = details.pixels
		stars = append(stars, nextStar)
	}

	return stars
}

// GetSectorDetails returns every star generated for sec at the given
// zoomIndex (which determines how many star classes are included; see
// classByZoom). Results are cached, since sec+zoomIndex fully determines
// the output.
func GetSectorDetails(sec Sector, zoomIndex uint32) []Star {
	key := sectorCacheKey{sector: sec, zoomIndex: zoomIndex}
	if stars, ok := cache.get(key); ok {
		return stars
	}

	result := make([]Star, 0)
	rng := getHash(sec)
	classCount := 0
	for _, details := range starDetailsByClass {
		result = append(result, getStarDetails(details, sec, rng)...)
		classCount++
		if classCount > classByZoom[zoomIndex] {
			break
		}
	}

	cache.put(key, result)

	return result
}
