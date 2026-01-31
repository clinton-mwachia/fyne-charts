package usage

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
)

func LineChart() *fyne.Container {
	data := []charts.LinePoint{
		{Value: 10, Label: "Jan"},
		{Value: 30, Label: "Feb"},
		{Value: 20, Label: "Mar"},
		{Value: 50, Label: "Apr"},
		{Value: 40, Label: "May"},
		{Value: 100, Label: "June"},
	}

	lineChart := charts.NewLineChart(500, 300, color.RGBA{0, 150, 255, 255})
	lineChart.UpdateData(data)

	lineChart2 := charts.NewLineChart(500, 300, color.RGBA{0, 150, 255, 255})
	lineChart2.UpdateData(data)

	return container.NewGridWithColumns(2,
		widget.NewCard("Chart 1", "", lineChart.Container()),
		widget.NewCard("Chart 2", "", lineChart2.Container()))
}
