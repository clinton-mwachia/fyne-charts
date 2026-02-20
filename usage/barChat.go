package usage

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/clinton-mwachia/fyne-charts/charts"
	"github.com/clinton-mwachia/fyne-charts/helpers"
)

type Data struct {
	Category string
	Count    int64
}

func BarChart() *fyne.Container {
	// data coming from the db
	myData := []Data{
		{Category: "Math", Count: 50},
		{Category: "English", Count: 30},
		{Category: "Science", Count: 40},
		{Category: "Physics", Count: 60},
	}
	categoryData := make(map[string]charts.DataPoint)
	// generate colors
	categoryColors := helpers.GenerateDistinctColors(len(myData))
	i := 0
	for _, details := range myData {
		categoryData[details.Category] = charts.DataPoint{
			Count: details.Count,
			Color: categoryColors[i],
		}
		i++
	}

	// data summarie 2
	// data coming from the db
	myData2 := []Data{
		{Category: "Oranges", Count: 50},
		{Category: "Mangoes", Count: 30},
		{Category: "Pineapple", Count: 40},
		{Category: "Banana", Count: 60},
		{Category: "Kiwi", Count: 5},
	}
	categoryData2 := make(map[string]charts.DataPoint)
	// generate colors
	categoryColors2 := helpers.GenerateDistinctColors(len(myData2))
	i2 := 0
	for _, details := range myData2 {
		categoryData2[details.Category] = charts.DataPoint{
			Count: details.Count,
			Color: categoryColors2[i2],
		}
		i2++
	}

	// bar chart

	barChart := charts.NewBarChart(200, 40, 10)
	barChart.UpdateData(categoryData)

	barChart2 := charts.NewBarChart(200, 40, 10)
	barChart2.UpdateData(categoryData2)

	return container.NewGridWithColumns(2,
		widget.NewCard("Subjects", "", barChart.Container()),
		widget.NewCard("Fruits", "", barChart2.Container()))
}
