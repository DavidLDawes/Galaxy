// Package render rasterizes a slice of starfield.Star into a single
// image, rather than requiring one drawable object per star. A view can
// contain hundreds of thousands of stars, more than a retained-mode
// scene graph (like Fyne's) can lay out at interactive speed; a
// fixed-size pixel buffer keeps the cost proportional to screen area
// instead of star count.
package render

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/davidldawes/galaxy/starfield"
)

const (
	// Star classes are culled by zoomIndex (see starfield.GetSectorDetails);
	// past these thresholds, remaining stars are also drawn smaller so a
	// zoomed-out, star-dense view doesn't turn into a solid sheet of color.
	middleZoomIndex = 4
	bigZoomIndex    = 8
	sizeFudge       = 2.0

	opaque = uint8(255)
)

// RenderGalaxy rasterizes stars (as returned by starfield.GetGalaxyDetails,
// whose DX/DY are normalized into [0, 1000)) into a size x size RGBA
// image against a black background.
func RenderGalaxy(stars []starfield.Star, size int, zoomIndex uint32) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{A: opaque}}, image.Point{}, draw.Src)

	fudgePixels := float32(1.0)
	if zoomIndex > middleZoomIndex {
		fudgePixels /= sizeFudge
	}
	if zoomIndex > bigZoomIndex {
		fudgePixels /= sizeFudge
	}

	for _, nextStar := range stars {
		radius := float32(nextStar.Pixels) * fudgePixels / 2
		centerX := nextStar.DX + radius
		centerY := nextStar.DY + radius
		drawFilledCircle(img, centerX, centerY, radius, nextStar.BrightColor)
	}

	return img
}

// drawFilledCircle plots a filled disc of the given color into img,
// clipped to its bounds.
func drawFilledCircle(img *image.RGBA, centerX, centerY, radius float32, col color.RGBA) {
	if radius < 0.5 {
		radius = 0.5
	}
	radiusSq := radius * radius

	bounds := img.Bounds()
	minX := clampInt(int(centerX-radius), bounds.Min.X, bounds.Max.X-1)
	maxX := clampInt(int(centerX+radius), bounds.Min.X, bounds.Max.X-1)
	minY := clampInt(int(centerY-radius), bounds.Min.Y, bounds.Max.Y-1)
	maxY := clampInt(int(centerY+radius), bounds.Min.Y, bounds.Max.Y-1)

	for y := minY; y <= maxY; y++ {
		dy := float32(y) + 0.5 - centerY
		for x := minX; x <= maxX; x++ {
			dx := float32(x) + 0.5 - centerX
			if dx*dx+dy*dy <= radiusSq {
				img.SetRGBA(x, y, col)
			}
		}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
