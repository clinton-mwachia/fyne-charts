package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func DonutChart() *fyne.Container {
	slices := []fynecharts.PieSlice{
		{Label: "Rent", Value: 450},
		{Label: "Food", Value: 250},
		{Label: "Transport", Value: 120},
		{Label: "Savings", Value: 180},
	}

	donut := fynecharts.NewDonutChart("Monthly Budget", 240)
	donut.ValueFormatter = func(v float64) string {
		return fmt.Sprintf("KES %.0f", v)
	}
	donut.UpdateData(slices)

	return container.NewGridWithColumns(2,
		widget.NewCard("Budget Ring", "Custom ring thickness & center total", donut),
	)
}
