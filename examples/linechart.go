package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func LineChart() *fyne.Container {
	points := []fynecharts.LinePoint{
		{Value: 20, Label: "Jan"},
		{Value: 45, Label: "Feb"},
		{Value: 35, Label: "Mar"},
		{Value: 80, Label: "Apr"},
		{Value: 65, Label: "May"},
		{Value: 95, Label: "Jun"},
	}

	lineChart := fynecharts.NewLineChart("Line Chart", 600, 350, color.RGBA{65, 105, 225, 255})
	lineChart.UpdateData(points)

	return container.NewGridWithColumns(1,
		widget.NewCard("Monthly Trend", "", lineChart),
	)
}
