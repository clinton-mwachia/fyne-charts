package fynecharts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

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

	// Offset top Y-tick down by one label height so it aligns with the top of a 100% bar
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

	// Bars sit above X-axis line; category labels & XLabel sit cleanly below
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

// UpdateData refreshes the bars using an ordered slice of BarPoints.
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

		catLabel := widget.NewLabelWithStyle(item.Label, fyne.TextAlignCenter, fyne.TextStyle{})
		catSlot := container.NewGridWrap(fyne.NewSize(b.BarWidth, catLabel.MinSize().Height), catLabel)
		b.xLabelsRow.Add(container.NewPadded(catSlot))
	}

	b.innerContainer.Refresh()
	b.xLabelsRow.Refresh()
	b.Refresh()
}

func (b *BarChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.container)
}
