package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

func main() {
	myApp := app.New()
	window := myApp.NewWindow("Fyne Graphs & Charts")

	//  tabs
	tabs := container.NewAppTabs(
		container.NewTabItem("BarGraph", BarChart()),
		container.NewTabItem("Grouped BarGraph", GroupedBarChart()),
		container.NewTabItem("Line Chart", LineChart()),
		container.NewTabItem("Grouped Line Chart", GroupedLineChart()),
		container.NewTabItem("Pie Chart", PieChart()),
		container.NewTabItem("Donut Chart", DonutChart()),
		container.NewTabItem("Horizontal Bar Chart", HorizontalBarChart()),
		container.NewTabItem("Scatter Chart", ScatterChart()),
		container.NewTabItem("Area Chart", AreaChart()),
	)

	// tab position
	tabs.SetTabLocation(container.TabLocationTop)

	window.SetContent(tabs)
	window.Resize(fyne.NewSize(400, 300))
	window.ShowAndRun()
}
