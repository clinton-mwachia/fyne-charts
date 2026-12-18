package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func GroupedLineChart() *fyne.Container {
	series := []fynecharts.LineSeries{
		{
			Name:  "Math",
			Color: color.RGBA{255, 99, 71, 255}, // red
			Points: []fynecharts.LinePoint{
				{Value: 10, Label: "Jan"}, {Value: 30, Label: "Feb"}, {Value: 20, Label: "Mar"},
				{Value: 50, Label: "Apr"}, {Value: 40, Label: "May"}, {Value: 100, Label: "Jun"},
			},
		},
		{
			Name:  "English",
			Color: color.RGBA{65, 105, 225, 255}, // blue
			Points: []fynecharts.LinePoint{
				{Value: 80, Label: "Jan"}, {Value: 30, Label: "Feb"}, {Value: 20, Label: "Mar"},
				{Value: 40, Label: "Apr"}, {Value: 40, Label: "May"}, {Value: 10, Label: "Jun"},
			},
		},
		{
			Name:  "Science",
			Color: color.RGBA{34, 139, 34, 255}, // green
			Points: []fynecharts.LinePoint{
				{Value: 20, Label: "Jan"}, {Value: 60, Label: "Feb"}, {Value: 10, Label: "Mar"},
				{Value: 70, Label: "Apr"}, {Value: 30, Label: "May"}, {Value: 90, Label: "Jun"},
			},
		},
	}

	lineChart := fynecharts.NewLineChart("Grouped Line Chart", 600, 350, nil)
	lineChart.UpdateSeries(series)

	return container.NewGridWithColumns(1,
		widget.NewCard("Subjects Performance", "Custom colors per category", lineChart),
	)
}
