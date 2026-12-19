package fynecharts

import (
	"image"
	"image/color"
	"math"

	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// NewBarChart creates a new BarChart widget with X/Y axes and auto-rotating X labels.
func NewBarChart(title string, maxHeight, barWidth, spacing float32) *BarChart {
	if maxHeight <= 0 {
		maxHeight = 200
	}
	if barWidth <= 0 {
		barWidth = 40
	}

	mainBorder := canvas.NewRectangle(color.Transparent)
	mainBorder.StrokeWidth = 2
	mainBorder.StrokeColor = color.Gray{0x99}

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	if title == "" {
		titleLabel.Hide()
	}

	yTitleLabel := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	yTitleLabel.Hide()

	xTitleLabel := widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	xTitleLabel.Hide()

	axisColor := theme.Color(theme.ColorNameForeground)

	sampleLbl := widget.NewLabel("0")
	topOffset := canvas.NewRectangle(color.Transparent)
	topOffset.SetMinSize(fyne.NewSize(1, sampleLbl.MinSize().Height))

	maxYTickLabel := widget.NewLabelWithStyle("0", fyne.TextAlignTrailing, fyne.TextStyle{})
	zeroYTickLabel := widget.NewLabelWithStyle("0", fyne.TextAlignTrailing, fyne.TextStyle{})

	topTickGroup := container.NewVBox(topOffset, maxYTickLabel)
	yTickCol := container.NewBorder(topTickGroup, zeroYTickLabel, nil, nil)

	yAxisLine := canvas.NewRectangle(axisColor)
	yAxisLine.SetMinSize(fyne.NewSize(2, maxHeight+sampleLbl.MinSize().Height))

	yAxisRow := container.NewHBox(yTickCol, yAxisLine)

	inner := container.NewHBox()
	xLabelsRow := container.NewHBox()

	xAxisLine := canvas.NewRectangle(axisColor)
	xAxisLine.SetMinSize(fyne.NewSize(10, 2))

	leftSpacer := canvas.NewRectangle(color.Transparent)
	leftSpacer.SetMinSize(fyne.NewSize(yTickCol.MinSize().Width, 1))

	xSection := container.NewVBox(
		xAxisLine,
		xLabelsRow,
		xTitleLabel,
	)

	yAxisHeader := container.NewHBox(yTitleLabel, layout.NewSpacer())
	topChartRow := container.NewHBox(yAxisRow, inner)
	bottomChartRow := container.NewBorder(nil, nil, leftSpacer, nil, xSection)

	chartBlock := container.NewVBox(
		yAxisHeader,
		topChartRow,
		bottomChartRow,
	)

	body := container.NewBorder(titleLabel, nil, nil, nil, container.NewCenter(chartBlock))
	main := container.NewStack(mainBorder, container.NewPadded(body))

	b := &BarChart{
		Title:          title,
		MaxHeight:      maxHeight,
		BarWidth:       barWidth,
		Spacing:        spacing,
		container:      main,
		titleLabel:     titleLabel,
		yTitleLabel:    yTitleLabel,
		xTitleLabel:    xTitleLabel,
		maxYTickLabel:  maxYTickLabel,
		yTickCol:       yTickCol,
		leftSpacer:     leftSpacer,
		innerContainer: inner,
		xLabelsRow:     xLabelsRow,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *BarChart) syncLabels(maxVal int64) {
	if b.titleLabel != nil {
		if b.Title != "" {
			b.titleLabel.SetText(b.Title)
			b.titleLabel.Show()
		} else {
			b.titleLabel.Hide()
		}
	}
	if b.yTitleLabel != nil {
		if b.YLabel != "" {
			b.yTitleLabel.SetText(b.YLabel)
			b.yTitleLabel.Show()
		} else {
			b.yTitleLabel.Hide()
		}
	}
	if b.xTitleLabel != nil {
		if b.XLabel != "" {
			b.xTitleLabel.SetText(b.XLabel)
			b.xTitleLabel.Show()
		} else {
			b.xTitleLabel.Hide()
		}
	}
	if b.maxYTickLabel != nil {
		maxStr := helpers.FormatValue(maxVal)
		if b.ValueFormatter != nil {
			maxStr = b.ValueFormatter(float64(maxVal))
		}
		b.maxYTickLabel.SetText(maxStr)
	}
	if b.yTickCol != nil && b.leftSpacer != nil {
		b.leftSpacer.SetMinSize(fyne.NewSize(b.yTickCol.MinSize().Width, 1))
	}
}

// UpdateData refreshes the bars and auto-rotates X category labels if they overlap.
func (b *BarChart) UpdateData(data []BarPoint) {
	b.innerContainer.Objects = nil
	b.xLabelsRow.Objects = nil

	var maxCount int64
	for _, v := range data {
		if v.Count > maxCount {
			maxCount = v.Count
		}
	}
	if maxCount == 0 {
		maxCount = 1
	}

	b.syncLabels(maxCount)
	autoColors := helpers.GenerateDistinctColors(len(data))

	shouldRotateX := b.RotateXLabels
	maxSlotW := b.BarWidth + theme.Padding()
	if !shouldRotateX {
		for _, item := range data {
			probe := widget.NewLabel(item.Label)
			if probe.MinSize().Width > maxSlotW {
				shouldRotateX = true
				break
			}
		}
	}

	fgCol := theme.Color(theme.ColorNameForeground)

	for i, item := range data {
		height := b.MaxHeight * (float32(item.Count) / float32(maxCount))

		col := item.Color
		if col == nil {
			if i < len(autoColors) {
				col = autoColors[i]
			} else {
				col = theme.Color(theme.ColorNamePrimary)
			}
		}

		bar := canvas.NewRectangle(col)
		bar.SetMinSize(fyne.NewSize(b.BarWidth, height))

		spacer := canvas.NewRectangle(color.Transparent)
		spacer.SetMinSize(fyne.NewSize(b.BarWidth, b.MaxHeight-height))

		labelStr := helpers.FormatValue(item.Count)
		if b.ValueFormatter != nil {
			labelStr = b.ValueFormatter(float64(item.Count))
		}

		valueLabel := widget.NewLabel(labelStr)
		valueLabel.Alignment = fyne.TextAlignCenter

		barColumn := container.NewVBox(spacer, valueLabel, bar)
		b.innerContainer.Add(container.NewPadded(barColumn))

		b.xLabelsRow.Add(container.NewPadded(makeXLabelSlot(item.Label, b.BarWidth, shouldRotateX, fgCol)))
	}

	b.innerContainer.Refresh()
	b.xLabelsRow.Refresh()
	b.Refresh()
}

// makeXLabelSlot builds a horizontal or -45° rotated X-axis category label without clipping.
func makeXLabelSlot(text string, slotW float32, rotate bool, col color.Color) fyne.CanvasObject {
	if !rotate {
		lbl := widget.NewLabelWithStyle(text, fyne.TextAlignCenter, fyne.TextStyle{})
		return container.NewGridWrap(fyne.NewSize(slotW, lbl.MinSize().Height), lbl)
	}
	img := renderRotatedText(text, -45, col)
	imgSize := img.MinSize()

	box := container.NewWithoutLayout()
	img.Move(fyne.NewPos((slotW-imgSize.Width)/2, 2))
	box.Add(img)

	return container.NewGridWrap(fyne.NewSize(slotW, imgSize.Height+4), box)
}

// renderRotatedText renders crisp TrueType text at 2x resolution and rotates it by angleDeg.
func renderRotatedText(text string, angleDeg float64, col color.Color) *canvas.Image {
	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	}

	face, err := opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    22,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	}
	defer face.Close()

	d := &font.Drawer{Face: face}
	srcW := d.MeasureString(text).Ceil() + 4
	srcH := face.Metrics().Height.Ceil() + 4
	if srcW <= 0 {
		srcW = 1
	}

	src := image.NewRGBA(image.Rect(0, 0, srcW, srcH))
	d.Dst = src
	d.Src = image.NewUniform(col)
	d.Dot = fixed.P(2, face.Metrics().Ascent.Ceil()+2)
	d.DrawString(text)

	rad := angleDeg * math.Pi / 180.0
	sin, cos := math.Sincos(rad)
	absSin, absCos := math.Abs(sin), math.Abs(cos)

	dstW := int(math.Ceil(float64(srcW)*absCos + float64(srcH)*absSin))
	dstH := int(math.Ceil(float64(srcW)*absSin + float64(srcH)*absCos))
	if dstW <= 0 {
		dstW = 1
	}
	if dstH <= 0 {
		dstH = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	srcCx, srcCy := float64(srcW)/2.0, float64(srcH)/2.0
	dstCx, dstCy := float64(dstW)/2.0, float64(dstH)/2.0

	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			dx := float64(x) - dstCx
			dy := float64(y) - dstCy
			sx := int(math.Round(dx*cos + dy*sin + srcCx))
			sy := int(math.Round(-dx*sin + dy*cos + srcCy))
			if sx >= 0 && sx < srcW && sy >= 0 && sy < srcH {
				dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
			}
		}
	}

	displayW := float32(dstW) / 2.0
	displayH := float32(dstH) / 2.0

	img := canvas.NewImageFromImage(dst)
	img.FillMode = canvas.ImageFillStretch
	img.SetMinSize(fyne.NewSize(displayW, displayH))
	img.Resize(fyne.NewSize(displayW, displayH))
	return img
}

func (b *BarChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.container)
}
