package fynecharts

import (
	"fmt"

	"github.com/clinton-mwachia/fyne-charts/internal/helpers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (l *LineChart) UpdateSeries(series []LineSeries) {
	l.syncTitle()
	l.content.Objects = nil

	if len(series) == 0 || len(series[0].Points) == 0 {
		l.Refresh()
		return
	}

	// Find global max across all series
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
	chartWidth := l.Width - l.Padding*2
	chartHeight := l.Height - l.Padding*2

	var spacing float32
	if pointsCount > 1 {
		spacing = chartWidth / float32(pointsCount-1)
	}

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

	autoColors := helpers.GenerateDistinctColors(len(series))

	// Draw series
	for sIdx, s := range series {
		col := s.Color
		if col == nil {
			if sIdx < len(autoColors) {
				col = autoColors[sIdx]
			} else {
				col = theme.Color(theme.ColorNamePrimary)
			}
		}

		var prevX, prevY float32

		for i, p := range s.Points {
			x := l.Padding + float32(i)*spacing
			y := l.Height - l.Padding - float32((p.Value/maxVal)*float64(chartHeight))

			// Point
			point := canvas.NewCircle(col)
			point.Resize(fyne.NewSize(l.PointSize, l.PointSize))
			point.Move(fyne.NewPos(x-l.PointSize/2, y-l.PointSize/2))
			l.content.Add(point)

			// Line
			if i > 0 {
				line := canvas.NewLine(col)
				line.StrokeWidth = 2
				line.Position1 = fyne.NewPos(prevX, prevY)
				line.Position2 = fyne.NewPos(x, y)
				l.content.Add(line)
			}

			// Value label
			labelStr := fmt.Sprintf("%.0f", p.Value)
			if l.ValueFormatter != nil {
				labelStr = l.ValueFormatter(p.Value)
			}
			valLabel := widget.NewLabel(labelStr)
			valLabel.Move(fyne.NewPos(x-10, y-25))
			l.content.Add(valLabel)

			prevX = x
			prevY = y
		}

		// Legend entry
		legendX := l.Width - l.Padding + 20
		legendY := l.Padding + float32(sIdx*20)

		dot := canvas.NewCircle(col)
		dot.Resize(fyne.NewSize(10, 10))
		dot.Move(fyne.NewPos(legendX, legendY))
		l.content.Add(dot)

		lbl := widget.NewLabel(s.Name)
		lbl.Move(fyne.NewPos(legendX+15, legendY-5))
		l.content.Add(lbl)
	}

	// X labels
	for i, p := range series[0].Points {
		x := l.Padding + float32(i)*spacing
		lbl := widget.NewLabel(p.Label)
		lbl.Move(fyne.NewPos(x-10, l.Height-l.Padding+5))
		l.content.Add(lbl)
	}

	// Y labels
	maxStr := fmt.Sprintf("%.0f", maxVal)
	if l.ValueFormatter != nil {
		maxStr = l.ValueFormatter(maxVal)
	}
	maxLabel := widget.NewLabel(maxStr)
	maxLabel.Move(fyne.NewPos(5, l.Padding-30))
	l.content.Add(maxLabel)

	zeroLabel := widget.NewLabel("0")
	zeroLabel.Move(fyne.NewPos(10, l.Height-l.Padding-10))
	l.content.Add(zeroLabel)

	l.content.Refresh()
	l.Refresh()
}

// CreateRenderer allows LineChart to be used directly as a fyne.CanvasObject.
func (l *LineChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(l.container)
}

func (l *LineChart) MinSize() fyne.Size {
	return fyne.NewSize(l.Width, l.Height)
}
