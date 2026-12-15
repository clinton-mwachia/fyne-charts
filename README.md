📊 Fyne Charts Library

A lightweight collection of reusable chart widgets built with Go and the Fyne UI toolkit.
This library provides native chart components for desktop and cross-platform applications, focused on simplicity, theme awareness, and easy integration.

✨ Features

• ✅ Built with Go + Fyne.

• 📦 Plug-and-play chart components.

• 🎨 Automatic distinct color palettes, theme-aware axes, and custom ValueFormatter hooks.

• 📊 Multiple chart types with deterministic ordered data slices.

• 🧱 Clean, idiomatic Go library architecture.

• 💻 Desktop-first & offline-friendly

📈 Available Charts

• ✔ Bar Chart.

• ✔ Grouped Bar Chart.

• ✔ Line Chart.

• ✔ Grouped Line Chart.

More chart types will be added progressively.

📂 Project Structure

🚀 Installation

```bash
go get github.com/clinton-mwachia/fyne-charts
```

🛠 Usage Examples

Bar Chart

```bash
go
package main

import (
"image/color"

    "fyne.io/fyne/v2/app"
    fynecharts "github.com/clinton-mwachia/fyne-charts"

)

func main() {
myApp := app.New()
myWindow := myApp.NewWindow("Bar Chart")

    data := []fynecharts.BarPoint{
    	{Label: "Math", Count: 40, Color: color.RGBA{255, 0, 0, 255}},
    	{Label: "English", Count: 25, Color: color.RGBA{0, 255, 0, 255}},
    	{Label: "Science", Count: 35, Color: color.RGBA{0, 0, 255, 255}},
    }

    chart := fynecharts.NewBarChart(200, 40, 10)
    chart.UpdateData(data)

    myWindow.SetContent(chart)
    myWindow.ShowAndRun()

}
```

Grouped Line Chart

```bash
series := []fynecharts.LineSeries{
    {
        Name: "Math",
        Color: color.RGBA{255, 99, 71, 255},
        Points: []fynecharts.LinePoint{
            {Value: 10, Label: "Jan"},
            {Value: 30, Label: "Feb"},
            {Value: 50, Label: "Apr"},
        },
    },
{
    Name: "Science",
    Color: color.RGBA{34, 139, 34, 255},
    Points: []fynecharts.LinePoint{
            {Value: 20, Label: "Jan"},
            {Value: 60, Label: "Feb"},
            {Value: 90, Label: "Apr"},
        },
    },
}
}
lineChart := fynecharts.NewLineChart(600, 350, nil)
lineChart.UpdateSeries(series)
myWindow.SetContent(lineChart)
```

🎨 Customization

Each chart supports:

• Dimensions & spacing: Max height, bar width, chart width/height, padding, and point size.

• Automatic or custom colors: Leave Color as nil for built-in distinct colors, or supply your own color.Color

• Custom value formatting: Attach a ValueFormatter function to format numbers (e.g., currency or percentages)

• Dynamic updates: Call .UpdateData(...) or .UpdateSeries(...) anytime to redraw live data

```bash
chart := fynecharts.NewBarChart(
300, // max height
50, // bar width
15, // spacing
)

chart.ValueFormatter = func(val float64) string {
return fmt.Sprintf("$%.0f", val)
}
```

🧠 Design Goals

• Minimal dependencies (only standard library + Fyne v2).

• No external chart libraries.

• Native fyne.Widget compatibility for effortless dashboard embedding.

• Theme-aware rendering (Light & Dark mode support).

• Simple, predictable API for Go developers

🧪 Examples

Run the interactive showcase app containing all four chart types:

```bash
go run ./examples
```

🧪 Tests

Run the tests with

```bash
go test
```

Set Tags

Run the tests with

```bash
git add .
git commit -m "Release v0.1.0: refactor into root fynecharts library"
git tag v0.1.0
git push origin main --tags
```

🤝 Contributing

Contributions are welcome!
You can help by:

• Adding new chart types (e.g., Pie, Donut, Area charts).

• Improving layout responsiveness.

• Writing headless Fyne widget tests.

• Improving documentation and examples

Steps:

1. Fork the repo
2. Create a new branch
3. Make your changes
4. Submit a pull request

📜 License

MIT License – free to use in personal and commercial projects.

👨‍💻 Author

Developed by **Clinton Moshe**
Built with ❤️ using Go and Fyne
