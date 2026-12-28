package mobile

import (
	"encoding/json"
	"testing"
)

func TestMarshalTreeAndroidARGB(t *testing.T) {
	src := `<div class="flex flex-col gap-2 p-4 bg-white dark:bg-slate-900">
		<span class="text-sm font-bold text-slate-900 dark:text-white">Hi</span>
		<button class="bg-blue-600 text-white rounded-md" on:click="go">Go</button>
		<span class="hidden">skip</span>
	</div>`
	raw, err := MarshalTree(src, 411, 800, true)
	if err != nil {
		t.Fatal(err)
	}
	var root RenderNode
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, raw)
	}
	if root.W != 411 || root.H != 800 || root.Tag != "div" {
		t.Fatalf("unexpected root: %+v", root)
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected hidden child to be skipped, got %d kids", len(root.Children))
	}
	if root.Children[1].Events["click"] != "go" {
		t.Fatalf("expected click event, got %+v", root.Children[1].Events)
	}
	if root.Children[1].Color != 0xFFFFFFFF {
		t.Fatalf("expected white ARGB 0xffffffff, got %#x", root.Children[1].Color)
	}
	if root.PadBottom != 16 {
		t.Fatalf("expected PadBottom=16 from p-4, got %g", root.PadBottom)
	}
}

func TestMarshalTreeImageSrc(t *testing.T) {
	src := `<div class="p-2"><img src="/data/local/tmp/sample.png" class="w-24 h-24" /></div>`
	raw, err := MarshalTree(src, 320, 200, false)
	if err != nil {
		t.Fatal(err)
	}
	var root RenderNode
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(root.Children) != 1 || root.Children[0].Src != "/data/local/tmp/sample.png" {
		t.Fatalf("expected img src to serialize, got %+v", root.Children)
	}
}
