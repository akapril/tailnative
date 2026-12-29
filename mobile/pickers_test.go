package mobile_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/choice"
	"github.com/akapril/tailnative/datepicker"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/widgets"
)

// Exercise the tree that mobile.Session serializes. A nested picker needs to
// stay above its own dialog without moving or replacing the other form fields.
func TestMobilePickerBindings(t *testing.T) {
	const page = `<div><button id="background">Outside</button>
	<ui-dialog id="form" title="Plan" on:cancel="cancel" on:confirm="save">
	  <div class="gap-2">
	    <ui-date-picker id="date" on:toggle="calendar" on:prev="prev" on:next="next" on:select="day" on:today="today" on:clear="clear"/>
	    <ui-combo-box id="room" on:action="room" on:query="findRoom" on:select="setRoom" on:up="up" on:down="down" on:submit="accept" on:escape="escape"/>
	    <ui-auto-complete id="city" on:action="city" on:query="findCity" on:select="setCity" on:up="up" on:down="down" on:submit="accept" on:escape="escape"/>
	    <ui-multi-select id="staff" on:action="staff" on:query="findStaff" on:select="setStaff" on:up="up" on:down="down" on:submit="accept" on:escape="escape"/>
	  </div>
	</ui-dialog></div>`
	date, err := datepicker.New(datepicker.Config{Today: "2028-02-29", Disabled: []string{"2028-02-28"}})
	if err != nil {
		t.Fatal(err)
	}
	model := func(mode choice.Mode) *choice.Model {
		m, err := choice.New(mode, []choice.Option{
			{ID: "lock", Label: "North", Disabled: true}, {ID: "a", Label: "First"},
			{ID: "b", Label: "Second"}, {ID: "c&d", Label: "三号厅"},
		}, 2, 1)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	room, city, staff := model(choice.ComboBox), model(choice.AutoComplete), model(choice.MultiSelect)
	var data struct {
		Date               datepicker.View
		Combo, Auto, Multi choice.View
	}
	h, err := tn.New("Plan", 360, 740).TemplateCompiler(widgets.All().Compile).Headless(page, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	var rec tn.Reconciler
	var fields map[string]mobile.RenderNode
	frame := func(panel string) map[string]mobile.RenderNode {
		t.Helper()
		data.Date, data.Combo, data.Auto, data.Multi = date.View(), room.View(), city.View(), staff.View()
		if err := h.Render(); err != nil {
			t.Fatal(err)
		}
		_, root := rec.Reconcile(h.Root())
		wire := mobile.ConvertReconciled(root)
		// String IDs belong to the template. Associate them with numeric wire
		// IDs by walking both trees in the order received by the native host.
		nodes := map[string]mobile.RenderNode{}
		var visit func(*tn.ReconciledNode, mobile.RenderNode)
		visit = func(r *tn.ReconciledNode, n mobile.RenderNode) {
			if r.ID != n.ID || n.ID == 0 || len(r.Children) != len(n.Children) {
				t.Fatalf("bad conversion for %q", r.Node.ID)
			}
			if r.Node.ID != "" {
				nodes[r.Node.ID] = n
			}
			for i, c := range n.Children {
				visit(r.Children[i], c)
			}
		}
		visit(root, wire)
		if !nodes["background"].Disabled || len(wire.Children) < 2 || wire.Children[1].Overlay != "dialog" {
			t.Fatal("dialog lost background lock or stacking order")
		}
		if panel != "" {
			n := nodes[panel+"-panel"]
			if len(wire.Children) != 3 || wire.Children[2].ID != n.ID || n.Overlay != "popover" || n.Disabled {
				t.Fatalf("%s panel is missing, behind the dialog or disabled", panel)
			}
			if n.W <= 0 || n.H <= 0 || n.X < 0 || n.Y < 0 || n.X+n.W > 360 || n.Y+n.H > 740 {
				t.Fatalf("%s panel outside portrait viewport: %.1f, %.1f, %.1f × %.1f", panel, n.X, n.Y, n.W, n.H)
			}
		} else if len(wire.Children) != 2 {
			t.Fatal("stale portal after close")
		}
		for _, id := range []string{"date", "room", "city", "staff"} {
			n := nodes[id]
			if n.ID == 0 || n.Disabled || fields != nil && (fields[id].ID != n.ID || fields[id].Y != n.Y) {
				t.Fatalf("%s changed the %s field", panel, id)
			}
		}
		return nodes
	}
	fields = frame("")
	date.Open()
	calendar := frame("date")
	leap := calendar["date-day-2028-02-29"]
	if !calendar["date-day-2028-02-28"].Disabled || leap.Disabled || leap.Events["click"] != "day" || leap.Value != "2028-02-29" {
		t.Fatal("missing day binding or disabled state")
	}
	date.Select(leap.Value)
	if !strings.Contains(frame("")["date"].Text, "2028-02-29") {
		t.Fatal("selected day missing from field")
	}

	for _, tc := range []struct {
		m                              *choice.Model
		id, editor, query, selectEvent string
	}{
		{room, "room", "room-query", "findRoom", "setRoom"},
		{city, "city", "city", "findCity", "setCity"},
		{staff, "staff", "staff-query", "findStaff", "setStaff"},
	} {
		tc.m.Open()
		open := frame(tc.id)
		q := open[tc.editor]
		if q.ID == 0 || q.Events["change"] != tc.query || q.Events["submit"] != "accept" {
			t.Fatalf("missing %s search bindings", tc.id)
		}
		if !open[tc.id+"-opt-lock"].Disabled || open[tc.id+"-next"].Value != "next" {
			t.Fatalf("missing %s disabled state or paging controls", tc.id)
		}
		tc.m.GoTo(2)
		page2 := frame(tc.id)
		tc.m.Input("三")
		filtered := frame(tc.id)
		item := filtered[tc.id+"-opt-c&d"]
		if page2[tc.editor].ID != q.ID || filtered[tc.editor].ID != q.ID || filtered[tc.editor].Value != "三" {
			t.Fatalf("%s paging or filtering replaced the editor or lost the query", tc.id)
		}
		if item.ID != page2[tc.id+"-opt-c&d"].ID || item.Disabled || item.Events["click"] != tc.selectEvent || item.Value != "c&d" {
			t.Fatalf("%s lost a matching option or click payload", tc.id)
		}
		if !tc.m.Choose(item.Value) {
			t.Fatalf("%s did not accept the mobile click payload", tc.id)
		}
		if tc.m == staff {
			if frame(tc.id)[tc.editor].ID != q.ID {
				t.Fatal("selection replaced the multi-select editor")
			}
			staff.Input("")
			limited := frame(tc.id)
			if limited[tc.editor].ID != q.ID || !limited["staff-opt-a"].Disabled {
				t.Fatal("selection limit was not reflected in the mounted controls")
			}
			staff.Close()
		}
		final := frame("")[tc.id]
		if !strings.Contains(final.Text+final.Value, "三号厅") {
			t.Fatalf("selection lost for %s", tc.id)
		}
	}
}
