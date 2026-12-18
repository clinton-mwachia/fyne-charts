package fynecharts

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

// NewPieChart creates and initializes a new PieChart widget.
func NewPieChart(title string, diameter float32) *PieChart {
	if diameter <= 0 {
		diameter = 240
	}

	mainBorder := canvas.NewRectangle(color.Transparent)
	mainBorder.StrokeWidth = 2
	mainBorder.StrokeColor = color.Gray{0x99}

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	if title == "" {
		titleLabel.Hide()
	}

	pieHolder := container.NewWithoutLayout()
	pieHolder.Resize(fyne.NewSize(diameter, diameter))

	legendBox := container.NewVBox()

	body := container.NewHBox(
		container.NewCenter(container.NewGridWrap(fyne.NewSize(diameter, diameter), pieHolder)),
		container.NewPadded(container.NewCenter(legendBox)),
	)

	content := container.NewBorder(titleLabel, nil, nil, nil, body)
	main := container.NewStack(mainBorder, container.NewPadded(content))

	p := &PieChart{
		Title:       title,
		Diameter:    diameter,
		ShowPercent: true,
		container:   main,
		titleLabel:  titleLabel,
		pieHolder:   pieHolder,
		legendBox:   legendBox,
	}
	p.ExtendBaseWidget(p)
	return p
}

// UpdateData redraws the pie wedges, divider lines, on-slice labels/percentages, and legend.
func (p *PieChart) UpdateData(slices []PieSlice) {
	p.pieHolder.Objects = nil
	p.legendBox.Objects = nil

	if p.Title != "" {
		p.titleLabel.SetText(p.Title)
		p.titleLabel.Show()
	} else {
		p.titleLabel.Hide()
	}

	var total float64
	for _, s := range slices {
		if s.Value > 0 {
			total += s.Value
		}
	}
	if total <= 0 {
		p.Refresh()
		return
	}

	autoColors := helpers.GenerateDistinctColors(len(slices))

	type wedge struct {
		label      string
		startAngle float64
		endAngle   float64
		pct        float64
		col        color.RGBA
	}

	var wedges []wedge
	currentAngle := -math.Pi / 2 // Start at 12 o'clock

	for i, s := range slices {
		if s.Value <= 0 {
			continue
		}

		rawCol := s.Color
		if rawCol == nil {
			if i < len(autoColors) {
				rawCol = autoColors[i]
			} else {
				rawCol = theme.Color(theme.ColorNamePrimary)
			}
		}

		// Extract 8-bit RGB channels explicitly
		r16, g16, b16, _ := rawCol.RGBA()
		rgbaCol := color.RGBA{
			R: uint8(r16 >> 8),
			G: uint8(g16 >> 8),
			B: uint8(b16 >> 8),
			A: 255,
		}

		pct := (s.Value / total) * 100
		sweep := (s.Value / total) * 2 * math.Pi

		wedges = append(wedges, wedge{
			label:      s.Label,
			startAngle: currentAngle,
			endAngle:   currentAngle + sweep,
			pct:        pct,
			col:        rgbaCol,
		})
		currentAngle += sweep

		// Legend row
		dot := canvas.NewRectangle(rgbaCol)
		dot.SetMinSize(fyne.NewSize(12, 12))

		valStr := fmt.Sprintf("%.0f", s.Value)
		if p.ValueFormatter != nil {
			valStr = p.ValueFormatter(s.Value)
		}

		text := fmt.Sprintf("%s (%s)", s.Label, valStr)
		if p.ShowPercent {
			text = fmt.Sprintf("%s — %.1f%% (%s)", s.Label, pct, valStr)
		}

		p.legendBox.Add(container.NewHBox(container.NewCenter(dot), widget.NewLabel(text)))
	}

	size := p.Diameter
	cx := float64(size) / 2
	cy := float64(size) / 2
	radius := (float64(size) / 2) - 4

	// 1. Render filled pie circle into a standard image.RGBA
	raster := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if w <= 0 || h <= 0 {
			return img
		}
		rcx := float64(w) / 2
		rcy := float64(h) / 2
		rMax := math.Min(rcx, rcy) - 2

		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dx := float64(x) - rcx
				dy := float64(y) - rcy
				dist := math.Sqrt(dx*dx + dy*dy)

				if dist > rMax {
					continue
				}

				angle := math.Atan2(dy, dx)
				if angle < -math.Pi/2 {
					angle += 2 * math.Pi
				}

				for _, wg := range wedges {
					if angle >= wg.startAngle && angle <= wg.endAngle {
						img.SetRGBA(x, y, wg.col)
						break
					}
				}
			}
		}
		return img
	})
	raster.SetMinSize(fyne.NewSize(size, size))
	raster.Resize(fyne.NewSize(size, size))
	raster.Move(fyne.NewPos(0, 0))
	p.pieHolder.Add(raster)

	// 2. Draw crisp slice divider lines (radii) & on-slice labels/percentages
	bgCol := theme.Color(theme.ColorNameBackground)
	for _, wg := range wedges {
		edgeX := float32(cx + radius*math.Cos(wg.startAngle))
		edgeY := float32(cy + radius*math.Sin(wg.startAngle))

		divider := canvas.NewLine(bgCol)
		divider.StrokeWidth = 2
		divider.Position1 = fyne.NewPos(float32(cx), float32(cy))
		divider.Position2 = fyne.NewPos(edgeX, edgeY)
		p.pieHolder.Add(divider)

		// 3. Place truncated title + percentage inside each slice
		if p.ShowPercent && wg.pct >= 1 {
			midAngle := (wg.startAngle + wg.endAngle) / 2
			labelDist := radius * 0.65
			if wg.pct < 15 {
				labelDist = radius * 0.72
			}
			lx := float32(cx + labelDist*math.Cos(midAngle))
			ly := float32(cy + labelDist*math.Sin(midAngle))
			textCol := contrastTextColor(wg.col)

			if wg.pct >= 6 && wg.label != "" {
				// Stack truncated title above percentage on slices >= 6%
				titleText := canvas.NewText(truncateLabel(wg.label, 6), textCol)
				titleText.TextSize = 9
				titleText.TextStyle = fyne.TextStyle{Bold: true}

				pctText := canvas.NewText(fmt.Sprintf("%.0f%%", wg.pct), textCol)
				pctText.TextSize = 9

				tSize := titleText.MinSize()
				pSize := pctText.MinSize()
				totalH := tSize.Height + pSize.Height

				titleText.Move(fyne.NewPos(lx-tSize.Width/2, ly-totalH/2))
				pctText.Move(fyne.NewPos(lx-pSize.Width/2, ly-totalH/2+tSize.Height))

				p.pieHolder.Add(titleText)
				p.pieHolder.Add(pctText)
			} else {
				// Percentage only on tiny slices (< 6%)
				pctText := canvas.NewText(fmt.Sprintf("%.0f%%", wg.pct), textCol)
				pctText.TextSize = 9
				pctText.TextStyle = fyne.TextStyle{Bold: true}

				pSize := pctText.MinSize()
				pctText.Move(fyne.NewPos(lx-pSize.Width/2, ly-pSize.Height/2))
				p.pieHolder.Add(pctText)
			}
		}

	}

	p.pieHolder.Resize(fyne.NewSize(size, size))
	p.pieHolder.Refresh()
	p.legendBox.Refresh()
	p.Refresh()
}

// truncateLabel shortens s to maxRunes characters, appending "…" if truncated.
func truncateLabel(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return "…"
	}
	return string(r[:maxRunes-1]) + "…"
}

// contrastTextColor picks black or white text depending on slice brightness.
func contrastTextColor(c color.RGBA) color.Color {
	lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	if lum > 150 {
		return color.Black
	}
	return color.White
}

// CreateRenderer allows PieChart to be used directly as a fyne.CanvasObject.
func (p *PieChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.container)
}
