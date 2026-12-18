package fynecharts

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewLineChart(title string, width, height float32, lineColor color.Color) *LineChart {
	bg := canvas.NewRectangle(color.Transparent)
	bg.StrokeWidth = 2
	bg.StrokeColor = color.Gray{0x99}

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	if title == "" {
		titleLabel.Hide()
	}

	content := container.NewWithoutLayout()
	wrappedContent := container.NewGridWrap(fyne.NewSize(width, height), content)
	body := container.NewBorder(titleLabel, nil, nil, nil, wrappedContent)
	main := container.NewStack(bg, container.NewPadded(body))

	l := &LineChart{
		Title:      title,
		Width:      width,
		Height:     height,
		LineColor:  lineColor,
		PointSize:  6,
		Padding:    40,
		container:  main,
		titleLabel: titleLabel,
		content:    content,
	}
	l.ExtendBaseWidget(l)
	return l
}

func (l *LineChart) UpdateData(points []LinePoint) {
	l.syncTitle()
	l.content.Objects = nil

	if len(points) < 2 {
		l.Refresh()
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

	chartWidth := l.Width - l.Padding*2
	chartHeight := l.Height - l.Padding*2
	spacing := chartWidth / float32(len(points)-1)

	axisColor := theme.Color(theme.ColorNameForeground)

	// Y Axis
	yAxis := canvas.NewLine(axisColor)
	yAxis.Position1 = fyne.NewPos(l.Padding, l.Padding)
	yAxis.Position2 = fyne.NewPos(l.Padding, l.Height-l.Padding)
	yAxis.StrokeWidth = 2
	l.content.Add(yAxis)

	// X Axis
	xAxis := canvas.NewLine(axisColor)
	xAxis.Position1 = fyne.NewPos(l.Padding, l.Height-l.Padding)
	xAxis.Position2 = fyne.NewPos(l.Width-l.Padding, l.Height-l.Padding)
	xAxis.StrokeWidth = 2
	l.content.Add(xAxis)

	lineCol := l.LineColor
	if lineCol == nil {
		lineCol = theme.Color(theme.ColorNamePrimary)
	}

	var prevX, prevY float32

	for i, p := range points {
		x := l.Padding + float32(i)*spacing
		y := l.Height - l.Padding - float32((p.Value/maxVal)*float64(chartHeight))

		// Draw point
		point := canvas.NewCircle(lineCol)
		point.Resize(fyne.NewSize(l.PointSize, l.PointSize))
		point.Move(fyne.NewPos(x-l.PointSize/2, y-l.PointSize/2))
		l.content.Add(point)

		// Draw line
		if i > 0 {
			line := canvas.NewLine(lineCol)
			line.StrokeWidth = 2
			line.Position1 = fyne.NewPos(prevX, prevY)
			line.Position2 = fyne.NewPos(x, y)
			l.content.Add(line)
		}

		// Value label
		valStr := fmt.Sprintf("%.0f", p.Value)
		if l.ValueFormatter != nil {
			valStr = l.ValueFormatter(p.Value)
		}
		valLabel := widget.NewLabel(valStr)
		valLabel.Move(fyne.NewPos(x-10, y-30))
		l.content.Add(valLabel)

		// X label
		xLabel := widget.NewLabel(p.Label)
		xLabel.Move(fyne.NewPos(x-10, l.Height-l.Padding+5))
		l.content.Add(xLabel)

		prevX = x
		prevY = y
	}

	// Max Y label
	maxStr := fmt.Sprintf("%.0f", maxVal)
	if l.ValueFormatter != nil {
		maxStr = l.ValueFormatter(maxVal)
	}
	maxLabel := widget.NewLabel(maxStr)
	maxLabel.Move(fyne.NewPos(5, l.Padding-30))
	l.content.Add(maxLabel)

	// Zero label
	zeroLabel := widget.NewLabel("0")
	zeroLabel.Move(fyne.NewPos(10, l.Height-l.Padding-10))
	l.content.Add(zeroLabel)

	l.content.Refresh()
	l.Refresh()
}

func (l *LineChart) Container() *fyne.Container {
	return l.container
}

func (l *LineChart) syncTitle() {
	if l.titleLabel == nil {
		return
	}
	if l.Title != "" {
		l.titleLabel.SetText(l.Title)
		l.titleLabel.Show()
	} else {
		l.titleLabel.Hide()
	}
}

// scatter plot

// ScatterPoint represents a single (X, Y) coordinate in a ScatterChart.
type ScatterPoint struct {
	X     float64
	Y     float64
	Label string      // Optional point label displayed above the marker
	Color color.Color // Optional; auto-assigned if nil
}

// ScatterChart renders an (X, Y) scatter plot as a native Fyne widget.
type ScatterChart struct {
	widget.BaseWidget

	Title           string
	Width           float32
	Height          float32
	PointSize       float32
	Padding         float32
	ShowPointLabels bool
	XFormatter      ValueFormatter
	YFormatter      ValueFormatter

	container  *fyne.Container
	titleLabel *widget.Label
	content    *fyne.Container
}
