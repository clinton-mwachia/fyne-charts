package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func HorizontalBarChart() *fyne.Container {
	departments := []fynecharts.BarPoint{
		{Label: "Software Engineering", Count: 420},
		{Label: "Product Design", Count: 280},
		{Label: "Customer Support", Count: 350},
		{Label: "Sales & Marketing", Count: 310},
		{Label: "Quality Assurance", Count: 190},
	}

	hChart := fynecharts.NewHorizontalBarChart("Department Headcount", 260, 24)
	hChart.LabelWidth = 150
	hChart.ValueFormatter = func(v float64) string {
		return fmt.Sprintf("%.0f", v)
	}
	hChart.UpdateData(departments)

	return container.NewGridWithColumns(2,
		widget.NewCard("Horizontal Bar Chart", "Ideal for long category labels", hChart),
	)
}
