package fynecharts

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestBarChartRender(t *testing.T) {
	test.NewApp()
	bc := NewBarChart("Bar chart", 150, 30, 8)
	bc.UpdateData([]BarPoint{{Label: "A", Count: 10}, {Label: "B", Count: 25}})
	if len(bc.innerContainer.Objects) != 2 {
		t.Fatalf("expected 2 bars, got %d", len(bc.innerContainer.Objects))
	}
}

func TestLineChartRender(t *testing.T) {
	test.NewApp()
	lc := NewLineChart("Line chart", 400, 250, nil)
	lc.UpdateSeries([]LineSeries{{Name: "S1", Points: []LinePoint{{Value: 5, Label: "P1"}}}})
	if len(lc.content.Objects) == 0 {
		t.Fatal("expected rendered canvas objects")
	}
}

func TestGroupedBarChartRender(t *testing.T) {
	test.NewApp()

	bc := NewBarChart("Grouped bar chart", 200, 25, 10)
	groups := []BarGroup{
		{
			Category: "Q1",
			Bars: []BarPoint{
				{Label: "Income", Count: 100},
				{Label: "Expense", Count: 60},
			},
		},
		{
			Category: "Q2",
			Bars: []BarPoint{
				{Label: "Income", Count: 150},
				{Label: "Expense", Count: 80},
			},
		},
	}

	bc.UpdateGroupedData(groups)

	if len(bc.innerContainer.Objects) != 2 {
		t.Fatalf("expected 2 category groups, got %d", len(bc.innerContainer.Objects))
	}
}

func TestGroupedLineChartRender(t *testing.T) {
	test.NewApp()

	lc := NewLineChart("Grouped line chart", 500, 300, nil)
	series := []LineSeries{
		{
			Name: "Series A",
			Points: []LinePoint{
				{Value: 10, Label: "Jan"},
				{Value: 40, Label: "Feb"},
			},
		},
		{
			Name: "Series B",
			Points: []LinePoint{
				{Value: 25, Label: "Jan"},
				{Value: 65, Label: "Feb"},
			},
		},
	}

	lc.UpdateSeries(series)

	if len(lc.content.Objects) == 0 {
		t.Fatal("expected rendered canvas objects for grouped line chart")
	}

	if lc.MinSize().Width != 500 || lc.MinSize().Height != 300 {
		t.Fatalf("unexpected MinSize: got %v, want 500x300", lc.MinSize())
	}
}

func TestPieChartRender(t *testing.T) {
	test.NewApp()

	pc := NewPieChart("Monthly Expenses", 220)
	pc.UpdateData([]PieSlice{
		{Label: "Rent", Value: 450},
		{Label: "Food", Value: 250},
		{Label: "Transport", Value: 120},
		{Label: "Savings", Value: 180},
	})

	if pc.titleLabel.Text != "Monthly Expenses" || !pc.titleLabel.Visible() {
		t.Fatalf("expected visible title 'Monthly Expenses', got %q (visible=%v)", pc.titleLabel.Text, pc.titleLabel.Visible())
	}

	if len(pc.pieHolder.Objects) == 0 {
		t.Fatal("expected rendered pie raster, dividers, and slice labels")
	}

	if len(pc.legendBox.Objects) != 4 {
		t.Fatalf("expected 4 legend items, got %d", len(pc.legendBox.Objects))
	}
}

func TestDonutChartRender(t *testing.T) {
	test.NewApp()

	dc := NewDonutChart("Budget Ring", 220)
	dc.UpdateData([]PieSlice{
		{Label: "Rent", Value: 500},
		{Label: "Food", Value: 300},
		{Label: "Savings", Value: 200},
	})

	if dc.titleLabel.Text != "Budget Ring" || !dc.titleLabel.Visible() {
		t.Fatalf("expected visible title 'Budget Ring', got %q", dc.titleLabel.Text)
	}
	if len(dc.pieHolder.Objects) == 0 {
		t.Fatal("expected rendered donut ring objects")
	}
	if len(dc.legendBox.Objects) != 3 {
		t.Fatalf("expected 3 legend items, got %d", len(dc.legendBox.Objects))
	}
}

func TestAreaChartRender(t *testing.T) {
	test.NewApp()

	ac := NewAreaChart("Revenue Growth", 500, 300, nil)
	ac.XLabel = "Month"
	ac.YLabel = "KES"
	ac.UpdateData([]LinePoint{
		{Value: 100, Label: "Jan"},
		{Value: 250, Label: "Feb"},
		{Value: 320, Label: "Mar"},
	})

	if ac.titleLabel.Text != "Revenue Growth" || !ac.titleLabel.Visible() {
		t.Fatalf("expected visible title 'Revenue Growth', got %q", ac.titleLabel.Text)
	}
	if len(ac.content.Objects) == 0 {
		t.Fatal("expected rendered area fill, axes, and points")
	}
}
