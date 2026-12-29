package mobile_test

import (
	"encoding/json"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/sortablelist"
	"github.com/akapril/tailnative/widgets"
)

func TestMobileDragDrop(t *testing.T) {
	const ui = `<div id="root" class="p-4 gap-3">
	  <div class="h-14 flex-row gap-2 items-center">
	    <ui-drag-handle id="source" value="A&amp;B" on:drop="send" on:dragover="preview"/>
	    <ui-drop-target id="dest" class="flex-1 h-full" value="新建" on:drop="send">
	      <button id="open" class="h-10" on:click="open">Open</button>
	    </ui-drop-target>
	  </div>
	  <ui-sortable-list id="queue" on:select="select" on:up="up" on:down="down" on:drop="order" on:dragover="highlight"/>
	</div>`
	lib := component.Library{widgets.DragHandle(), widgets.DropTarget(), widgets.SortableList()}
	for _, dark := range []bool{false, true} {
		list, err := sortablelist.New([]sortablelist.Item{
			{ID: "a&b", Label: "A <B>"}, {ID: "c", Label: "C"}, {ID: "d", Label: "D"}, {ID: "off", Label: "Locked", Disabled: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		data := struct{ List sortablelist.View }{list.View()}
		app := tn.New("Queue", 360, 740).TemplateCompiler(lib.Compile)
		var sent string
		app.On("send", func(e tn.Event) { sent = e.Value })
		app.On("order", func(e tn.Event) {
			if !list.Drop(e.Value) {
				t.Error("rejected row move", e.Value)
			}
			data.List = list.View()
		})
		h, err := app.Headless(ui, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		frame := mobileFrames(t, h)
		first := frame()
		// Exercise the compact wire keys used by TailNativeView as well as
		// the full RenderNode values returned by the shared test helper.
		wire, err := json.Marshal(first["source"])
		if err != nil {
			t.Fatal(err)
		}
		var src struct {
			Type   string            `json:"ty"`
			Value  string            `json:"v"`
			Events map[string]string `json:"ev"`
		}
		if err := json.Unmarshal(wire, &src); err != nil {
			t.Fatal(err)
		}
		dest := first["dest"]
		if src.Type != "drag-source" || src.Value != "A&B" || src.Events["drop"] != "send" || src.Events["dragover"] != "preview" ||
			dest.Type != "drop-target" || dest.Value != "新建" || dest.Events["drop"] != "send" || first["open"].Events["click"] != "open" {
			t.Fatal("lost drop metadata", string(wire), dest)
		}
		if err := h.Drop("source", "dest"); err != nil || sent != "A&B\n新建" {
			t.Fatal("standalone drop", sent, err)
		}
		if err := h.Drop("source", "queue-row-c"); err == nil {
			t.Fatal("cross-handler drop")
		}
		for _, id := range []string{"queue-row-off", "queue-drag-off", "queue-select-off", "queue-down-d", "queue-up-a&b"} {
			if !first[id].Disabled {
				t.Fatal("missing disabled flag", id)
			}
		}
		if err := h.Drop("queue-drag-c", "queue-row-off"); err == nil {
			t.Fatal("accepted disabled target")
		}
		if err := h.Drop("queue-drag-off", "queue-row-c"); err == nil {
			t.Fatal("accepted disabled source")
		}
		checkMobileRows(t, first)
		grip, target := first["queue-drag-a&b"], first["queue-row-d"]
		if grip.Events["dragover"] != "highlight" || grip.Events["drop"] != "order" || target.Events["drop"] != "order" ||
			grip.Type != "drag-source" || target.Type != "drop-target" || first["queue-select-a&b"].Text != "A <B>" {
			t.Fatal("row bindings", grip, target)
		}
		if !list.Hover(grip.Value + "\n" + target.Value) {
			t.Fatal("hover")
		}
		data.List = list.View()
		over := frame()
		if over["queue-row-d"].Bg == target.Bg || over["queue-row-d"].Y != target.Y || over["queue-drag-a&b"].ID != grip.ID {
			t.Fatal("hover should highlight in place", dark)
		}
		if err := h.Drop("queue-drag-a&b", "queue-row-d"); err != nil {
			t.Fatal(err)
		}
		last := frame()
		checkMobileRows(t, last)
		for _, id := range []string{"queue-row-a&b", "queue-row-c", "queue-row-d", "queue-drag-a&b", "queue-select-c", "queue-down-d", "queue-row-off"} {
			if first[id].ID == 0 || first[id].ID != last[id].ID {
				t.Fatal("lost stable row identity", id)
			}
		}
		if last["queue-row-a&b"].Y != target.Y || last["queue-row-c"].Y != first["queue-row-a&b"].Y ||
			last["queue-row-d"].Bg != target.Bg || !last["queue-down-a&b"].Disabled || last["queue-down-d"].Disabled {
			t.Fatal("position, hover or arrow state failed to follow reorder")
		}
	}
}

func checkMobileRows(t *testing.T, nodes map[string]mobile.RenderNode) {
	t.Helper()
	root, queue := nodes["root"], nodes["queue"]
	if root.W != 360 || root.H != 740 || queue.X+queue.W > root.W || queue.Y+queue.H > root.H || len(queue.Children) != 4 {
		t.Fatal("list outside viewport")
	}
	for _, row := range queue.Children {
		if row.Y+row.H > queue.H {
			t.Fatal("row outside list", row.ID)
		}
		for _, child := range row.Children {
			if child.X < 0 || child.Y < 0 || child.X+child.W > row.W || child.Y+child.H > row.H {
				t.Fatal("control outside row", child.ID)
			}
		}
	}
}
