package starfield

import (
	"image/color"
	"math"
)

const (
	half          = 128
	sevenEighths  = 228
	threeQuarters = 196

	// colorFudge dims a class's medColor/dimColor relative to its
	// brightColor.
	colorFudge = 2.0

	opaque = uint8(math.MaxUint8)
)

type classDetails struct {
	class       string
	brightColor color.RGBA
	medColor    color.RGBA
	dimColor    color.RGBA
	odds        float32
	fudge       float32
	minMass     float32
	deltaMass   float32
	minRadii    float32
	deltaRadii  float32
	minLum      float32
	deltaLum    float32
	pixels      int32
}

var (
	bright = uint8(math.MaxUint8)
	tween  = uint8(sevenEighths)
	med    = uint8(threeQuarters)
	dim    = uint8(half)

	classO = classDetails{
		class:       "O",
		brightColor: color.RGBA{R: 0, G: 0, B: bright, A: opaque},
		medColor:    color.RGBA{R: 0, G: 0, B: bright, A: opaque},
		dimColor:    color.RGBA{R: 0, G: 0, B: med, A: opaque},
		odds:        .0000003,
		fudge:       .0000000402,
		minMass:     16.00001,
		deltaMass:   243.2,
		minRadii:    6,
		deltaRadii:  17.3,
		minLum:      30000,
		deltaLum:    147000.2,
		pixels:      11,
	}

	classB = classDetails{
		class:       "B",
		brightColor: color.RGBA{R: dim, G: dim, B: bright, A: opaque},
		medColor:    color.RGBA{R: dim / colorFudge, G: dim / colorFudge, B: med, A: opaque},
		dimColor: color.RGBA{
			R: dim / (colorFudge * colorFudge),
			G: dim / (colorFudge * colorFudge), B: dim, A: opaque,
		},
		odds:       .0013,
		fudge:      .0003,
		minMass:    2.1,
		deltaMass:  13.9,
		minRadii:   1.8,
		deltaRadii: 4.8,
		minLum:     25,
		deltaLum:   29975,
		pixels:     8,
	}

	classA = classDetails{
		class:       "A",
		brightColor: color.RGBA{R: bright, G: bright, B: bright, A: opaque},
		medColor:    color.RGBA{R: med, G: med, B: med, A: opaque},
		dimColor:    color.RGBA{R: dim, G: dim, B: dim, A: opaque},
		odds:        .006,
		fudge:       .0018,
		minMass:     1.4,
		deltaMass:   .7,
		minRadii:    1.4,
		deltaRadii:  .4,
		minLum:      5,
		deltaLum:    20,
		pixels:      6,
	}

	classF = classDetails{
		class:       "F",
		brightColor: color.RGBA{R: bright, G: bright, B: tween, A: opaque},
		medColor:    color.RGBA{R: tween, G: tween, B: dim, A: opaque},
		dimColor:    color.RGBA{R: med, G: med, B: dim / colorFudge, A: opaque},
		odds:        .03,
		fudge:       .012,
		minMass:     1.04,
		deltaMass:   .36,
		minRadii:    1.15,
		deltaRadii:  .25,
		minLum:      1.5,
		deltaLum:    3.5,
		pixels:      5,
	}

	classG = classDetails{
		class:       "G",
		brightColor: color.RGBA{R: tween, G: tween, B: 0, A: opaque},
		medColor:    color.RGBA{R: med, G: med, B: 0, A: opaque},
		dimColor:    color.RGBA{R: dim, G: dim, B: 0, A: opaque},
		odds:        .076,
		fudge:       .01102,
		minMass:     .8,
		deltaMass:   .24,
		minRadii:    .96,
		deltaRadii:  .19,
		minLum:      .6,
		deltaLum:    .9,
		pixels:      4,
	}

	classK = classDetails{
		class:       "K",
		brightColor: color.RGBA{R: 0xFE, G: 0xD8, B: 0xB1, A: opaque},
		medColor:    color.RGBA{R: 3 * (0xFE / 4), G: 3 * (0xD8 / 4), B: 3 * (0xB1 / 4), A: opaque},
		dimColor:    color.RGBA{R: 0xFE / 2, G: uint8(0xD8) / colorFudge, B: uint8(0xB1) / colorFudge, A: opaque},
		odds:        .121,
		fudge:       .042,
		minMass:     .45,
		deltaMass:   .35,
		minRadii:    .7,
		deltaRadii:  .26,
		minLum:      .08,
		deltaLum:    .52,
		pixels:      3,
	}

	classM = classDetails{
		class:       "M",
		brightColor: color.RGBA{R: bright, G: 0, B: 0, A: opaque},
		medColor:    color.RGBA{R: med, G: 0, B: 0, A: opaque},
		dimColor:    color.RGBA{R: dim, G: 0, B: 0, A: opaque},
		odds:        .7645,
		fudge:       .04,
		minMass:     .08,
		deltaMass:   .37,
		minRadii:    .1,
		deltaRadii:  .6,
		minLum:      .0001,
		deltaLum:    .08,
		pixels:      2,
	}

	starDetailsByClass = [7]classDetails{classO, classB, classA, classF, classG, classK, classM}
	classByZoom        = [11]int{7, 7, 7, 7, 7, 7, 6, 5, 4, 3, 2}
)
