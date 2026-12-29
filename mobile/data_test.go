package mobile_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/form"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/widgets"
)

func TestTableAndFormMobileTree(t *testing.T) {
	key := func(s string) string { return s }
	table, err := datatable.New([]datatable.Column[string]{
		{Key: "sku", Title: "SKU", Text: key, Compare: strings.Compare},
	}, key, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := table.SetRows([]string{"B", "A&1"}); err != nil {
		t.Fatal(err)
	}
	draft := form.New(form.Schema{"qty": {form.IntRange(1, 9, "Use 1–9")}}, nil)
	view := struct {
		Table      datatable.View
		Qty, Error string
	}{Table: table.View()}
	app := tn.New("Stock", 390, 760).TemplateCompiler(widgets.All().Compile)
	app.On("sort", func(e tn.Event) { table.Sort(e.Value); view.Table = table.View() })
	app.On("edit", func(e tn.Event) {
		draft.Set("qty", e.Value)
		view.Qty, view.Error = draft.Value("qty"), draft.Error("qty")
	})
	h, err := app.Headless(`<div>
      <ui-data-table id="stock" on:sort="sort" on:toggle="select" on:open="open" on:all="all" on:prev="prev" on:next="next" />
      <ui-form-field label="Qty" error="{{.Error}}" error-id="feedback">
        <input id="qty" on:change="edit" value="{{.Qty}}" />
      </ui-form-field>
    </div>`, &view, true)
	if err != nil {
		t.Fatal(err)
	}

	var rec tn.Reconciler
	openButtons := func() []mobile.RenderNode {
		_, tree := rec.Reconcile(h.Root())
		var buttons []mobile.RenderNode
		var walk func(mobile.RenderNode)
		walk = func(n mobile.RenderNode) {
			if n.Events["click"] == "open" {
				buttons = append(buttons, n)
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(mobile.ConvertReconciled(tree))
		return buttons
	}
	before := openButtons()
	if len(before) != 2 || before[0].Value != "B" || before[1].Value != "A&1" || before[0].ID == 0 || before[1].ID == 0 || before[0].ID == before[1].ID {
		t.Fatal("missing row IDs or open bindings")
	}
	if err := h.Send("stock-sort-sku", "click", tn.Event{}); err != nil {
		t.Fatal(err)
	}
	after := openButtons()
	if len(after) != 2 || after[0].ID != before[1].ID || after[0].Value != "A&1" || after[1].ID != before[0].ID || after[1].Value != "B" {
		t.Fatal("sort lost native button identity or row values")
	}
	if err := h.Send("qty", "change", tn.Event{Value: "0"}); err != nil {
		t.Fatal(err)
	}
	input := mobile.ConvertTree(h.Find("qty"))
	message := mobile.ConvertTree(h.Find("feedback"))
	if input.Value != "0" || input.Events["change"] != "edit" || message.Text != "Use 1–9" || message.H <= 0 {
		t.Fatal("missing draft, edit binding, or visible validation message")
	}
}
