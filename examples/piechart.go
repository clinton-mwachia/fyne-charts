package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func PieChart() *fyne.Container {
	expenses := []fynecharts.PieSlice{
		{Label: "Rent", Value: 450},
		{Label: "Food", Value: 250},
		{Label: "Transport", Value: 120},
		{Label: "Savings", Value: 180},
	}

	pie := fynecharts.NewPieChart("Monthly Expenses", 220)
	pie.UpdateData(expenses)

	return container.NewGridWithColumns(2,
		widget.NewCard("Monthly Breakdown", "Auto-generated slice colors & percentages", pie),
	)
}
