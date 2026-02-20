package usage

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
)

// will be coming fron the db
// this is used for demonstration
type ApiPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

func LineChart() *fyne.Container {
	// data coming from the backend
	// this is used for demonstration
	myLineData := []ApiPoint{
		{Value: 10, Label: "Jan"},
		{Value: 30, Label: "Feb"},
		{Value: 20, Label: "Mar"},
		{Value: 50, Label: "Apr"},
		{Value: 40, Label: "May"},
		{Value: 100, Label: "June"},
	}

	var data []charts.LinePoint

	for _, item := range myLineData {
		data = append(data, charts.LinePoint{
			Value: item.Value,
			Label: item.Label,
		})
	}

	myLineData2 := []ApiPoint{
		{Value: 80, Label: "Jan"},
		{Value: 30, Label: "Feb"},
		{Value: 20, Label: "Mar"},
		{Value: 40, Label: "Apr"},
		{Value: 40, Label: "May"},
		{Value: 10, Label: "June"},
		{Value: 0, Label: "Dec"},
	}

	var data2 []charts.LinePoint

	for _, item := range myLineData2 {
		data2 = append(data2, charts.LinePoint{
			Value: item.Value,
			Label: item.Label,
		})
	}

	lineChart := charts.NewLineChart(500, 300, color.RGBA{0, 150, 255, 255})
	lineChart.UpdateData(data)

	lineChart2 := charts.NewLineChart(500, 300, color.RGBA{0, 150, 255, 255})
	lineChart2.UpdateData(data2)

	return container.NewGridWithColumns(2,
		widget.NewCard("Chart 1", "", lineChart.Container()),
		widget.NewCard("Chart 2", "", lineChart2.Container()))
}
