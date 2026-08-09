package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/davidldawes/galaxy/starfield"
)

func TestDrawFilledCircleColorsCenterAndMissesFarCorner(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 20, 20))
	want := color.RGBA{R: 200, G: 100, B: 50, A: opaque}

	drawFilledCircle(img, 10, 10, 3, want)

	if got := img.RGBAAt(10, 10); got != want {
		t.Errorf("center pixel = %+v, want %+v", got, want)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Errorf("far corner pixel = %+v, want untouched (zero value)", got)
	}
}

func TestDrawFilledCircleClipsToImageBounds(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	want := color.RGBA{R: 1, G: 2, B: 3, A: opaque}

	// Center is outside the image entirely; this must not panic and must
	// only paint pixels that fall within bounds.
	drawFilledCircle(img, -5, -5, 8, want)

	if got := img.RGBAAt(0, 0); got != want {
		t.Errorf("corner pixel = %+v, want %+v to have been clipped-in, not skipped entirely", got, want)
	}
	if got := img.RGBAAt(9, 9); got != (color.RGBA{}) {
		t.Errorf("far corner pixel = %+v, want untouched (zero value)", got)
	}
}

func TestRenderGalaxyProducesRequestedSizeImage(t *testing.T) {
	img := RenderGalaxy(nil, 250, 4)

	got := img.Bounds()
	if got.Dx() != 250 || got.Dy() != 250 {
		t.Errorf("RenderGalaxy() image size = %dx%d, want 250x250", got.Dx(), got.Dy())
	}
}

func TestRenderGalaxyPlotsStarAtItsDisplayPosition(t *testing.T) {
	star := starfield.Star{
		DX:          40,
		DY:          60,
		Pixels:      10,
		BrightColor: color.RGBA{R: 255, G: 255, B: 255, A: opaque},
	}

	img := RenderGalaxy([]starfield.Star{star}, 100, 0) // zoomIndex 0: no size fudge

	// radius = pixels/2 = 5, so the disc is centered at (DX+5, DY+5) = (45, 65).
	if got := img.RGBAAt(45, 65); got != star.BrightColor {
		t.Errorf("pixel at star center = %+v, want %+v", got, star.BrightColor)
	}
	if got := img.RGBAAt(0, 0); got.A != opaque {
		t.Errorf("background pixel alpha = %d, want fully opaque (%d)", got.A, opaque)
	}
}
