package mobile_test

import (
	"encoding/json"
	"github.com/akapril/tailnative/mobile"
	"testing"
)

// Decode the host's JSON field names independently of the encoder so a
// missing overlay hint cannot silently break pointer interception on Android.
func TestMobileOverlayLifecycle(t *testing.T) {
	type wire struct {
		Kind       string `json:"ov"`
		X, Y, W, H float64
		ID         uint32
		Disabled   bool              `json:"dis"`
		Events     map[string]string `json:"ev"`
		Children   []wire            `json:"ch"`
	}
	const content = `<div><button key="open" id="open" class="h-10" on:contextmenu="actions" on:click="open" value="one">Title</button>`
	const panel = `<div overlay="menu" anchor="open" class="w-44 h-24"><button value="first" on:click="select">Pick</button></div>`
	const dialog = `<div overlay="dialog" class="w-96 h-36"><button on:click="dismiss">Dismiss</button></div>`
	var s mobile.Session
	data, err := s.RenderFull(content+panel+"</div>", 360, 580, false)
	var root wire
	if err != nil || json.Unmarshal([]byte(data), &root) != nil || len(root.Children) != 2 {
		t.Fatal(err, data)
	}
	b, m := root.Children[0], root.Children[1]
	if b.Events["contextmenu"] != "actions" || b.Events["click"] != "open" || b.Disabled || m.Kind != "menu" || m.Y != 48 || m.Children[0].Events["click"] != "select" {
		t.Fatal(data)
	}
	var ops []struct {
		Op   string
		ID   uint32
		Node wire `json:"n"`
	}
	for _, opening := range []bool{true, false} {
		src := content
		if opening {
			src += dialog
		}
		ops = nil // Omitted fields in each wire frame start from zero.
		data, err = s.RenderPatch(src+"</div>", 360, 580, false)
		if err != nil || json.Unmarshal([]byte(data), &ops) != nil {
			t.Fatal(err, data)
		}
		var updated, created, removed bool
		for _, op := range ops {
			if op.Op == "u" && op.ID == b.ID && op.Node.Disabled == opening {
				updated = true
			}
			if op.Op == "c" && op.Node.Kind == "dialog" && op.Node.W == 344 && op.Node.X == 8 && len(op.Node.Children) == 1 && !op.Node.Children[0].Disabled {
				created = true
			}
			if op.Op == "r" {
				removed = true
			}
		}
		if !updated || created != opening || !removed {
			t.Fatal("wrong background or create/remove", data)
		}
	}
}
