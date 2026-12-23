package main

import (
	"fmt"
	"image/color"

	fynecharts "github.com/clinton-mwachia/fyne-charts"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func AreaChart() *fyne.Container {
	// 1. Single-series Area Chart
	revenue := []fynecharts.LinePoint{
		{Value: 120, Label: "Jan"},
		{Value: 190, Label: "Feb"},
		{Value: 160, Label: "Mar"},
		{Value: 260, Label: "Apr"},
		{Value: 310, Label: "May"},
		{Value: 390, Label: "Jun"},
	}

	singleArea := fynecharts.NewAreaChart("Monthly Revenue", 520, 320, color.RGBA{56, 189, 248, 255})
	singleArea.XLabel = "Month"
	singleArea.YLabel = "Revenue (KES)"
	singleArea.ValueFormatter = func(v float64) string { return fmt.Sprintf("%.0fK", v) }
	singleArea.UpdateData(revenue)

	// 2. Multi-series Overlapping Area Chart
	series := []fynecharts.LineSeries{
		{
			Name:  "Income",
			Color: color.RGBA{34, 197, 94, 255},
			Points: []fynecharts.LinePoint{
				{Value: 200, Label: "Q1"},
				{Value: 280, Label: "Q2"},
				{Value: 340, Label: "Q3"},
				{Value: 420, Label: "Q4"},
			},
		},
		{
			Name:  "Expenses",
			Color: color.RGBA{239, 68, 68, 255},
			Points: []fynecharts.LinePoint{
				{Value: 140, Label: "Q1"},
				{Value: 175, Label: "Q2"},
				{Value: 210, Label: "Q3"},
				{Value: 240, Label: "Q4"},
			},
		},
	}

	multiArea := fynecharts.NewAreaChart("Income vs Expenses", 560, 320, nil)
	multiArea.XLabel = "Quarter"
	multiArea.YLabel = "Amount (KES)"
	multiArea.UpdateSeries(series)

	return container.NewGridWithColumns(2,
		widget.NewCard("Single Area Plot", "", singleArea),
		widget.NewCard("Multi-Series Area Plot", "", multiArea),
	)
}
