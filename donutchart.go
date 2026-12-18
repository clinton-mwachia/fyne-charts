package fynecharts

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

// NewDonutChart creates and initializes a new DonutChart widget.
func NewDonutChart(title string, diameter float32) *DonutChart {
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

	d := &DonutChart{
		Title:            title,
		Diameter:         diameter,
		InnerRadiusRatio: 0.50,
		ShowPercent:      true,
		container:        main,
		titleLabel:       titleLabel,
		pieHolder:        pieHolder,
		legendBox:        legendBox,
	}
	d.ExtendBaseWidget(d)
	return d
}

// UpdateData redraws the donut ring, divider lines, on-ring labels/percentages, center summary, and legend.
func (d *DonutChart) UpdateData(slices []PieSlice) {
	d.pieHolder.Objects = nil
	d.legendBox.Objects = nil

	if d.titleLabel != nil {
		if d.Title != "" {
			d.titleLabel.SetText(d.Title)
			d.titleLabel.Show()
		} else {
			d.titleLabel.Hide()
		}
	}

	var total float64
	for _, s := range slices {
		if s.Value > 0 {
			total += s.Value
		}
	}
	if total <= 0 {
		d.Refresh()
		return
	}

	ratio := float64(d.InnerRadiusRatio)
	if ratio <= 0 || ratio >= 0.85 {
		ratio = 0.50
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
		if d.ValueFormatter != nil {
			valStr = d.ValueFormatter(s.Value)
		}

		text := fmt.Sprintf("%s (%s)", s.Label, valStr)
		if d.ShowPercent {
			text = fmt.Sprintf("%s — %.1f%% (%s)", s.Label, pct, valStr)
		}

		d.legendBox.Add(container.NewHBox(container.NewCenter(dot), widget.NewLabel(text)))
	}

	size := d.Diameter
	cx := float64(size) / 2
	cy := float64(size) / 2
	outerR := (float64(size) / 2) - 4
	innerR := outerR * ratio

	// 1. Render donut ring into an image.RGBA
	raster := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if w <= 0 || h <= 0 {
			return img
		}
		rcx := float64(w) / 2
		rcy := float64(h) / 2
		rMax := math.Min(rcx, rcy) - 2
		rMin := rMax * ratio

		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dx := float64(x) - rcx
				dy := float64(y) - rcy
				dist := math.Sqrt(dx*dx + dy*dy)

				if dist > rMax || dist < rMin {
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
	d.pieHolder.Add(raster)

	// 2. Draw ring divider lines & on-ring truncated label + percentage
	bgCol := theme.Color(theme.ColorNameBackground)
	midRingDist := (innerR + outerR) / 2

	for _, wg := range wedges {
		inX := float32(cx + innerR*math.Cos(wg.startAngle))
		inY := float32(cy + innerR*math.Sin(wg.startAngle))
		outX := float32(cx + outerR*math.Cos(wg.startAngle))
		outY := float32(cy + outerR*math.Sin(wg.startAngle))

		divider := canvas.NewLine(bgCol)
		divider.StrokeWidth = 2
		divider.Position1 = fyne.NewPos(inX, inY)
		divider.Position2 = fyne.NewPos(outX, outY)
		d.pieHolder.Add(divider)

		if d.ShowPercent && wg.pct >= 1 {
			midAngle := (wg.startAngle + wg.endAngle) / 2
			lx := float32(cx + midRingDist*math.Cos(midAngle))
			ly := float32(cy + midRingDist*math.Sin(midAngle))
			textCol := contrastTextColor(wg.col)

			if wg.pct >= 7 && wg.label != "" {
				// Stack truncated label above percentage inside the ring band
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

				d.pieHolder.Add(titleText)
				d.pieHolder.Add(pctText)
			} else {
				// Percentage only on very narrow ring segments (< 7%)
				pctText := canvas.NewText(fmt.Sprintf("%.0f%%", wg.pct), textCol)
				pctText.TextSize = 9
				pctText.TextStyle = fyne.TextStyle{Bold: true}

				pSize := pctText.MinSize()
				pctText.Move(fyne.NewPos(lx-pSize.Width/2, ly-pSize.Height/2))
				d.pieHolder.Add(pctText)
			}
		}
	}

	// 3. Draw centered total (or multiline custom CenterText) inside the donut hole
	centerStr := d.CenterText
	if centerStr == "" {
		if d.ValueFormatter != nil {
			centerStr = "Total\n" + d.ValueFormatter(total)
		} else {
			centerStr = fmt.Sprintf("Total\n%.0f", total)
		}
	}

	fgCol := theme.Color(theme.ColorNameForeground)
	lines := strings.Split(centerStr, "\n")
	var lineObjs []*canvas.Text
	var totalTextH float32

	for i, line := range lines {
		txt := canvas.NewText(line, fgCol)
		if i == 0 && len(lines) > 1 {
			txt.TextSize = 10
		} else {
			txt.TextSize = 12
			txt.TextStyle = fyne.TextStyle{Bold: true}
		}
		lineObjs = append(lineObjs, txt)
		totalTextH += txt.MinSize().Height
	}

	currY := float32(cy) - totalTextH/2
	for _, txt := range lineObjs {
		lSize := txt.MinSize()
		txt.Move(fyne.NewPos(float32(cx)-lSize.Width/2, currY))
		d.pieHolder.Add(txt)
		currY += lSize.Height
	}

	d.pieHolder.Resize(fyne.NewSize(size, size))
	d.pieHolder.Refresh()
	d.legendBox.Refresh()
	d.Refresh()
}

func (d *DonutChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(d.container)
}
