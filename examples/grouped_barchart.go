package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func GroupedBarChart() *fyne.Container {
	groupedData := []fynecharts.BarGroup{
		{
			Category: "Math",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 50, Color: color.RGBA{255, 0, 0, 255}},
				{Label: "2025", Count: 70, Color: color.RGBA{0, 0, 255, 255}},
			},
		},
		{
			Category: "English",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 30, Color: color.RGBA{255, 0, 0, 255}},
				{Label: "2025", Count: 55, Color: color.RGBA{0, 0, 255, 255}},
			},
		},
		{
			Category: "Science",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 40, Color: color.RGBA{255, 0, 0, 255}},
				{Label: "2025", Count: 60, Color: color.RGBA{0, 0, 255, 255}},
			},
		},
	}

	barChart := fynecharts.NewBarChart("Grouped bar chart", 200, 20, 10)
	barChart.XLabel = ""
	barChart.YLabel = "Revenue (KES)"
	barChart.UpdateGroupedData(groupedData)

	groupedData2 := []fynecharts.BarGroup{
		{
			Category: "Profit",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 10},
				{Label: "2025", Count: 20},
			},
		},
		{
			Category: "Expenses",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 30},
				{Label: "2025", Count: 155},
			},
		},
		{
			Category: "Loss",
			Bars: []fynecharts.BarPoint{
				{Label: "2024", Count: 20},
				{Label: "2025", Count: 30},
			},
		},
	}

	barChart2 := fynecharts.NewBarChart("Grouped Bar Chart", 200, 20, 10)
	barChart2.XLabel = "Quantity"
	barChart2.YLabel = "Revenue (KES)"
	barChart2.UpdateGroupedData(groupedData2)

	return container.NewGridWithColumns(2,
		widget.NewCard("Subjects", "2024 vs 2025", barChart),
		widget.NewCard("Financials", "2024 vs 2025", barChart2),
	)
}
