package fynecharts

import (
	"fmt"
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

func NewAreaChart(title string, width, height float32, lineColor color.Color) *AreaChart {
	if width <= 0 {
		width = 560
	}
	if height <= 0 {
		height = 340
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

	a := &AreaChart{
		Title:      title,
		Width:      width,
		Height:     height,
		LineColor:  lineColor,
		FillAlpha:  75,
		PointSize:  6,
		Padding:    50,
		ShowPoints: true,
		ShowValues: true,
		container:  main,
		titleLabel: titleLabel,
		content:    content,
	}
	a.ExtendBaseWidget(a)
	return a
}

// UpdateData renders a single-series area plot from an ordered slice of LinePoints.
func (a *AreaChart) UpdateData(points []LinePoint) {
	col := a.LineColor
	if col == nil {
		col = theme.Color(theme.ColorNamePrimary)
	}
	a.UpdateSeries([]LineSeries{
		{
			Name:   "",
			Color:  col,
			Points: points,
		},
	})
}

// UpdateSeries renders one or more filled area series with an automatic legend when multiple series are provided.
func (a *AreaChart) UpdateSeries(series []LineSeries) {
	a.content.Objects = nil

	if a.titleLabel != nil {
		if a.Title != "" {
			a.titleLabel.SetText(a.Title)
			a.titleLabel.Show()
		} else {
			a.titleLabel.Hide()
		}
	}

	if len(series) == 0 || len(series[0].Points) < 2 {
		a.content.Refresh()
		a.Refresh()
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
	rightMargin := a.Padding
	if len(series) > 1 {
		rightMargin = a.Padding + 70 // Leave room on the right for the multi-series legend
	}

	plotW := a.Width - a.Padding - rightMargin
	plotH := a.Height - a.Padding*2
	if plotW <= 10 {
		plotW = 10
	}
	spacing := plotW / float32(pointsCount-1)

	baselineY := a.Height - a.Padding
	axisColor := theme.Color(theme.ColorNameForeground)

	// Precompute screen coordinates and normalized 8-bit colors per series
	type seriesRender struct {
		name   string
		col    color.RGBA
		coords []fyne.Position
		points []LinePoint
	}

	autoColors := helpers.GenerateDistinctColors(len(series))
	rendered := make([]seriesRender, len(series))

	for sIdx, s := range series {
		rawCol := s.Color
		if rawCol == nil {
			if sIdx < len(autoColors) {
				rawCol = autoColors[sIdx]
			} else {
				rawCol = theme.Color(theme.ColorNamePrimary)
			}
		}
		r16, g16, b16, _ := rawCol.RGBA()
		rgbaCol := color.RGBA{
			R: uint8(r16 >> 8),
			G: uint8(g16 >> 8),
			B: uint8(b16 >> 8),
			A: 255,
		}

		coords := make([]fyne.Position, len(s.Points))
		for i, p := range s.Points {
			x := a.Padding + float32(i)*spacing
			y := baselineY - float32((p.Value/maxVal)*float64(plotH))
			coords[i] = fyne.NewPos(x, y)
		}

		rendered[sIdx] = seriesRender{
			name:   s.Name,
			col:    rgbaCol,
			coords: coords,
			points: s.Points,
		}
	}

	alpha := a.FillAlpha
	if alpha == 0 {
		alpha = 75
	}

	// 1. Rasterize semi-transparent area fills underneath the lines
	wInt := int(a.Width)
	hInt := int(a.Height)
	areaRaster := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if w <= 0 || h <= 0 {
			return img
		}
		scaleX := float32(w) / a.Width
		scaleY := float32(h) / a.Height
		basePxY := int(baselineY * scaleY)

		for _, sr := range rendered {
			fillCol := color.RGBA{R: sr.col.R, G: sr.col.G, B: sr.col.B, A: alpha}

			for i := 1; i < len(sr.coords); i++ {
				x1 := sr.coords[i-1].X * scaleX
				y1 := sr.coords[i-1].Y * scaleY
				x2 := sr.coords[i].X * scaleX
				y2 := sr.coords[i].Y * scaleY

				if x2 <= x1 {
					continue
				}

				startX := int(x1)
				endX := int(x2)
				if startX < 0 {
					startX = 0
				}
				if endX >= w {
					endX = w - 1
				}

				for px := startX; px <= endX; px++ {
					t := (float32(px) - x1) / (x2 - x1)
					topY := int(y1 + t*(y2-y1))
					if topY < 0 {
						topY = 0
					}
					for py := topY; py <= basePxY && py < h; py++ {
						// Alpha-blend over existing pixels so overlapping areas mix cleanly
						existing := img.RGBAAt(px, py)
						img.SetRGBA(px, py, blendRGBA(existing, fillCol))
					}
				}
			}
		}
		return img
	})
	areaRaster.SetMinSize(fyne.NewSize(float32(wInt), float32(hInt)))
	areaRaster.Resize(fyne.NewSize(float32(wInt), float32(hInt)))
	areaRaster.Move(fyne.NewPos(0, 0))
	a.content.Add(areaRaster)

	// 2. Draw Y and X Axes
	yAxis := canvas.NewLine(axisColor)
	yAxis.Position1 = fyne.NewPos(a.Padding, a.Padding)
	yAxis.Position2 = fyne.NewPos(a.Padding, baselineY)
	yAxis.StrokeWidth = 2
	a.content.Add(yAxis)

	xAxis := canvas.NewLine(axisColor)
	xAxis.Position1 = fyne.NewPos(a.Padding, baselineY)
	xAxis.Position2 = fyne.NewPos(a.Width-rightMargin, baselineY)
	xAxis.StrokeWidth = 2
	a.content.Add(xAxis)

	// 3. Draw top lines, point markers, value labels, and legend
	for sIdx, sr := range rendered {
		for i, pos := range sr.coords {
			if i > 0 {
				line := canvas.NewLine(sr.col)
				line.StrokeWidth = 2.5
				line.Position1 = sr.coords[i-1]
				line.Position2 = pos
				a.content.Add(line)
			}

			if a.ShowPoints {
				dot := canvas.NewCircle(sr.col)
				dot.Resize(fyne.NewSize(a.PointSize, a.PointSize))
				dot.Move(fyne.NewPos(pos.X-a.PointSize/2, pos.Y-a.PointSize/2))
				a.content.Add(dot)
			}

			if a.ShowValues {
				valStr := fmt.Sprintf("%.0f", sr.points[i].Value)
				if a.ValueFormatter != nil {
					valStr = a.ValueFormatter(sr.points[i].Value)
				}
				valLbl := canvas.NewText(valStr, axisColor)
				valLbl.TextSize = 10
				vSize := valLbl.MinSize()
				valLbl.Move(fyne.NewPos(pos.X-vSize.Width/2, pos.Y-vSize.Height-6))
				a.content.Add(valLbl)
			}
		}

		// Legend when multiple series are plotted
		if len(rendered) > 1 && sr.name != "" {
			legendX := a.Width - rightMargin + 14
			legendY := a.Padding + float32(sIdx*22)

			swatch := canvas.NewRectangle(sr.col)
			swatch.Resize(fyne.NewSize(10, 10))
			swatch.Move(fyne.NewPos(legendX, legendY))
			a.content.Add(swatch)

			lbl := widget.NewLabel(sr.name)
			lbl.Move(fyne.NewPos(legendX+14, legendY-6))
			a.content.Add(lbl)
		}
	}

	// 4. X-axis category ticks
	for i, p := range series[0].Points {
		x := a.Padding + float32(i)*spacing
		lbl := canvas.NewText(p.Label, axisColor)
		lbl.TextSize = 10
		lSize := lbl.MinSize()
		lbl.Move(fyne.NewPos(x-lSize.Width/2, baselineY+6))
		a.content.Add(lbl)
	}

	// 5. Y-axis boundary ticks
	maxStr := fmt.Sprintf("%.0f", maxVal)
	if a.ValueFormatter != nil {
		maxStr = a.ValueFormatter(maxVal)
	}
	maxLbl := widget.NewLabel(maxStr)
	maxLbl.Move(fyne.NewPos(5, a.Padding-12))
	a.content.Add(maxLbl)

	zeroLbl := widget.NewLabel("0")
	zeroLbl.Move(fyne.NewPos(14, baselineY-12))
	a.content.Add(zeroLbl)

	// 6. Custom X and Y Axis Titles
	if a.XLabel != "" {
		xTitle := canvas.NewText(a.XLabel, axisColor)
		xTitle.TextSize = 11
		xTitle.TextStyle = fyne.TextStyle{Bold: true}
		xSize := xTitle.MinSize()
		xTitle.Move(fyne.NewPos(a.Padding+plotW/2-xSize.Width/2, a.Height-xSize.Height-4))
		a.content.Add(xTitle)
	}

	if a.YLabel != "" {
		yTitle := canvas.NewText(a.YLabel, axisColor)
		yTitle.TextSize = 11
		yTitle.TextStyle = fyne.TextStyle{Bold: true}
		ySize := yTitle.MinSize()
		yTitle.Move(fyne.NewPos(4, a.Padding-ySize.Height-16))
		a.content.Add(yTitle)
	}

	a.content.Refresh()
	a.Refresh()
}

// blendRGBA composites src over dst using standard source-over alpha blending.
func blendRGBA(dst, src color.RGBA) color.RGBA {
	if dst.A == 0 {
		return src
	}
	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1-sa)
	if outA == 0 {
		return color.RGBA{}
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	return color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(outA * 255),
	}
}

// CreateRenderer allows AreaChart to be used directly as a fyne.CanvasObject.
func (a *AreaChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(a.container)
}

// MinSize returns the minimum size of the AreaChart widget.
func (a *AreaChart) MinSize() fyne.Size {
	return a.container.MinSize()
}
