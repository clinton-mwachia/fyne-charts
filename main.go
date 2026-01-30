package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Fyne Graphs & Charts")

	//  tabs
	tabs := container.NewAppTabs(
		container.NewTabItem("BarGraph", widget.NewLabel("Welcome to Bar Graph")),
	)

	// tab position
	tabs.SetTabLocation(container.TabLocationTop)

	myWindow.SetContent(tabs)
	myWindow.Resize(fyne.NewSize(600, 600))
	myWindow.ShowAndRun()
}
