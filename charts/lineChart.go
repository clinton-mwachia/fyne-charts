package charts

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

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

func (l *LineChart) UpdateData(points []LinePoint) {
	content := l.container.Objects[1].(*fyne.Container)
	content.Objects = nil

	if len(points) < 2 {
		return
	}

	// Find max value
	var maxVal float64
	for _, p := range points {
		if p.Value > maxVal {
			maxVal = p.Value
		}
	}
	if maxVal == 0 {
		maxVal = 1
	}

	chartWidth := l.width - l.padding*2
	chartHeight := l.height - l.padding*2
	spacing := chartWidth / float32(len(points)-1)

	// Y Axis
	yAxis := canvas.NewLine(color.Black)
	yAxis.Position1 = fyne.NewPos(l.padding, l.padding)
	yAxis.Position2 = fyne.NewPos(l.padding, l.height-l.padding)
	yAxis.StrokeWidth = 2
	content.Add(yAxis)

	// X Axis
	xAxis := canvas.NewLine(color.Black)
	xAxis.Position1 = fyne.NewPos(l.padding, l.height-l.padding)
	xAxis.Position2 = fyne.NewPos(l.width-l.padding, l.height-l.padding)
	xAxis.StrokeWidth = 2
	content.Add(xAxis)

	var prevX, prevY float32

	for i, p := range points {
		x := l.padding + float32(i)*spacing
		y := l.height - l.padding - float32((p.Value/maxVal)*float64(chartHeight))

		// Draw point
		point := canvas.NewCircle(l.lineColor)
		point.Resize(fyne.NewSize(l.pointSize, l.pointSize))
		point.Move(fyne.NewPos(x-l.pointSize/2, y-l.pointSize/2))
		content.Add(point)

		// Draw line
		if i > 0 {
			line := canvas.NewLine(l.lineColor)
			line.StrokeWidth = 2
			line.Position1 = fyne.NewPos(prevX, prevY)
			line.Position2 = fyne.NewPos(x, y)
			content.Add(line)
		}

		// Value label
		valLabel := widget.NewLabel(fmt.Sprintf("%.0f", p.Value))
		valLabel.Move(fyne.NewPos(x-10, y-30))
		content.Add(valLabel)

		// X label
		xLabel := widget.NewLabel(p.Label)
		xLabel.Move(fyne.NewPos(x-10, l.height-l.padding+5))
		content.Add(xLabel)

		prevX = x
		prevY = y
	}

	// Max Y label
	maxLabel := widget.NewLabel(fmt.Sprintf("%.0f", maxVal))
	maxLabel.Move(fyne.NewPos(5, l.padding-30))
	content.Add(maxLabel)

	// Zero label
	zeroLabel := widget.NewLabel("0")
	zeroLabel.Move(fyne.NewPos(10, l.height-l.padding-10))
	content.Add(zeroLabel)

	l.container.Refresh()
}

func (l *LineChart) Container() *fyne.Container {
	return l.container
}
