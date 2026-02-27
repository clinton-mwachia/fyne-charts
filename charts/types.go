package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

type BarChart struct {
	container *fyne.Container
	maxHeight float32
	barWidth  float32
	spacing   float32
}

func NewBarChart(maxHeight, barWidth, spacing float32) *BarChart {
	// Create main container with border
	mainBorder := canvas.NewRectangle(color.Gray{0x99})
	mainBorder.StrokeWidth = 2
	mainBorder.StrokeColor = color.Gray{0x99}
	mainBorder.FillColor = color.Transparent

	innerContainer := container.NewHBox()
	paddedContainer := container.NewPadded(innerContainer)

	mainContainer := container.NewStack(mainBorder, paddedContainer)

	return &BarChart{
		container: mainContainer,
		maxHeight: maxHeight,
		barWidth:  barWidth,
		spacing:   spacing,
	}
}
