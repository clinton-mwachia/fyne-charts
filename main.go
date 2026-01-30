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
		container.NewTabItem("Line Chart", usage.LineChart()),
	)

	// tab position
	tabs.SetTabLocation(container.TabLocationTop)

	window.SetContent(tabs)
	window.Resize(fyne.NewSize(600, 400))
	window.ShowAndRun()
}
