package usage

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
)

func GroupedBarChart() *fyne.Container {

	groupedData := map[string][]charts.GroupDataPoint{
		"Math": {
			{Label: "2024", Count: 50, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 70, Color: color.RGBA{0, 0, 255, 255}},
		},
		"English": {
			{Label: "2024", Count: 30, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 55, Color: color.RGBA{0, 0, 255, 255}},
		},
		"Science": {
			{Label: "2024", Count: 40, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 60, Color: color.RGBA{0, 0, 255, 255}},
		},
	}

	barChart := charts.NewBarChart(200, 20, 10)
	barChart.UpdateGroupedData(groupedData)

	groupedData2 := map[string][]charts.GroupDataPoint{
		"Profit": {
			{Label: "2024", Count: 10, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 20, Color: color.RGBA{0, 0, 255, 255}},
		},
		"Expenses": {
			{Label: "2024", Count: 30, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 155, Color: color.RGBA{0, 0, 255, 255}},
		},
		"Loss": {
			{Label: "2024", Count: 20, Color: color.RGBA{255, 0, 0, 255}},
			{Label: "2025", Count: 30, Color: color.RGBA{0, 0, 255, 255}},
		},
	}

	barChart2 := charts.NewBarChart(200, 20, 10)
	barChart2.UpdateGroupedData(groupedData2)

	return container.NewGridWithColumns(2,
		widget.NewCard("Profit", "2024 vs 2025", barChart.GroupedContainer()),
		widget.NewCard("Income", "2024 vs 2025", barChart2.GroupedContainer()))
}
