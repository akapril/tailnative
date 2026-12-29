package widgets_test

import (
	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/overlay"
	"github.com/akapril/tailnative/widgets"
	"testing"
)

func TestOverlayWidgets(t *testing.T) {
	const tpl = `<div><button id="open" value="r&amp;d" on:contextmenu="show">Open</button>
 {{if .Popover}}<ui-popover id="card" title="Options" anchor="{{.Anchor}}" on:close="dismiss"><button id="action" on:click="prompt">Archive</button></ui-popover>{{end}}
 {{if .Dialog}}<ui-dialog id="ask" title="Archive?" on:cancel="dismiss" on:confirm="confirm"><span id="extra">Details</span></ui-dialog>{{end}}
 {{if .Menu}}<ui-context-menu id="menu" title="Actions" items=".Items" anchor="{{.Anchor}}" on:select="choose" on:close="dismiss"/>{{end}}
 {{if .Toast}}<ui-toast id="tip" message="{{.Toast}}" on:close="clear"><button id="undo" on:click="undo">Undo</button></ui-toast>{{end}}
 </div>`
	for _, dark := range []bool{false, true} {
		var s overlay.State
		a := tn.New("Overlays", 360, 500).TemplateCompiler(widgets.All().Compile)
		a.On("show", func(e tn.Event) {
			if e.Value != "r&d" {
				t.Error("wrong trigger")
			}
			if err := s.OpenMenu("open", []overlay.Item{{ID: "item", Label: "A & <B>"}, {ID: "lock", Label: "Locked", Disabled: true}}); err != nil {
				t.Fatal(err)
			}
		})
		a.On("choose", func(e tn.Event) {
			if s.Choose(e.Value) {
				s.OpenPopover("open")
			}
		})
		a.On("prompt", func(tn.Event) { s.OpenDialog() })
		a.On("confirm", func(tn.Event) { s.Dismiss(); s.Notify("Done & saved", 0, nil) })
		a.On("dismiss", func(tn.Event) { s.Dismiss() })
		a.On("clear", func(tn.Event) { s.ClearToast() })
		h, err := a.Headless(tpl, &s, dark)
		if err != nil {
			t.Fatal(err)
		}
		send := func(id, event string) {
			t.Helper()
			if err := h.Send(id, event, tn.Event{}); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < 2; i++ {
			send("open", "contextmenu")
			if h.Find("menu-item-lock") != nil || h.Find("menu-item-item") == nil || h.Find("menu-item-item").Text != "A & <B>" || h.Find("menu").Anchor != "open" {
				t.Fatal("menu lost binding")
			}
			send("menu-item-item", "click")
			if h.Find("card") == nil || h.Find("card").Y < 30 || h.Find("card-close") == nil {
				t.Fatal("popover position or close")
			}
			send("action", "click")
			if h.Find("extra") == nil || h.Find("open") != nil || h.Find("ask").W > 344 {
				t.Fatal("modal")
			}
			if i == 0 {
				send("ask-cancel", "click")
			} else {
				send("ask-confirm", "click")
			}
		}
		if h.Find("undo") == nil || h.Find("tip-message").Text != "Done & saved" {
			t.Fatal("toast content")
		}
		send("tip-close", "click")
		if h.Find("tip") != nil {
			t.Fatal("toast remains")
		}
	}
}
