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

// UpdateGroupedData renders grouped bars and auto-rotates X category labels if they overlap.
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

	// Pre-build bar groups to measure each group's actual width before rendering X labels
	builtGroups := make([]*fyne.Container, len(groups))
	groupWidths := make([]float32, len(groups))
	shouldRotateX := b.RotateXLabels

	for gIdx, group := range groups {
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

		gWidth := groupBars.MinSize().Width
		if gWidth < b.BarWidth {
			gWidth = b.BarWidth
		}
		builtGroups[gIdx] = groupBars
		groupWidths[gIdx] = gWidth

		if !shouldRotateX {
			probe := widget.NewLabel(group.Category)
			if probe.MinSize().Width > gWidth+theme.Padding() {
				shouldRotateX = true
			}
		}
	}

	fgCol := theme.Color(theme.ColorNameForeground)

	for gIdx, group := range groups {
		b.innerContainer.Add(container.NewPadded(builtGroups[gIdx]))

		gWidth := groupWidths[gIdx]
		if shouldRotateX {
			rotImg := renderRotatedText(group.Category, -45, fgCol)
			catSlot := container.NewGridWrap(fyne.NewSize(gWidth, rotImg.MinSize().Height), container.NewCenter(rotImg))
			b.xLabelsRow.Add(container.NewPadded(catSlot))
		} else {
			categoryLabel := widget.NewLabelWithStyle(group.Category, fyne.TextAlignCenter, fyne.TextStyle{})
			catSlot := container.NewGridWrap(fyne.NewSize(gWidth, categoryLabel.MinSize().Height), categoryLabel)
			b.xLabelsRow.Add(container.NewPadded(catSlot))
		}
	}

	b.innerContainer.Refresh()
	b.xLabelsRow.Refresh()
	b.Refresh()
}
