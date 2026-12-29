package widgets_test

import (
	"strconv"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/chart"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

func TestChartSelection(t *testing.T) {
	for _, width := range []int{600, 760} {
		for _, dark := range []bool{true, false} {
			s := chart.Spec{Kind: chart.Line, Width: width, Height: 400, Selected: -1, Dark: dark,
				Labels: []string{"M", "T", "W", "Th", "F", "Sat", "<Sun>"},
				Series: []chart.Series{
					{Name: "A & B", Values: []float64{2, 3, 6, -7, 0, 4, 5}},
					{Name: "\"C\"", Values: []float64{10, 4, 11, 6, 4, 7, 2}},
				},
			}
			var data struct{ Report chart.View }
			refresh := func() {
				v, err := chart.Layout(s)
				if err != nil {
					t.Fatal(err)
				}
				data.Report = v
			}
			refresh()
			app := tn.New("Chart", float64(width), 400).TemplateCompiler(component.Library{widgets.Chart()}.Compile)
			app.On("inspect", func(e tn.Event) {
				i, err := strconv.Atoi(e.Value)
				if err != nil {
					t.Fatal(err)
				}
				if s.Selected == i {
					i = -1
				}
				s.Selected = i
				refresh()
			})
			const ui = `<div><ui-chart id="trend" data=".Report" empty-label="Pick a day" on:select="inspect"/></div>`
			h, err := app.Headless(ui, &data, dark)
			if err != nil {
				t.Fatal(err)
			}
			check := func() {
				plot := h.Find("trend-plot")
				if plot == nil || plot.Tag != "canvas" || plot.Value != data.Report.Plot || plot.H != float64(data.Report.PlotHeight) || plot.W != float64(data.Report.PlotWidth) {
					t.Fatal("plot frame", plot)
				}
				axis := h.Find("trend-axis")
				if axis.W != 72 || len(axis.Children) != 5 || h.Find("trend-legend").Children[0].Children[1].Text != "A & B" {
					t.Fatal("legend/axis")
				}
				for i := range s.Labels {
					b := h.Find("trend-point-" + strconv.Itoa(i))
					if b == nil || b.Tag != "button" || b.Value != strconv.Itoa(i) || b.X+b.W > float64(data.Report.PlotWidth) {
						t.Fatal("missing point", i, b)
					}
					box := h.Find("trend").Children[2].Children[i+1]
					delta := box.X + box.W/2 - plot.X - plot.W*(float64(i)+0.5)/float64(len(s.Labels))
					if delta > 1 || delta < -1 {
						t.Fatal("misaligned", i, delta)
					}
				}
			}
			check()
			if h.Find("trend-label") != nil || h.Find("trend-detail").Children[0].Text != "Pick a day" {
				t.Fatal("empty detail")
			}
			click := func(index int) {
				if err := h.Send("trend-point-"+strconv.Itoa(index), "click", tn.Event{}); err != nil {
					t.Fatal(err)
				}
				check()
			}
			click(0)
			if s.Selected != 0 || h.Find("trend-label").Text != "M" || h.Find("trend-point-0").Style.Bg == h.Find("trend-point-1").Style.Bg {
				t.Fatal("first selection")
			}
			prev := data.Report.Plot
			s.Kind = chart.Bar
			click(6)
			if s.Selected != 6 || h.Find("trend-label").Text != "<Sun>" || prev == data.Report.Plot {
				t.Fatal("last selection")
			}
			click(6)
			if s.Selected != -1 || h.Find("trend-label") != nil {
				t.Fatal("clear")
			}
		}
	}
}
