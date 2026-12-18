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

// NewBarChart creates a new BarChart widget.
func NewBarChart(title string, maxHeight, barWidth, spacing float32) *BarChart {
	mainBorder := canvas.NewRectangle(color.Transparent)
	mainBorder.StrokeWidth = 2
	mainBorder.StrokeColor = color.Gray{0x99}

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	if title == "" {
		titleLabel.Hide()
	}

	inner := container.NewHBox()
	body := container.NewBorder(titleLabel, nil, nil, nil, container.NewCenter(inner))
	main := container.NewStack(mainBorder, container.NewPadded(body))

	b := &BarChart{
		Title:          title,
		MaxHeight:      maxHeight,
		BarWidth:       barWidth,
		Spacing:        spacing,
		container:      main,
		titleLabel:     titleLabel,
		innerContainer: inner,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *BarChart) UpdateData(data []BarPoint) {
	b.syncTitle()

	b.innerContainer.Objects = nil

	var totalCount int64
	for _, v := range data {
		totalCount += v.Count
	}
	if totalCount == 0 {
		totalCount = 1
	}

	for _, item := range data {
		height := b.MaxHeight * (float32(item.Count) / float32(totalCount))

		col := item.Color
		if col == nil {
			col = theme.Color(theme.ColorNamePrimary)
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

		barContainer := container.NewVBox(spacer, valueLabel, bar)
		labelWidget := widget.NewLabel(item.Label)

		barSection := container.NewVBox(
			barContainer,
			container.NewHBox(layout.NewSpacer(), labelWidget, layout.NewSpacer()),
		)

		b.innerContainer.Add(container.NewPadded(barSection))
	}

	b.innerContainer.Refresh()
	b.Refresh()
}

func (b *BarChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.container)
}

func (b *BarChart) syncTitle() {
	if b.titleLabel == nil {
		return
	}
	if b.Title != "" {
		b.titleLabel.SetText(b.Title)
		b.titleLabel.Show()
	} else {
		b.titleLabel.Hide()
	}
}
