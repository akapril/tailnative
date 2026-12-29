package mobile_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/commandpalette"
	"github.com/akapril/tailnative/widgets"
)

func TestMobileCommandPalette(t *testing.T) {
	const ui = `<div><button id="open">Commands</button>
	<ui-command-palette id="cmd" placeholder="搜索" hint-label="点按选择"
	 on:query="query" on:select="choose" on:action="action"
	 on:up="up" on:down="down" on:submit="submit" on:escape="escape"/>
	</div>`
	for _, dark := range []bool{false, true} {
		p, err := commandpalette.New([]commandpalette.Command{
			{ID: "a&b", Label: "草稿 <A>"},
			{ID: "off", Label: "Closed", Disabled: true},
			{ID: "next", Label: "Archive"},
		}, 2)
		if err != nil {
			t.Fatal(err)
		}
		data := struct{ Palette commandpalette.View }{p.View()}
		app := tn.New("Commands", 360, 740).TemplateCompiler(widgets.All().Compile)
		h, err := app.Headless(ui, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		frame := mobileFrames(t, h)
		before := frame()["open"]
		p.Open()
		data.Palette = p.View()
		open := frame()
		panel, q := open["cmd"], open["cmd-query"]
		if !open["open"].Disabled || panel.Overlay != "dialog" || panel.Disabled || panel.W != 344 || panel.X != 8 || panel.Y < 0 || panel.Y+panel.H > 740 {
			t.Fatal("modal placement")
		}
		if q.Type != "search-command" || q.Placeholder != "搜索" || q.Events["change"] != "query" || q.Events["submit"] != "submit" || !open["cmd-opt-off"].Disabled || open["cmd-close"].Value != "close" {
			t.Fatal("search, close or disabled state")
		}
		if !p.Action(open["cmd-next"].Value) {
			t.Fatal("next page")
		}
		data.Palette = p.View()
		next := frame()
		if next["cmd-opt-next"].Value != "next" || next["cmd-opt-next"].Events["click"] != "choose" || next["cmd-query"].ID != q.ID {
			t.Fatal("paging changed the editor or lost the command ID")
		}
		p.Input("草稿")
		data.Palette = p.View()
		filtered := frame()
		row := filtered["cmd-opt-a&b"]
		if filtered["cmd-query"].ID != q.ID || filtered["cmd-query"].Value != "草稿" || filtered["cmd"].Y != panel.Y || row.Text != "草稿 <A>" || !p.Choose(row.Value) {
			t.Fatal("filtering or choosing a command")
		}
		data.Palette = p.View()
		after := frame()
		if after["cmd"].ID != 0 || after["open"].Disabled || after["open"].ID != before.ID {
			t.Fatal("closing lost the trigger or left a modal")
		}
	}
}
