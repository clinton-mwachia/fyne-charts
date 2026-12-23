package fynecharts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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

	Title          string
	XLabel         string
	YLabel         string
	RotateXLabels  bool
	MaxHeight      float32
	BarWidth       float32
	Spacing        float32
	ValueFormatter ValueFormatter

	container      *fyne.Container
	titleLabel     *widget.Label
	yTitleLabel    *widget.Label
	xTitleLabel    *widget.Label
	maxYTickLabel  *widget.Label
	yTickCol       *fyne.Container
	leftSpacer     *canvas.Rectangle
	innerContainer *fyne.Container
	xLabelsRow     *fyne.Container
}

// LinePoint represents a single coordinate on a line series.
type LinePoint struct {
	Value float64
	Label string
}

// LineSeries
type LineSeries struct {
	Name   string
	Color  color.Color
	Points []LinePoint
}

// LineChart
type LineChart struct {
	widget.BaseWidget

	Title          string
	Width          float32
	Height         float32
	LineColor      color.Color
	PointSize      float32
	Padding        float32
	ValueFormatter ValueFormatter

	container  *fyne.Container
	titleLabel *widget.Label
	content    *fyne.Container
}

// bar graph
type BarGroup struct {
	Category string
	Bars     []BarPoint
}

// pie chart
type PieSlice struct {
	Label string
	Value float64
	Color color.Color
}

type PieChart struct {
	widget.BaseWidget

	Title          string
	Diameter       float32
	ShowPercent    bool
	ValueFormatter ValueFormatter

	titleLabel *widget.Label
	container  *fyne.Container
	pieHolder  *fyne.Container
	legendBox  *fyne.Container
}

// donut chart
type DonutChart struct {
	widget.BaseWidget

	Title            string
	Diameter         float32
	InnerRadiusRatio float32
	CenterText       string
	ShowPercent      bool
	ValueFormatter   ValueFormatter

	container  *fyne.Container
	titleLabel *widget.Label
	pieHolder  *fyne.Container
	legendBox  *fyne.Container
}

// horizontal bar chart
type HorizontalBarChart struct {
	widget.BaseWidget

	Title          string
	MaxWidth       float32
	BarHeight      float32
	LabelWidth     float32
	ShowPercent    bool
	ValueFormatter ValueFormatter

	container     *fyne.Container
	titleLabel    *widget.Label
	rowsContainer *fyne.Container
}

// ScatterPoint represents a single (X, Y) coordinate in a ScatterChart.
type ScatterPoint struct {
	X     float64
	Y     float64
	Label string      // Optional point label displayed above the marker
	Color color.Color // Optional; auto-assigned if nil
}

// ScatterChart renders an (X, Y) scatter plot as a native Fyne widget.
type ScatterChart struct {
	widget.BaseWidget

	Title              string
	Width              float32
	XLabel             string
	YLabel             string
	Height             float32
	PointSize          float32
	Padding            float32
	ShowPointLabels    bool
	ShowConnectingLine bool // When true, connects points with line segments
	LineColor          color.Color
	XFormatter         ValueFormatter
	YFormatter         ValueFormatter

	container  *fyne.Container
	titleLabel *widget.Label
	content    *fyne.Container
}

type AreaChart struct {
	widget.BaseWidget

	Title          string
	XLabel         string // Optional title centered below the X-axis
	YLabel         string // Optional title placed above the Y-axis
	Width          float32
	Height         float32
	LineColor      color.Color // Optional default color for single-series plots
	FillAlpha      uint8       // Opacity (0–255) of the shaded area fill; defaults to 75
	PointSize      float32
	Padding        float32
	ShowPoints     bool
	ShowValues     bool
	ValueFormatter ValueFormatter

	container  *fyne.Container
	titleLabel *widget.Label
	content    *fyne.Container
}
