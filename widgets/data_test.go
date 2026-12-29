package widgets_test

import (
	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/widgets"
	"testing"
)

func TestFormFieldKeepsControlWhenErrorChanges(t *testing.T) {
	data := struct{ Error string }{}
	app := tn.New("form", 320, 120).TemplateCompiler(widgets.All().Compile)
	h, err := app.Headless(`<ui-form-field label="Name" error="{{.Error}}" error-id="e"><input id="name" class="h-9"/></ui-form-field>`, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	input := h.Find("name")
	if input == nil {
		t.Fatal("input missing")
	}
	data.Error = `<button id="oops"/> & invalid`
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if n := h.Find("name"); n == nil || n.Y != input.Y || n.H != input.H || h.Find("e") == nil || h.Find("e").Text != data.Error || h.Find("oops") != nil {
		t.Fatal("field moved or error not rendered as text")
	}
}

func TestDataTableEmpty(t *testing.T) {
	app := tn.New("empty", 480, 360).TemplateCompiler(widgets.All().Compile)
	data := struct{ Table struct{ Page, Pages int } }{}
	data.Table.Page, data.Table.Pages = 1, 1
	h, err := app.Headless(`<ui-data-table id="t" empty-label="No records" on:sort="sort" on:open="open" on:toggle="toggle" on:all="all" on:prev="prev" on:next="next"><span id="note">Info</span></ui-data-table>`, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	if n := h.Find("t-empty"); n == nil || n.Text != "No records" || h.Find("note") == nil || h.Find("t-all") != nil || h.Find("t-prev") != nil || h.Find("t-next") != nil {
		t.Fatal("empty state lost its actions or enabled invalid controls")
	}
}

func TestTableAndFieldFactoriesIsolateOverrides(t *testing.T) {
	table, field := widgets.DataTable(), widgets.FormField()
	table.Defaults["open-label"] = "Edit"
	field.Defaults["error-class"] = "hidden"
	if widgets.DataTable().Defaults["open-label"] == "Edit" || widgets.FormField().Defaults["error-class"] == "hidden" {
		t.Fatal("customizing one screen changed the next")
	}
}
