package fynecharts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type ValueFormatter func(val float64) string

type BarPoint struct {
	Label string
	Count int64
	Color color.Color
}

type BarChart struct {
	widget.BaseWidget
	MaxHeight      float32
	BarWidth       float32
	Spacing        float32
	ValueFormatter ValueFormatter

	container      *fyne.Container
	innerContainer *fyne.Container
}

// LinePoint represents a single coordinate on a line series.
type LinePoint struct {
	Value float64
	Label string
}

// LineSeries represents a named dataset for LineChart and GroupedLineChart.
type LineSeries struct {
	Name   string
	Color  color.Color
	Points []LinePoint
}

// LineChart displays a single-series line plot.
type LineChart struct {
	widget.BaseWidget

	Width          float32
	Height         float32
	LineColor      color.Color
	PointSize      float32
	Padding        float32
	ValueFormatter ValueFormatter

	container *fyne.Container
	content   *fyne.Container
}

// BarGroup represents a named category containing multiple grouped bars.
type BarGroup struct {
	Category string
	Bars     []BarPoint
}
