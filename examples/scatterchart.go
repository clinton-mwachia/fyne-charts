package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	fynecharts "github.com/clinton-mwachia/fyne-charts"
)

func ScatterChart() *fyne.Container {
	points := []fynecharts.ScatterPoint{
		{X: 2, Y: 55, Label: "Alice"},
		{X: 4, Y: 68, Label: "Brian"},
		{X: 5, Y: 74, Label: "Carol"},
		{X: 7, Y: 85, Label: "David"},
		{X: 9, Y: 94, Label: "Eve"},
		{X: 10, Y: 90, Label: "James"},
		{X: 10, Y: 100, Label: "Clinton"},
	}

	// basic
	scatter := fynecharts.NewScatterChart("Study Hours vs Exam Score", 520, 340)
	scatter.XFormatter = func(v float64) string { return fmt.Sprintf("%.0fh", v) }
	scatter.YFormatter = func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
	scatter.XLabel = "Study Hours"
	scatter.YLabel = "Exam Score (%)"
	scatter.UpdateData(points)

	// scatter with connecting line
	scatter2 := fynecharts.NewScatterChart("Study Hours vs Exam Score", 520, 340)
	scatter2.XFormatter = func(v float64) string { return fmt.Sprintf("%.0fh", v) }
	scatter2.YFormatter = func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
	scatter2.XLabel = "Study Hours"
	scatter2.YLabel = "Exam Score (%)"
	scatter2.ShowConnectingLine = true // to display the connecting line
	scatter2.UpdateData(points)

	return container.NewGridWithColumns(2,
		widget.NewCard("Correlation Plot", "Custom X/Y formatters and point labels", scatter),
		widget.NewCard("Correlation Plot 2", "With Connecting line", scatter2),
	)
}
