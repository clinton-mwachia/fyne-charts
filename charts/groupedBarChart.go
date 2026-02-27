package charts

import (
	"image/color"

	"github.com/clinton-mwachia/fyne-charts/helpers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type GroupDataPoint struct {
	Label string
	Count int64
	Color color.Color
}

func (b *BarChart) UpdateGroupedData(data map[string][]GroupDataPoint) {
	inner := b.container.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	inner.Objects = nil

	var maxValue int64
	for _, group := range data {
		for _, v := range group {
			if v.Count > maxValue {
				maxValue = v.Count
			}
		}
	}
	if maxValue == 0 {
		maxValue = 1
	}

	for category, group := range data {
		groupBars := container.NewHBox()

		for _, value := range group {
			height := b.maxHeight * (float32(value.Count) / float32(maxValue))

			bar := canvas.NewRectangle(value.Color)
			bar.SetMinSize(fyne.NewSize(b.barWidth, height))

			spacer := canvas.NewRectangle(color.Transparent)
			spacer.SetMinSize(fyne.NewSize(b.barWidth, b.maxHeight-height))

			valueLabel := widget.NewLabel(helpers.FormatValue(value.Count))
			valueLabel.Alignment = fyne.TextAlignCenter

			barCol := container.NewVBox(
				spacer,
				valueLabel,
				bar,
			)

			groupBars.Add(barCol)
		}

		categoryLabel := widget.NewLabel(category)
		categoryLabel.Alignment = fyne.TextAlignCenter

		groupContainer := container.NewVBox(
			groupBars,
			container.NewHBox(layout.NewSpacer(), categoryLabel, layout.NewSpacer()),
		)

		inner.Add(container.NewPadded(groupContainer))
	}

	b.container.Refresh()
}

func (b *BarChart) GroupedContainer() *fyne.Container {
	return b.container
}
