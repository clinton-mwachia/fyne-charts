package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

type Data struct {
	Category string
	Count    int64
}

func BarChart() *fyne.Container {
	// 1. Data coming from the DB
	myData := []Data{
		{Category: "Math", Count: 50},
		{Category: "English", Count: 30},
		{Category: "Science", Count: 40},
		{Category: "Physics", Count: 60},
		{Category: "Chemistry", Count: 60},
		{Category: "Agriculture", Count: 200},
	}

	var subjects []fynecharts.BarPoint
	for _, details := range myData {
		subjects = append(subjects, fynecharts.BarPoint{
			Label: details.Category,
			Count: details.Count,
		})
	}

	// 2. Data summary 2
	myData2 := []Data{
		{Category: "Oranges", Count: 50},
		{Category: "Mangoes", Count: 30},
		{Category: "Pineapple", Count: 40},
		{Category: "Banana", Count: 60},
		{Category: "Kiwi", Count: 5},
	}

	var fruits []fynecharts.BarPoint
	for _, details := range myData2 {
		fruits = append(fruits, fynecharts.BarPoint{
			Label: details.Category,
			Count: details.Count,
		})
	}

	// Create and populate charts
	barChart := fynecharts.NewBarChart("Bar Chart", 200, 40, 10)
	barChart.XLabel = "Quarter"
	barChart.YLabel = "Revenue (KES)"
	barChart.UpdateData(subjects)

	barChart2 := fynecharts.NewBarChart("Bar Chart 2", 200, 40, 10)
	barChart2.XLabel = "Quantity"
	barChart2.YLabel = "Revenue (KES)"
	barChart2.UpdateData(fruits)

	// Pass barChart and barChart2 directly as Fyne widgets
	return container.NewGridWithColumns(2,
		widget.NewCard("Subjects", "", barChart),
		widget.NewCard("Fruits", "", barChart2),
	)
}
