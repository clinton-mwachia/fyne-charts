package usage

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
)

func GroupedLineChart() *fyne.Container {

	series := []charts.LineSeries{
		{
			Name:  "Math",
			Color: color.RGBA{255, 99, 71, 255}, // red
			Points: []charts.LinePoint{
				{10, "Jan"}, {30, "Feb"}, {20, "Mar"},
				{50, "Apr"}, {40, "May"}, {100, "Jun"},
			},
		},
		{
			Name:  "English",
			Color: color.RGBA{65, 105, 225, 255}, // blue
			Points: []charts.LinePoint{
				{80, "Jan"}, {30, "Feb"}, {20, "Mar"},
				{40, "Apr"}, {40, "May"}, {10, "Jun"},
			},
		},
		{
			Name:  "Science",
			Color: color.RGBA{34, 139, 34, 255}, // green
			Points: []charts.LinePoint{
				{20, "Jan"}, {60, "Feb"}, {10, "Mar"},
				{70, "Apr"}, {30, "May"}, {90, "Jun"},
			},
		},
	}

	lineChart := charts.NewLineChart(600, 350, color.RGBA{255, 0, 0, 255})
	lineChart.UpdateSeries(series)

	return container.NewGridWithColumns(1,
		widget.NewCard("Subjects Performance", "Custom colors per category", lineChart.Container()))
}
