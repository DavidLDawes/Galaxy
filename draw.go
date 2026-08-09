package main

import (
	"fmt"
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/davidldawes/galaxy/render"
	"github.com/davidldawes/galaxy/starfield"
)

type named struct {
	name  string
	value uint32
	index uint32
}

// Controls
// Zoom slider
const (
	defaultZoom       = uint32(hundred)
	stepString        = tenString
	defaultStep       = uint32(ten)
	defaultStepString = stepString
)

var (
	zoom        = defaultZoom
	zoomSlider  *widget.Slider
	sliderLabel *widget.Label
	stepSelect  *widget.Select
	step        = defaultStep
	stepLabel   *widget.Label
	xSup        *widget.Button
	xSDown      *widget.Button
	xLabel      *widget.Label
	ySup        *widget.Button
	ySDown      *widget.Button
	yLabel      *widget.Label
	zSup        *widget.Button
	zSDown      *widget.Button
	zLabel      *widget.Label
	xCluster    *fyne.Container
	yCluster    *fyne.Container
	zCluster    *fyne.Container

	// Star Screen
	origin = fyne.NewPos(0, 0)
	here   = starfield.Position{X: 50000.0, Y: 50000.0, Z: 12500.0}

	scale      = scaleFactor
	windowSize = fyne.NewSize(scale, scale)

	zooms = []named{
		{"1", 1, 0},
		{"3", 3, 1},
		{"10", 10, 2},
		{"32", 32, 3},
		{"100", 100, 4},
		{"200", 200, 5},
		{"300", 300, 6},
		{"400", 400, 7},
		{"500", 500, 8},
		{"750", 750, 9},
		{"1000", 1000, 10},
	}
)

func stepNameToValue(name string) uint32 {
	for _, nextZoom := range zooms {
		if name == nextZoom.name {
			return nextZoom.value
		}
	}

	return defaultStep
}

var zoomIndex = zoomToIndex(defaultZoom)

// zoomToIndex maps a raw zoom value (in light years) to the coarsest
// entry in zooms whose value does not exceed it. The result selects how
// many star classes starfield.GetSectorDetails generates, so it must be
// driven by the zoom slider alone, never by the (unrelated) step size
// selector.
func zoomToIndex(zoomValue uint32) uint32 {
	index := uint32(0)
	for _, nextZoom := range zooms {
		if zoomValue >= nextZoom.value {
			index = nextZoom.index
		}
	}

	return index
}

func controlsInit() {
	zoomStrings := make([]string, len(zooms))
	for i := 0; i < len(zooms); i++ {
		zoomStrings[i] = zooms[i].name
	}
	zoomSlider = &widget.Slider{
		Value:       0,
		Min:         ten,
		Max:         eightHundred,
		Step:        1,
		Orientation: widget.Horizontal,
		OnChanged:   sliderUpdate,
	}
	sliderLabel = widget.NewLabel("Select Zoom Factor\n   in light years\n       100")

	stepSelect = widget.NewSelect(zoomStrings, selectStep)
	stepSelect.Selected = defaultStepString
	stepLabel = widget.NewLabel("Select step size\n   in light years")

	xSup = widget.NewButton("Step X+", xSInc)
	xSDown = widget.NewButton("Step X-", xSDec)
	xLabel = widget.NewLabel(fmt.Sprintf("X position\n%f", here.X))
	xCluster = container.NewVBox(container.NewHBox(xSup, xSDown), xLabel)

	ySup = widget.NewButton("Step Y+", ySInc)
	ySDown = widget.NewButton("Step Y-", ySDec)
	yLabel = widget.NewLabel(fmt.Sprintf("Y position\n%f", here.Y))
	yCluster = container.NewVBox(container.NewHBox(ySup, ySDown), yLabel)

	zSup = widget.NewButton("Step Z+", zSInc)
	zSDown = widget.NewButton("Step Z-", zSDec)
	zLabel = widget.NewLabel(fmt.Sprintf("Z position\n%f", here.Z))
	zCluster = container.NewVBox(container.NewHBox(zSup, zSDown), zLabel)
}

func sliderUpdate(zoomFactor float64) {
	zoom = uint32(zoomFactor)
	zoomIndex = zoomToIndex(zoom)
	sliderLabel.SetText(fmt.Sprint("Select Zoom Factor\n   in light years\n       ", zoom))
	refreshGalaxyView()
}

func selectStep(selection string) {
	step = stepNameToValue(selection)
}

var starImage *canvas.Image

func currentView() starfield.View {
	return starfield.View{Position: here, Zoom: zoom, ZoomIndex: zoomIndex}
}

// renderCurrentView generates the stars visible from here at the current
// zoom and rasterizes them into a single image, ready to assign to
// starImage.Image.
func renderCurrentView() *image.RGBA {
	stars := starfield.GetGalaxyDetails(currentView())
	return render.RenderGalaxy(stars, int(scale), zoomIndex)
}

// refreshGalaxyView re-rasterizes the current view and repaints the
// existing image object in place, instead of tearing down and rebuilding
// the whole widget tree (as the old per-star-object renderer required).
func refreshGalaxyView() {
	starImage.Image = renderCurrentView()
	starImage.Refresh()
}

var leftHandSide *fyne.Container

func Show(win fyne.Window) fyne.CanvasObject {
	starImage = canvas.NewImageFromImage(renderCurrentView())
	starImage.FillMode = canvas.ImageFillStretch
	starImage.ScaleMode = canvas.ImageScalePixels
	starImage.SetMinSize(windowSize)
	starImage.Move(origin)
	starImage.Resize(windowSize)

	leftHandSide = container.NewVBox(xCluster, yCluster, zCluster, stepLabel,
		fyne.Widget(stepSelect),
		sliderLabel, zoomSlider)
	screen := container.NewHBox(leftHandSide, starImage)
	win.SetContent(screen)

	return screen
}

func xSInc() {
	here.X += float32(step)
	if here.X > starfield.XMax {
		here.X = starfield.XMax
	}
	xLabel.SetText(fmt.Sprintf("X position\n%f", here.X))
	leftHandSide.Refresh()
	refreshGalaxyView()
}

func xSDec() {
	here.X -= float32(step)
	if here.X < starfield.XMin {
		here.X = starfield.XMin
	}
	xLabel.SetText(fmt.Sprintf("X position\n%f", here.X))
	leftHandSide.Refresh()
	refreshGalaxyView()
}

func ySInc() {
	here.Y += float32(step)
	if here.Y > starfield.YMax {
		here.Y = starfield.YMax
	}
	yLabel.SetText(fmt.Sprintf("Y position\n%f", here.Y))
	leftHandSide.Refresh()
	refreshGalaxyView()
}

func ySDec() {
	here.Y -= float32(step)
	if here.Y < starfield.YMin {
		here.Y = starfield.YMin
	}
	yLabel.SetText(fmt.Sprintf("Y position\n%f", here.Y))
	leftHandSide.Refresh()
	refreshGalaxyView()
}

func zSInc() {
	here.Z += float32(step)
	if here.Z > starfield.ZMax {
		here.Z = starfield.ZMax
	}
	zLabel.SetText(fmt.Sprintf("Z position\n%f", here.Z))
	leftHandSide.Refresh()
	refreshGalaxyView()
}

func zSDec() {
	here.Z -= float32(step)
	if here.Z < starfield.ZMin {
		here.Z = starfield.ZMin
	}
	zLabel.SetText(fmt.Sprintf("Z position\n%f", here.Z))
	leftHandSide.Refresh()
	refreshGalaxyView()
}
