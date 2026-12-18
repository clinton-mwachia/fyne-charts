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

	// with values
	hChart := fynecharts.NewHorizontalBarChart("Department Headcount", 260, 24)
	hChart.LabelWidth = 150
	hChart.ValueFormatter = func(v float64) string {
		return fmt.Sprintf("%.0f", v)
	}
	hChart.UpdateData(departments)

	// with percentage
	hChart2 := fynecharts.NewHorizontalBarChart("Department Headcount (%)", 260, 24)
	hChart2.LabelWidth = 150
	hChart2.ValueFormatter = func(v float64) string {
		return fmt.Sprintf("%.0f", v)
	}
	hChart2.ShowPercent = true
	hChart2.UpdateData(departments)

	return container.NewGridWithColumns(2,
		widget.NewCard("Horizontal Bar Chart", "Ideal for long category labels", hChart),
		widget.NewCard("Horizontal Bar Chart (%)", "Display percentages", hChart2),
	)
}
