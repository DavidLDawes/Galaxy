package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

// forcedDarkTheme always renders the dark variant of Fyne's default theme,
// ignoring the OS-level light/dark preference. theme.DarkTheme is
// deprecated for this purpose as of Fyne v2.8 in favor of a custom theme
// like this one.
type forcedDarkTheme struct {
	fyne.Theme
}

func (t forcedDarkTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(name, theme.VariantDark)
}

func main() {
	a := app.NewWithID("com.davidldawes.galaxy")
	a.Settings().SetTheme(forcedDarkTheme{Theme: theme.DefaultTheme()})
	w := a.NewWindow("Galaxy")
	controlsInit()
	w.Resize(fyne.NewSize(thousand, thousand))
	w.SetContent(Show(w))
	w.ShowAndRun()
}
