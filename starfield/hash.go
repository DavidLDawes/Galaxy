package starfield

import "math/rand/v2"

// getHash derives a deterministic RNG seeded from a sector's coordinates,
// so the same sector always generates the same stars.
func getHash(aSector Sector) *rand.Rand {
	s1, s2 := sectorSeed(aSector)
	return rand.New(rand.NewPCG(s1, s2))
}

// sectorSeed mixes a sector's three coordinates into two 64-bit seed
// words using a splitmix64-style bit mixer. This is just "turn three
// small integers into a well-distributed seed," which doesn't need a
// hashing library.
func sectorSeed(sec Sector) (uint64, uint64) {
	h := uint64(sec.X)*0x9E3779B97F4A7C15 ^
		uint64(sec.Y)*0xC2B2AE3D27D4EB4F ^
		uint64(sec.Z)*0x165667B19E3779F9

	return mix64(h), mix64(h ^ 0xD6E8FEB86659FD93)
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31

	return x
}
