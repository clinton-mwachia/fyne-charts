package fynecharts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/internal/helpers"
)

func (b *BarChart) UpdateGroupedData(groups []BarGroup) {
	b.innerContainer.Objects = nil
	b.xLabelsRow.Objects = nil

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

	b.syncLabels(maxValue)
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

		// Bars sit directly on top of the X-axis line
		b.innerContainer.Add(container.NewPadded(groupBars))

		// Category label sits underneath the X-axis line centered under the group's width
		groupWidth := groupBars.MinSize().Width
		if groupWidth < b.BarWidth {
			groupWidth = b.BarWidth
		}
		categoryLabel := widget.NewLabelWithStyle(group.Category, fyne.TextAlignCenter, fyne.TextStyle{})
		catSlot := container.NewGridWrap(fyne.NewSize(groupWidth, categoryLabel.MinSize().Height), categoryLabel)
		b.xLabelsRow.Add(container.NewPadded(catSlot))
	}

	b.innerContainer.Refresh()
	b.xLabelsRow.Refresh()
	b.Refresh()
}
