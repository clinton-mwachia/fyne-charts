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

// NewScatterChart creates and initializes a new ScatterChart widget.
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
		Title:              title,
		Width:              width,
		Height:             height,
		PointSize:          8,
		Padding:            50,
		ShowPointLabels:    true,
		ShowConnectingLine: false,
		container:          main,
		titleLabel:         titleLabel,
		content:            content,
	}
	s.ExtendBaseWidget(s)
	return s
}

// UpdateData plots all (X, Y) points, optional connecting lines, and axis labels.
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

	// Precompute screen positions
	coords := make([]fyne.Position, len(points))
	for i, p := range points {
		normX := (p.X - minX) / rangeX
		normY := (p.Y - minY) / rangeY
		coords[i] = fyne.NewPos(
			s.Padding+float32(normX)*plotW,
			s.Height-s.Padding-float32(normY)*plotH,
		)
	}

	// Optional connecting lines
	if s.ShowConnectingLine && len(coords) > 1 {
		lineCol := s.LineColor
		if lineCol == nil {
			lineCol = theme.Color(theme.ColorNamePrimary)
		}
		for i := 1; i < len(coords); i++ {
			seg := canvas.NewLine(lineCol)
			seg.StrokeWidth = 2
			seg.Position1 = coords[i-1]
			seg.Position2 = coords[i]
			s.content.Add(seg)
		}
	}

	autoColors := helpers.GenerateDistinctColors(len(points))

	// Plot markers and point labels
	for i, p := range points {
		pos := coords[i]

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
		dot.Move(fyne.NewPos(pos.X-s.PointSize/2, pos.Y-s.PointSize/2))
		s.content.Add(dot)

		if s.ShowPointLabels && p.Label != "" {
			lbl := canvas.NewText(p.Label, axisColor)
			lbl.TextSize = 10
			lSize := lbl.MinSize()
			lbl.Move(fyne.NewPos(pos.X-lSize.Width/2, pos.Y-s.PointSize/2-lSize.Height-2))
			s.content.Add(lbl)
		}
	}

	// Boundary tick labels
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

	// Custom X Axis Title (centered below the X axis)
	if s.XLabel != "" {
		xTitle := canvas.NewText(s.XLabel, axisColor)
		xTitle.TextSize = 11
		xTitle.TextStyle = fyne.TextStyle{Bold: true}
		xSize := xTitle.MinSize()
		centerX := s.Padding + plotW/2
		xTitle.Move(fyne.NewPos(centerX-xSize.Width/2, s.Height-xSize.Height-4))
		s.content.Add(xTitle)
	}

	// Custom Y Axis Title (placed neatly above the top of the Y axis)
	if s.YLabel != "" {
		yTitle := canvas.NewText(s.YLabel, axisColor)
		yTitle.TextSize = 11
		yTitle.TextStyle = fyne.TextStyle{Bold: true}
		ySize := yTitle.MinSize()
		yTitle.Move(fyne.NewPos(4, s.Padding-ySize.Height-16))
		s.content.Add(yTitle)
	}

	s.content.Refresh()
	s.Refresh()
}

func (s *ScatterChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.container)
}

func (s *ScatterChart) MinSize() fyne.Size {
	return s.container.MinSize()
}
