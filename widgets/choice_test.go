package widgets_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/choice"
	"github.com/akapril/tailnative/widgets"
)

func TestChoiceInteractions(t *testing.T) {
	const attrs = ` id="f" data=".Field" on:action="act" on:query="input" on:select="choose" on:up="up" on:down="down" on:submit="enter" on:escape="escape" placeholder="Pick one" />`
	for mode, tag := range map[choice.Mode]string{choice.ComboBox: "ui-combo-box", choice.MultiSelect: "ui-multi-select", choice.AutoComplete: "ui-auto-complete"} {
		t.Run(tag, func(t *testing.T) {
			m, err := choice.New(mode, []choice.Option{{ID: "x", Label: "Lock", Disabled: true}, {ID: "a", Label: "A <Room>"}, {ID: "b", Label: "B & D"}, {ID: "c", Label: "公园"}}, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			data := struct{ Field choice.View }{m.View()}
			a := tn.New("Pick", 400, 580).TemplateCompiler(widgets.All().Compile)
			a.On("act", func(e tn.Event) {
				switch e.Value {
				case "toggle":
					m.Toggle()
				case "close":
					m.Close()
				case "clear":
					m.Clear()
				case "prev":
					m.GoTo(m.Page() - 1)
				case "next":
					m.GoTo(m.Page() + 1)
				default:
					t.Fatalf("unknown action %q", e.Value)
				}
			})
			a.On("input", func(e tn.Event) { m.Input(e.Value) })
			a.On("choose", func(e tn.Event) {
				if !m.Choose(e.Value) {
					t.Fatal("option not available")
				}
			})
			a.On("up", func(tn.Event) { m.Move(-1) })
			a.On("down", func(tn.Event) { m.Move(1) })
			a.On("enter", func(tn.Event) { m.Choose(m.Current()) })
			a.On("escape", func(tn.Event) { m.Close() })
			h, err := a.Headless(`<div class="p-4"><div><`+tag+attrs+`<input id="other"/></div></div>`, &data, mode == choice.MultiSelect)
			if err != nil {
				t.Fatal(err)
			}
			send := func(id, key, text string) {
				t.Helper()
				if err := h.Send(id, key, tn.Event{Value: text}); err != nil {
					t.Fatal(err)
				}
				data.Field = m.View()
				if err := h.Render(); err != nil {
					t.Fatal(err)
				}
			}
			click := func(id string) { t.Helper(); send(id, "click", "") }
			query, trigger := "f-query", "f"
			if mode == choice.AutoComplete {
				query, trigger = "f", "f-toggle"
			}
			y := h.Find("other").Y
			click(trigger)
			if n := h.Find("f-panel"); n == nil || n.Y != 64 || n.W < 250 || h.Find("other").Y != y || h.Find("f-opt-x") != nil || h.Find("f-opt-a").Value != "a" {
				t.Fatal("panel, disabled item or positions", n)
			}
			click("f-next")
			if h.Find("f-opt-b") == nil || h.Find("f-next") != nil {
				t.Fatal("second page")
			}
			click("f-prev")
			send(query, "down", "")
			if m.Current() != "b" {
				t.Fatal("navigation")
			}
			send(query, "up", "")
			send(query, "change", "D")
			send(query, "submit", "D")
			if len(m.IDs()) != 1 || m.IDs()[0] != "b" {
				t.Fatal("submit ignored")
			}
			if mode == choice.MultiSelect {
				click("f-opt-b")
				if len(m.IDs()) != 0 {
					t.Fatal("could not deselect")
				}
				click("f-close")
			}
			if m.IsOpen() {
				t.Fatal("still open")
			}
			if mode != choice.AutoComplete {
				click(trigger)
			}
			send(query, "change", "!raw")
			if h.Find("f-empty") == nil {
				t.Fatal("empty search")
			}
			send(query, "escape", "!raw")
			if mode == choice.AutoComplete && h.Find("f").Value != "!raw" {
				t.Fatal("free text reverted")
			}
			click(trigger)
			click("f-clear")
			click("f-opt-a")
			if m.View().Label != "A <Room>" {
				t.Fatal("wrong label")
			}
		})
	}
}
