package fynecharts

import (
	"image/color"

	"github.com/clinton-mwachia/fyne-charts/internal/helpers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type GroupDataPoint struct {
	Label string
	Count int64
	Color color.Color
}

func (b *BarChart) UpdateGroupedData(groups []BarGroup) {
	b.syncTitle()

	b.innerContainer.Objects = nil

	var maxValue int64
	maxSeries := 0
	for _, group := range groups {
		if len(group.Bars) > maxSeries {
			maxSeries = len(group.Bars)
		}
		for _, v := range group.Bars {
			if v.Count > maxValue {
				maxValue = v.Count
			}
		}
	}
	if maxValue == 0 {
		maxValue = 1
	}

	autoColors := helpers.GenerateDistinctColors(maxSeries)

	for _, group := range groups {
		groupBars := container.NewHBox()

		for i, value := range group.Bars {
			height := b.MaxHeight * (float32(value.Count) / float32(maxValue))

			col := value.Color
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

			labelStr := helpers.FormatValue(value.Count)
			if b.ValueFormatter != nil {
				labelStr = b.ValueFormatter(float64(value.Count))
			}

			valueLabel := widget.NewLabel(labelStr)
			valueLabel.Alignment = fyne.TextAlignCenter

			barCol := container.NewVBox(
				spacer,
				valueLabel,
				bar,
			)

			groupBars.Add(barCol)
		}

		categoryLabel := widget.NewLabel(group.Category)
		categoryLabel.Alignment = fyne.TextAlignCenter

		groupContainer := container.NewVBox(
			groupBars,
			container.NewHBox(layout.NewSpacer(), categoryLabel, layout.NewSpacer()),
		)

		b.innerContainer.Add(container.NewPadded(groupContainer))
	}

	b.innerContainer.Refresh()
	b.Refresh()
}

func (b *BarChart) GroupedContainer() *fyne.Container {
	return b.container
}
