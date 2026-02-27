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

type LinePoint struct {
	Value float64
	Label string
}

type LineChart struct {
	container *fyne.Container
	width     float32
	height    float32
	lineColor color.Color
	pointSize float32
	padding   float32
}

type LineSeries struct {
	Name   string
	Color  color.Color
	Points []LinePoint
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

func NewLineChart(width, height float32, lineColor color.Color) *LineChart {
	// Create main container with border
	bg := canvas.NewRectangle(color.Gray{0x99})
	bg.StrokeWidth = 2
	bg.StrokeColor = color.Gray{0x99}
	bg.FillColor = color.Transparent

	content := container.NewWithoutLayout()

	main := container.NewStack(bg, content)

	return &LineChart{
		container: main,
		width:     width,
		height:    height,
		lineColor: lineColor,
		pointSize: 6,
		padding:   40,
	}
}
