package usage

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
)

func BarChart() *fyne.Container {
	// the data
	data := map[string]charts.DataPoint{
		"Math":    {Count: 50, Color: color.RGBA{255, 0, 0, 255}},
		"English": {Count: 30, Color: color.RGBA{0, 255, 0, 255}},
		"Science": {Count: 20, Color: color.RGBA{0, 0, 255, 255}},
	}
	data2 := map[string]charts.DataPoint{
		"Math":    {Count: 50, Color: color.RGBA{255, 0, 0, 255}},
		"English": {Count: 30, Color: color.RGBA{0, 255, 0, 255}},
		"Science": {Count: 20, Color: color.RGBA{0, 0, 255, 255}},
	}

	// bar chart

	barChart := charts.NewBarChart(200, 40, 10)
	barChart.UpdateData(data)

	barChart2 := charts.NewBarChart(200, 40, 10)
	barChart2.UpdateData(data2)
	return container.NewGridWithColumns(2,
		widget.NewCard("Chart 1", "", barChart.Container()),
		widget.NewCard("Chart 2", "", barChart2.Container()))
}
