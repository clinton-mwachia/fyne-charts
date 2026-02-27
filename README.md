# 📊 Fyne Charts Library

A lightweight collection of reusable chart components built with **Go** and **Fyne UI toolkit**.
This repository provides ready-to-use charts for desktop applications, focused on simplicity, performance, and easy integration.

## ✨ Features

* ✅ Built with **Go + Fyne**
* 📦 Plug-and-play chart components
* 🎨 Customizable colors, sizes, and spacing
* 📊 Multiple chart types (growing collection)
* 🧱 Clean and reusable architecture
* 💻 Desktop-first (offline-friendly)

---

## 📈 Available Charts

* ✔ Bar Chart
* ✔ Grouped Bar Chart
* ✔ Line Chart
* ✔ Grouped Line Chart

> More chart types will be added progressively.

---

## 📂 Project Structure

```
├── main.go
├── go.mod
├── LICENSE
├── README.md  
└── charts/ # the graphs functions
└── usage/ # usage examples for the graphs   
└── charts/        
    └── barChart.go
    └── lineChart.go
```

---

## 🚀 Installation

```bash
go get github.com/clinton-mwachia/fyne-charts
```

---

## 🛠 Usage Example (Bar Chart)

```go
data := map[string]charts.DataPoint{
    "Math":   {Count: 40, Color: color.RGBA{255, 0, 0, 255}},
    "English":{Count: 25, Color: color.RGBA{0, 255, 0, 255}},
    "Science":{Count: 35, Color: color.RGBA{0, 0, 255, 255}},
}

chart := charts.NewBarChart(200, 40, 10)
chart.UpdateData(data)

myWindow.SetContent(chart.Container())
```

---

## 🎨 Customization

Each chart supports:

* Bar width
* Max height
* Spacing
* Custom colors
* Dynamic data updates

Example:

```go
chart := charts.NewBarChart(
    300, // max height
    50,  // bar width
    15,  // spacing
)
```

---

## 🧠 Design Goals

* Minimal dependencies
* No external chart libraries
* Easy to embed into existing Fyne apps
* Good performance for dashboards
* Simple API for developers

---

## 🧪 Examples

Run the app:

```bash
go run main.go
```

---

## 🤝 Contributing

Contributions are welcome!

You can help by:

* Adding new chart types
* Improving performance
* Writing tests
* Improving documentation
* Fixing bugs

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

