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

type DataPoint struct {
	Count int64
	Color color.Color
}

func (b *BarChart) UpdateData(data map[string]DataPoint) {
	// Get the inner HBox container
	innerContainer := b.container.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	innerContainer.Objects = nil

	var totalCount int64
	for _, v := range data {
		totalCount += v.Count
	}
	if totalCount == 0 {
		totalCount = 1
	}

	for label, value := range data {
		height := b.maxHeight * (float32(value.Count) / float32(totalCount))

		bar := canvas.NewRectangle(value.Color)
		bar.SetMinSize(fyne.NewSize(b.barWidth, height))

		spacer := canvas.NewRectangle(color.Transparent)
		spacer.SetMinSize(fyne.NewSize(b.barWidth, b.maxHeight-height))

		valueLabel := widget.NewLabel(helpers.FormatValue(value.Count))
		valueLabel.Alignment = fyne.TextAlignCenter

		barContainer := container.NewVBox(
			spacer,
			valueLabel,
			bar,
		)

		labelWidget := widget.NewLabel(label)

		barSection := container.NewVBox(
			barContainer,
			container.NewHBox(layout.NewSpacer(), labelWidget, layout.NewSpacer()),
		)

		paddedContainer := container.NewPadded(barSection)

		innerContainer.Add(paddedContainer)
	}
	b.container.Refresh()
}

func (b *BarChart) Container() *fyne.Container {
	return b.container
}
