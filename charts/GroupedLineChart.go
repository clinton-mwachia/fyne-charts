package charts

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

func (l *LineChart) UpdateSeries(series []LineSeries) {
	content := l.container.Objects[1].(*fyne.Container)
	content.Objects = nil

	if len(series) == 0 {
		return
	}

	// Find global max
	var maxVal float64
	for _, s := range series {
		for _, p := range s.Points {
			if p.Value > maxVal {
				maxVal = p.Value
			}
		}
	}
	if maxVal == 0 {
		maxVal = 1
	}

	pointsCount := len(series[0].Points)
	chartWidth := l.width - l.padding*2
	chartHeight := l.height - l.padding*2
	spacing := chartWidth / float32(pointsCount-1)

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

	// Draw series
	for _, s := range series {
		var prevX, prevY float32

		for i, p := range s.Points {
			x := l.padding + float32(i)*spacing
			y := l.height - l.padding - float32((p.Value/maxVal)*float64(chartHeight))

			// Point
			point := canvas.NewCircle(s.Color)
			point.Resize(fyne.NewSize(l.pointSize, l.pointSize))
			point.Move(fyne.NewPos(x-l.pointSize/2, y-l.pointSize/2))
			content.Add(point)

			// Line
			if i > 0 {
				line := canvas.NewLine(s.Color)
				line.StrokeWidth = 2
				line.Position1 = fyne.NewPos(prevX, prevY)
				line.Position2 = fyne.NewPos(x, y)
				content.Add(line)
			}

			// Value label
			valLabel := widget.NewLabel(fmt.Sprintf("%.0f", p.Value))
			valLabel.Move(fyne.NewPos(x-10, y-25))
			content.Add(valLabel)

			prevX = x
			prevY = y
		}
	}

	// X labels
	for i, p := range series[0].Points {
		x := l.padding + float32(i)*spacing
		lbl := widget.NewLabel(p.Label)
		lbl.Move(fyne.NewPos(x-10, l.height-l.padding+5))
		content.Add(lbl)
	}

	// Y labels
	maxLabel := widget.NewLabel(fmt.Sprintf("%.0f", maxVal))
	maxLabel.Move(fyne.NewPos(5, l.padding-30))
	content.Add(maxLabel)

	zeroLabel := widget.NewLabel("0")
	zeroLabel.Move(fyne.NewPos(10, l.height-l.padding-10))
	content.Add(zeroLabel)

	// ✅ LEGEND
	legendX := l.width - l.padding + 20
	legendY := l.padding

	for i, s := range series {
		dot := canvas.NewCircle(s.Color)
		dot.Resize(fyne.NewSize(10, 10))
		dot.Move(fyne.NewPos(legendX, legendY+float32(i*20)))
		content.Add(dot)

		lbl := widget.NewLabel(s.Name)
		lbl.Move(fyne.NewPos(legendX+15, legendY+float32(i*20)-5))
		content.Add(lbl)
	}

	l.container.Refresh()
}

func (l *LineChart) GroupedLinesContainer() *fyne.Container {
	return l.container
}
