# 📊 Fyne Charts Library

A lightweight collection of reusable chart widgets built with **Go** and the **Fyne UI toolkit**.  
This library provides native chart components for desktop and cross-platform applications, focused on simplicity, theme awareness, and easy integration.

## 🖼️ Screenshots

|             Bar Chart              |                 Grouped Bar Chart                  |
| :--------------------------------: | :------------------------------------------------: |
| ![Bar Chart](assets/bar-chart.png) | ![Grouped Bar Chart](assets/grouped-bar-chart.png) |

|              Line Chart              |                  Grouped Line Chart                  |
| :----------------------------------: | :--------------------------------------------------: |
| ![Line Chart](assets/line-chart.png) | ![Grouped Line Chart](assets/grouped-line-chart.png) |

|             Pie Chart              |              Donut Chart               |
| :--------------------------------: | :------------------------------------: |
| ![Pie Chart](assets/pie-chart.png) | ![Donut Chart](assets/donut-chart.png) |

|                     Horizontal Bar Chart                      |                        Percentage Horizontal Chart                         |
| :-----------------------------------------------------------: | :------------------------------------------------------------------------: |
| ![Horizontal Bar Chart Chart](assets/horizontal-barchart.png) | ![Percentage Horizontal Chart ](assets/percentage-horizontal-barchart.png) |

|            Basic Scatter Plot            |                    Connected Sactter Plot                     |
| :--------------------------------------: | :-----------------------------------------------------------: |
| ![Scatter Plot](assets/scatter-plot.png) | ![Connected Sactter Plot ](assets/connected-scatter-plot.png) |

|               Basic Area Plot                |                   Double Sactter Plot                    |
| :------------------------------------------: | :------------------------------------------------------: |
| ![Scatter Plot](assets/basic-area-chart.png) | ![Connected Sactter Plot ](assets/double-area-chart.png) |

## ✨ Features

- ✅ Built with **Go + Fyne**.
- 📦 Plug-and-play chart components—embed directly into any Fyne layout or window
- 🎨 Automatic distinct color palettes, theme-aware axes, and custom `ValueFormatter` hooks
- 📊 Multiple chart types with deterministic ordered data slices
- 🧱 Clean, idiomatic Go library architecture
- 💻 Desktop-first & offline-friendly

---

## 📈 Available Charts

- ✔ **Bar Chart**
- ✔ **Grouped Bar Chart**
- ✔ **Line Chart**
- ✔ **Grouped Line Chart**
- ✔ **Pie Chart**
- ✔ **Donut Chart**
- ✔ **Scatter Plot**
- ✔ **Area Chart**

> More chart types will be added progressively.

---

## 📂 Project Structure

```text
fyne-charts/
├── go.mod
├── go.sum
├── LICENSE
├── README.md
├── types.go                 # Public structs & ValueFormatter
├── barchart.go              # Single-series BarChart widget
├── grouped_barchart.go      # Multi-series Grouped BarChart support
├── linechart.go             # Single-series LineChart widget
├── grouped_linechart.go     # Multi-series Grouped LineChart with legend
├── piechart.go              # Proportional PieChart widget with legend
├── charts_test.go           # Headless Fyne widget tests
├── internal/
│   └── helpers/             # Private color generation & number formatting
└── examples/                # Interactive tabbed showcase app
```

---

## 🚀 Installation

```bash
go get github.com/clinton-mwachia/fyne-charts
```

---

## 🛠 Usage Examples

You can find all examples in the [examples/](https://github.com/clinton-mwachia/fyne-charts/tree/main/examples) directory.

Run the interactive showcase app containing all chart types:

```bash
go run ./examples
```

### Bar Chart

```go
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

	barChart := fynecharts.NewBarChart("Bar Chart", 200, 40, 10)
	barChart.XLabel = "Quarter"
	barChart.YLabel = "Revenue (KES)"
	barChart.UpdateData(subjects)

	myWindow.SetContent(chart)
	myWindow.ShowAndRun()
}
```

### Grouped Line Chart

```go
series := []fynecharts.LineSeries{
	{
		Name:  "Math",
		Color: color.RGBA{255, 99, 71, 255},
		Points: []fynecharts.LinePoint{
			{Value: 10, Label: "Jan"},
			{Value: 30, Label: "Feb"},
			{Value: 50, Label: "Apr"},
		},
	},
	{
		Name:  "Science",
		Color: color.RGBA{34, 139, 34, 255},
		Points: []fynecharts.LinePoint{
			{Value: 20, Label: "Jan"},
			{Value: 60, Label: "Feb"},
			{Value: 90, Label: "Apr"},
		},
	},
}

lineChart := fynecharts.NewLineChart("Performance Trend", 600, 350, nil)
lineChart.UpdateSeries(series)
myWindow.SetContent(lineChart)
```

### Pie Chart

```go
slices := []fynecharts.PieSlice{
	{Label: "Rent", Value: 450},
	{Label: "Food", Value: 250},
	{Label: "Transport", Value: 120},
	{Label: "Savings", Value: 180},
}

pieChart := fynecharts.NewPieChart("Monthly Expenses", 240)
pieChart.UpdateData(slices)
myWindow.SetContent(pieChart)
```

### Horizontal Bar Chart

```go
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
```

### Horizontal Bar Chart (percentage)

```go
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
	hChart2.ShowPercent = true // add this
	hChart.UpdateData(departments)
```

### Scatter Plot

```go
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
	scatter2.ShowConnectingLine = true // to display the connecting line
	scatter.UpdateData(points)
```

---

## 🎨 Customization

Each chart supports:

- **Titles:** Pass a title string to any constructor, or pass `""` to hide the header.
- **Dimensions & spacing:** Max height, bar width, chart width/height, diameter, padding, and point size.
- **Automatic or custom colors:** Leave `Color` as `nil` for built-in distinct colors, or supply your own `color.Color`.
- **Custom value formatting:** Attach a `ValueFormatter` function to format numbers (e.g., currency or percentages).
- **Dynamic updates:** Call `.UpdateData(...)`, `.UpdateGroupedData(...)`, or `.UpdateSeries(...)` anytime to redraw live data.

```go
chart := fynecharts.NewBarChart(
	"Revenue", // title
	300,       // max height
	50,        // bar width
	15,        // spacing
)

chart.ValueFormatter = func(val float64) string {
	return fmt.Sprintf("\$%.0f", val)
}
```

---

## 🧠 Design Goals

- Minimal dependencies (only standard library + Fyne v2)
- No external chart libraries
- Native `fyne.Widget` compatibility for effortless dashboard embedding
- Theme-aware rendering (Light & Dark mode support)
- Simple, predictable API for Go developers

---

## 🧪 Examples

Run the interactive showcase app containing all five chart types:

```bash
go run ./examples
```

---

## 🧪 Tests

Run the headless widget tests:

```bash
go test -v ./...
```

---

## 🏷️ Release & Versioning

Tag a semantic version release to publish updates for `go get` and `pkg.go.dev`:

```bash
git add .
git commit -m "Release v0.2.0: add PieChart and chart titles"
git tag v0.2.0
git push origin main --tags
```

---

## 🤝 Contributing

Contributions are welcome! You can help by:

- Adding new chart types (e.g., Donut, Area, Scatter charts)
- Improving layout responsiveness
- Writing headless Fyne widget tests
- Improving documentation and examples

### Steps:

1. Fork the repo
2. Create a new branch
3. Make your changes
4. Submit a pull request

---

## 📜 License

MIT License – free to use in personal and commercial projects.

---

## 👨‍💻 Author

Developed by **Clinton Moshe**  
Built with ❤️ using Go and Fyne
