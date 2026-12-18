package fynecharts

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/clinton-mwachia/fyne-charts/internal/helpers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewHorizontalBarChart(title string, maxWidth, barHeight float32) *HorizontalBarChart {
	if maxWidth <= 0 {
		maxWidth = 260
	}
	if barHeight <= 0 {
		barHeight = 24
	}

	mainBorder := canvas.NewRectangle(color.Transparent)
	mainBorder.StrokeWidth = 2
	mainBorder.StrokeColor = color.Gray{0x99}

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	if title == "" {
		titleLabel.Hide()
	}

	rows := container.NewVBox()
	body := container.NewBorder(titleLabel, nil, nil, nil, container.NewCenter(rows))
	main := container.NewStack(mainBorder, container.NewPadded(body))

	h := &HorizontalBarChart{
		Title:         title,
		MaxWidth:      maxWidth,
		BarHeight:     barHeight,
		LabelWidth:    110,
		container:     main,
		titleLabel:    titleLabel,
		rowsContainer: rows,
	}
	h.ExtendBaseWidget(h)
	return h
}

// UpdateData redraws the horizontal bars in the exact slice order provided.
func (h *HorizontalBarChart) UpdateData(data []BarPoint) {
	h.rowsContainer.Objects = nil

	if h.titleLabel != nil {
		if h.Title != "" {
			h.titleLabel.SetText(h.Title)
			h.titleLabel.Show()
		} else {
			h.titleLabel.Hide()
		}
	}

	if len(data) == 0 {
		h.Refresh()
		return
	}

	var maxCount int64
	var totalCount int64
	for _, item := range data {
		if item.Count > maxCount {
			maxCount = item.Count
		}
		if item.Count > 0 {
			totalCount += item.Count
		}
	}
	if maxCount == 0 {
		maxCount = 1
	}
	if totalCount == 0 {
		totalCount = 1
	}

	autoColors := helpers.GenerateDistinctColors(len(data))

	for i, item := range data {
		barW := h.MaxWidth * (float32(item.Count) / float32(maxCount))
		if item.Count > 0 && barW < 4 {
			barW = 4
		}

		col := item.Color
		if col == nil {
			if i < len(autoColors) {
				col = autoColors[i]
			} else {
				col = theme.Color(theme.ColorNamePrimary)
			}
		}

		bar := canvas.NewRectangle(col)
		bar.SetMinSize(fyne.NewSize(barW, h.BarHeight))

		trailingSpacer := canvas.NewRectangle(color.Transparent)
		trailingSpacer.SetMinSize(fyne.NewSize(h.MaxWidth-barW, h.BarHeight))

		var labelStr string
		if h.ShowPercent {
			pct := (float64(item.Count) / float64(totalCount)) * 100
			if h.ValueFormatter != nil {
				labelStr = h.ValueFormatter(pct)
				if !strings.HasSuffix(labelStr, "%") {
					labelStr += "%"
				}
			} else {
				labelStr = fmt.Sprintf("%.1f%%", pct)
			}
		} else {
			if h.ValueFormatter != nil {
				labelStr = h.ValueFormatter(float64(item.Count))
			} else {
				labelStr = helpers.FormatValue(item.Count)
			}
		}

		valueLabel := widget.NewLabel(labelStr)
		// ... rest of row layout remains the same

		catLabel := widget.NewLabelWithStyle(item.Label, fyne.TextAlignTrailing, fyne.TextStyle{})
		fixedLabel := container.NewGridWrap(fyne.NewSize(h.LabelWidth, h.BarHeight), catLabel)

		barTrack := container.NewHBox(bar, valueLabel, trailingSpacer)
		row := container.NewHBox(fixedLabel, barTrack)

		h.rowsContainer.Add(container.NewPadded(row))
	}

	h.rowsContainer.Refresh()
	h.Refresh()
}

func (h *HorizontalBarChart) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(h.container)
}
