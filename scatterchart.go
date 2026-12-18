package fynecharts

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

func NewScatterChart(title string, width, height float32) *ScatterChart {
	if width <= 0 {
		width = 500
	}
	if height <= 0 {
		height = 350
	}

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

	s := &ScatterChart{
		Title:           title,
		Width:           width,
		Height:          height,
		PointSize:       8,
		Padding:         45,
		ShowPointLabels: true,
		container:       main,
		titleLabel:      titleLabel,
		content:         content,
	}
	s.ExtendBaseWidget(s)
	return s
}

// UpdateData plots all (X, Y) points and scales both axes dynamically.
func (s *ScatterChart) UpdateData(points []ScatterPoint) {
	s.content.Objects = nil

	if s.titleLabel != nil {
		if s.Title != "" {
			s.titleLabel.SetText(s.Title)
			s.titleLabel.Show()
		} else {
			s.titleLabel.Hide()
		}
	}

	if len(points) == 0 {
		s.content.Refresh()
		s.Refresh()
		return
	}

	// Determine min and max bounds for X and Y
	minX, maxX := points[0].X, points[0].X
	minY, maxY := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}

	// Anchor axes at 0 when all values are non-negative
	if minX > 0 {
		minX = 0
	}
	if minY > 0 {
		minY = 0
	}

	rangeX := maxX - minX
	if rangeX == 0 {
		rangeX = 1
	}
	rangeY := maxY - minY
	if rangeY == 0 {
		rangeY = 1
	}

	plotW := s.Width - s.Padding*2
	plotH := s.Height - s.Padding*2
	axisColor := theme.Color(theme.ColorNameForeground)

	// Y Axis
	yAxis := canvas.NewLine(axisColor)
	yAxis.Position1 = fyne.NewPos(s.Padding, s.Padding)
	yAxis.Position2 = fyne.NewPos(s.Padding, s.Height-s.Padding)
	yAxis.StrokeWidth = 2
	s.content.Add(yAxis)

	// X Axis
	xAxis := canvas.NewLine(axisColor)
	xAxis.Position1 = fyne.NewPos(s.Padding, s.Height-s.Padding)
	xAxis.Position2 = fyne.NewPos(s.Width-s.Padding, s.Height-s.Padding)
	xAxis.StrokeWidth = 2
	s.content.Add(xAxis)

	autoColors := helpers.GenerateDistinctColors(len(points))

	// Plot scatter markers
	for i, p := range points {
		normX := (p.X - minX) / rangeX
		normY := (p.Y - minY) / rangeY

		px := s.Padding + float32(normX)*plotW
		py := s.Height - s.Padding - float32(normY)*plotH

		col := p.Color
		if col == nil {
			if i < len(autoColors) {
				col = autoColors[i]
			} else {
				col = theme.Color(theme.ColorNamePrimary)
			}
		}

		dot := canvas.NewCircle(col)
		dot.Resize(fyne.NewSize(s.PointSize, s.PointSize))
		dot.Move(fyne.NewPos(px-s.PointSize/2, py-s.PointSize/2))
		s.content.Add(dot)

		if s.ShowPointLabels && p.Label != "" {
			lbl := canvas.NewText(p.Label, axisColor)
			lbl.TextSize = 10
			lSize := lbl.MinSize()
			lbl.Move(fyne.NewPos(px-lSize.Width/2, py-s.PointSize/2-lSize.Height-2))
			s.content.Add(lbl)
		}
	}

	// Axis boundary tick labels
	formatX := func(v float64) string {
		if s.XFormatter != nil {
			return s.XFormatter(v)
		}
		return fmt.Sprintf("%.0f", v)
	}
	formatY := func(v float64) string {
		if s.YFormatter != nil {
			return s.YFormatter(v)
		}
		return fmt.Sprintf("%.0f", v)
	}

	maxYLbl := widget.NewLabel(formatY(maxY))
	maxYLbl.Move(fyne.NewPos(5, s.Padding-12))
	s.content.Add(maxYLbl)

	minYLbl := widget.NewLabel(formatY(minY))
	minYLbl.Move(fyne.NewPos(5, s.Height-s.Padding-12))
	s.content.Add(minYLbl)

	minXLbl := widget.NewLabel(formatX(minX))
	minXLbl.Move(fyne.NewPos(s.Padding-5, s.Height-s.Padding+5))
	s.content.Add(minXLbl)

	maxXLbl := widget.NewLabel(formatX(maxX))
	maxXLbl.Move(fyne.NewPos(s.Width-s.Padding-15, s.Height-s.Padding+5))
	s.content.Add(maxXLbl)

	s.content.Refresh()
	s.Refresh()
}

func (s *ScatterChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.container)
}

func (s *ScatterChart) MinSize() fyne.Size {
	return s.container.MinSize()
}
