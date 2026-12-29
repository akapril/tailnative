package widgets_test

import (
	"strings"
	"testing"
	"time"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/datepicker"
	"github.com/akapril/tailnative/widgets"
)

const dateControl = `<ui-date-picker id="due" data=".Due" placeholder="选择日期" today-label="今天" clear-label="清除"
  disabled="{{.Locked}}" on:toggle="toggle" on:prev="previous" on:next="next" on:select="select" on:today="today" on:clear="clear"/>`

func TestDatePickerInteractive(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p, err := datepicker.New(datepicker.Config{Today: "2024-01-31", Min: "2023-01-01", Max: "2025-02-28", Disabled: []string{"2024-02-27"}, FirstDay: time.Monday})
		if err != nil {
			t.Fatal(err)
		}
		data := struct {
			Due    datepicker.View
			Locked bool
		}{Due: p.View()}
		lib := component.Library{widgets.DatePicker()}
		app := tn.New("Calendar", 320, 540).TemplateCompiler(lib.Compile)
		sync := func() { data.Due = p.View() }
		app.On("toggle", func(tn.Event) { p.Toggle(); sync() })
		app.On("select", func(e tn.Event) {
			if !p.Select(e.Value) {
				t.Fatal("bad value", e)
			}
			sync()
		})
		app.On("today", func(tn.Event) { p.Today(); sync() })
		app.On("clear", func(tn.Event) { p.Clear(); sync() })
		step := func(e tn.Event, sign int) {
			switch e.Value {
			case "1":
				p.Move(sign)
			case "12":
				p.Move(12 * sign)
			default:
				t.Fatal("bad month step", e)
			}
			sync()
		}
		app.On("next", func(e tn.Event) { step(e, 1) })
		app.On("previous", func(e tn.Event) { step(e, -1) })
		h, err := app.Headless(`<div class="p-3 gap-1"><div class="flex-col">`+dateControl+`</div><input id="next"/></div>`, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		click := func(id string) {
			t.Helper()
			if err := h.Send(id, "click", tn.Event{}); err != nil {
				t.Fatal(err)
			}
		}
		find := func(id string) *tn.Node {
			t.Helper()
			n := h.Find(id)
			if n == nil {
				t.Fatalf("missing enabled %q", id)
			}
			return n
		}
		if n := find("due"); !strings.Contains(n.Text, "选择日期") || n.H != 40 || h.Find("due-panel") != nil {
			t.Fatal("empty field")
		}
		y := find("next").Y
		click("due")
		panel := find("due-panel")
		if panel.H > 350 || panel.X < 8 || panel.X+panel.W > 312 || panel.Y < 52 || panel.Anchor != "due" || find("next").Y != y {
			t.Fatalf("calendar not anchored or displaced form: %+v", panel)
		}
		if find("due-today").Text != "今天" || find("due-clear").Text != "清除" {
			t.Fatal("translations missing")
		}
		click("due-next")
		if find("due-title").Text != "February 2024" || h.Find("due-day-2024-02-27") != nil {
			t.Fatal("month or disabled date")
		}
		a, b, c := find("due-day-2024-02-01"), find("due-day-2024-02-02"), find("due-day-2024-02-08")
		if a.X >= b.X || a.Y != b.Y || a.X != c.X || c.Y <= a.Y || a.W < 30 {
			t.Fatal("expected a seven-column calendar")
		}
		click("due-next-year")
		if find("due-title").Text != "February 2025" || h.Find("due-next") != nil || h.Find("due-next-year") != nil {
			t.Fatal("year step or upper bound")
		}
		click("due-prev-year")
		click("due-day-2024-02-29")
		if !strings.Contains(find("due").Text, "2024-02-29") || h.Find("due-panel") != nil {
			t.Fatal("selection not applied")
		}
		click("due")
		click("due-prev")
		click("due-close")
		if p.Value() != "2024-02-29" || p.IsOpen() {
			t.Fatal("dismissal")
		}
		click("due")
		click("due-today")
		if p.Value() != "2024-01-31" {
			t.Fatal("today")
		}
		click("due")
		click("due-clear")
		if p.Value() != "" || p.IsOpen() {
			t.Fatal("clear")
		}
		click("due")
		data.Locked = true
		if err := h.Render(); err != nil {
			t.Fatal(err)
		}
		if h.Find("due") != nil || h.Find("due-panel") != nil || h.Find("due-today") != nil {
			t.Fatal("locked field leaked controls")
		}
	}
}
