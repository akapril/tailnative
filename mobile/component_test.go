package mobile_test

import (
	"encoding/json"
	"testing"

	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/mobile"
)

func TestComponentMarshalTree(t *testing.T) {
	card := component.Definition{
		Name:     "ui-card",
		Template: `<div class="{{@class}}"><span>{{@title}}</span>{{@slot}}{{@slot.actions}}</div>`,
		Defaults: map[string]string{"class": "p-4 bg-white dark:bg-slate-900"},
	}
	html, err := component.Compile(`<ui-card title="A &amp; B">
		<slot name="actions"><button value="7" on:click="save">Save</button></slot>
		<input value="draft" on:change="edit" />
	</ui-card>`, card)
	if err != nil {
		t.Fatal(err)
	}

	// The wire tree must be exactly the same as hand-written native markup.
	const plain = `<div class="p-4 bg-white dark:bg-slate-900">
		<span>A &amp; B</span><input value="draft" on:change="edit" />
		<button value="7" on:click="save">Save</button>
	</div>`
	for _, dark := range []bool{false, true} {
		want, err := mobile.MarshalTree(plain, 390, 780, dark)
		if err != nil {
			t.Fatal(err)
		}
		got, err := mobile.MarshalTree(html, 390, 780, dark)
		if err != nil || got != want {
			t.Fatalf("dark=%v: %v\ngot  %s\nwant %s", dark, err, got, want)
		}
	}
}

func TestComponentSessionKeyedReorder(t *testing.T) {
	row := component.Definition{
		Name: "ui-row",
		Template: `<div key="{{@item}}" class="h-28">
			<button value="{{@item}}" on:click="{{@on:click}}">{{@title}}</button>
			{{@slot}}
		</div>`,
	}
	compile := func(rows string) string {
		t.Helper()
		html, err := component.Compile("<div>"+rows+"</div>", row)
		if err != nil {
			t.Fatal(err)
		}
		return html
	}
	const first = `<ui-row item="a" title="Open" on:click="open">
		<input key="name" value="Sam" on:change="rename" />
		<input key="city" value="Tokyo" on:change="relocate" />
	</ui-row>`
	const second = `<ui-row item="b" title="Close" on:click="close" />`
	const edited = `<ui-row item="a" title="Save" on:click="save">
		<input key="city" value="Tokyo" on:change="relocate" />
		<input key="name" value="Kai" on:change="edit" />
	</ui-row>`

	var session mobile.Session
	full, err := session.RenderFull(compile(first+second), 390, 780, false)
	if err != nil {
		t.Fatal(err)
	}
	var root mobile.RenderNode
	if err := json.Unmarshal([]byte(full), &root); err != nil || root.Tag != "div" || len(root.Children) != 2 {
		t.Fatalf("invalid full tree: %v\n%s", err, full)
	}
	a, b := root.Children[0], root.Children[1]
	if a.Tag != "div" || b.Tag != "div" || len(a.Children) != 3 || len(b.Children) != 1 {
		t.Fatalf("unexpected component wrappers: %s", full)
	}
	button, name, city := a.Children[0], a.Children[1], a.Children[2]
	tags := make(map[uint32]string)
	for _, n := range []mobile.RenderNode{root, a, b, button, name, city, b.Children[0]} {
		if n.ID == 0 || tags[n.ID] != "" {
			t.Fatalf("missing or duplicate node ID: %s", full)
		}
		tags[n.ID] = n.Tag
	}
	if b.Children[0].Tag != "button" || b.Children[0].Events["click"] != "close" ||
		button.Tag != "button" || button.Text != "Open" || button.Value != "a" || button.Events["click"] != "open" ||
		name.Tag != "input" || name.Events["change"] != "rename" || city.Tag != "input" || city.Value != "Tokyo" {
		t.Fatalf("props or slot lost: %s", full)
	}

	// Reorder both the component roots and the keyed children of the first slot.
	next := compile(second + edited)
	raw, err := session.RenderPatch(next, 390, 780, false)
	if err != nil {
		t.Fatal(err)
	}
	var ops []mobile.PatchOp
	if err := json.Unmarshal([]byte(raw), &ops); err != nil {
		t.Fatalf("expected an incremental patch: %v\n%s", err, raw)
	}
	order := map[uint32][]uint32{root.ID: {b.ID, a.ID}, a.ID: {button.ID, city.ID, name.ID}}
	moved := map[uint32]bool{}
	updates := map[uint32]*mobile.RenderNode{}
	for _, op := range ops {
		switch op.Op {
		case "m":
			ids := order[op.ParentID]
			if op.Index < 0 || op.Index >= len(ids) || ids[op.Index] != op.ID {
				t.Fatalf("move lost identity: %+v", op)
			}
			moved[op.ParentID] = true
		case "u":
			if op.Node == nil || op.Node.ID != op.ID || op.Node.Tag != tags[op.ID] {
				t.Fatalf("invalid update: %+v", op)
			}
			updates[op.ID] = op.Node
		default:
			t.Fatalf("reordering recreated a control: %s", raw)
		}
	}
	if !moved[root.ID] || !moved[a.ID] {
		t.Fatalf("missing keyed moves: %s", raw)
	}
	if n := updates[button.ID]; n == nil || n.Tag != "button" || n.Text != "Save" || n.Value != "a" || n.Events["click"] != "save" {
		t.Fatalf("button update lost props or ID: %s", raw)
	}
	if n := updates[name.ID]; n == nil || n.Tag != "input" || n.Value != "Kai" || n.Events["change"] != "edit" {
		t.Fatalf("input update lost slot event or ID: %s", raw)
	}
	// Switching to equivalent ordinary HTML must preserve every native ID.
	const plain = `<div>
		<div key="b" class="h-28"><button value="b" on:click="close">Close</button></div>
		<div key="a" class="h-28"><button value="a" on:click="save">Save</button>
			<input key="city" value="Tokyo" on:change="relocate" />
			<input key="name" value="Kai" on:change="edit" />
		</div>
	</div>`
	if raw, err := session.RenderPatch(plain, 390, 780, false); err != nil || raw != "" {
		t.Fatalf("equivalent HTML emitted %q, %v", raw, err)
	}
}
