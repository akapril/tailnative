package widgets_test

import (
	"fmt"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/virtuallist"
	"github.com/akapril/tailnative/widgets"
)

func TestVirtualListScrollAndReconcile(t *testing.T) {
	l, _ := virtuallist.New(100000, 40, 280, 2, func(i int) string { return fmt.Sprintf("A%d", i) })
	data := struct{ List virtuallist.View[string] }{l.View()}
	const tpl = `<div><ui-virtual-list id="rows" on:scroll="scroll" empty-label="Empty">
	<button id="cell-{{.Index}}" value="{{.Data}}" on:click="open" class="h-full">{{.Data}}</button>
	</ui-virtual-list><button id="after" on:scroll="scroll">Below</button></div>`
	a := tn.New("List", 480, 500).TemplateCompiler(component.Library{widgets.VirtualList()}.Compile)
	a.On("scroll", func(e tn.Event) { l.Scroll(e.Value); data.List = l.View() })
	var opened string
	a.On("open", func(e tn.Event) { opened = e.Value })
	h, err := a.Headless(tpl, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("cell-8") == nil || h.Find("cell-9") != nil || h.Find("after").Y != 280 {
		t.Fatal("viewport")
	}
	if h.Send("after", "scroll", tn.Event{Value: "80"}) == nil {
		t.Fatal("not scrollable")
	}
	var r tn.Reconciler
	_, prev := r.Reconcile(h.Root())
	var find func(*tn.ReconciledNode, string) uint32
	find = func(n *tn.ReconciledNode, id string) uint32 {
		if n.Node.ID == id {
			return n.ID
		}
		for _, c := range n.Children {
			if got := find(c, id); got != 0 {
				return got
			}
		}
		return 0
	}
	send := func(offset string) {
		t.Helper()
		if err := h.Send("rows", "scroll", tn.Event{Value: offset}); err != nil {
			t.Fatal(err)
		}
	}
	send("120")
	_, next := r.Reconcile(h.Root())
	if find(prev, "cell-5") == 0 || find(prev, "cell-5") != find(next, "cell-5") || h.Find("cell-0") != nil {
		t.Fatal("retained row lost its native id")
	}
	send("3999720")
	if h.Find("cell-99999") == nil || h.Find("cell-5") != nil || h.Find("after").Y != 280 {
		t.Fatal("end")
	}
	if err := h.Send("cell-99999", "click", tn.Event{}); err != nil || opened != "A99999" {
		t.Fatal("click", opened, err)
	}
	s := h.Find("rows")
	last := s.Children[len(s.Children)-1]
	if last.Y+last.H != 4000000 || len(s.Children) > 13 {
		t.Fatal("scroll geometry", last.Y, last.H)
	}
	l.Reset(0)
	data.List = l.View()
	if err := h.Render(); err != nil || h.Find("rows-empty") == nil || h.Find("rows").Key == s.Key {
		t.Fatal("empty state", err)
	}
}
