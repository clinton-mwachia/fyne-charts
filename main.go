package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"github.com/clinton-mwachia/fyne-charts/usage"
)

func main() {
	myApp := app.New()
	window := myApp.NewWindow("Fyne Graphs & Charts")

	//  tabs
	tabs := container.NewAppTabs(
		container.NewTabItem("BarGraph", usage.BarChart()),
		container.NewTabItem("Grouped BarGraph", usage.GroupedBarChart()),
		container.NewTabItem("Line Chart", usage.LineChart()),
		container.NewTabItem("Grouped Line Chart", usage.GroupedLineChart()),
	)

	// tab position
	tabs.SetTabLocation(container.TabLocationTop)

	window.SetContent(tabs)
	window.Resize(fyne.NewSize(400, 300))
	window.ShowAndRun()
}
