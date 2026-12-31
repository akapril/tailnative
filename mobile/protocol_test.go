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

func TestSessionIncrementalPatch(t *testing.T) {
	var sess Session
	tpl1 := `<div class="flex flex-col gap-2 p-4"><span>0 calls</span><progress class="h-2" progress="0" /></div>`
	fullRaw, err := sess.RenderFull(tpl1, 400, 300, false)
	if err != nil {
		t.Fatal(err)
	}
	var root RenderNode
	if err := json.Unmarshal([]byte(fullRaw), &root); err != nil {
		t.Fatalf("expected full tree JSON object: %v\n%s", err, fullRaw)
	}
	if root.ID == 0 || len(root.Children) != 2 || root.Children[0].ID == 0 {
		t.Fatalf("expected assigned IDs on full tree: %+v", root)
	}

	// No-op update returns empty string.
	noop, err := sess.RenderPatch(tpl1, 400, 300, false)
	if err != nil || noop != "" {
		t.Fatalf("expected empty noop patch, got %q err=%v", noop, err)
	}

	// Update text + progress: expect only 2 "u" patch ops.
	tpl2 := `<div class="flex flex-col gap-2 p-4"><span>1 calls</span><progress class="h-2" progress="20" /></div>`
	patchRaw, err := sess.RenderPatch(tpl2, 400, 300, false)
	if err != nil {
		t.Fatal(err)
	}
	var ops []PatchOp
	if err := json.Unmarshal([]byte(patchRaw), &ops); err != nil {
		t.Fatalf("expected patch array JSON: %v\n%s", err, patchRaw)
	}
	if len(ops) != 2 {
		t.Fatalf("expected 2 patch ops, got %d: %s", len(ops), patchRaw)
	}
	if ops[0].Op != "u" || ops[0].ID != root.Children[0].ID || ops[0].Node.Text != "1 calls" {
		t.Fatalf("unexpected op[0]: %+v", ops[0])
	}
	if ops[1].Op != "u" || ops[1].ID != root.Children[1].ID || ops[1].Node.Progress != 20 {
		t.Fatalf("unexpected op[1]: %+v", ops[1])
	}
}

func TestSessionKeepsLastPublishedTree(t *testing.T) {
	const before = `<div><span key="label">Before</span></div>`
	const after = `<div><span key="label">After</span><input key="editor"/></div>`
	const invalid = `<div><input key="editor"/><progress progress="NaN"/></div>`
	for _, tt := range []struct {
		name, src string
		full      bool
	}{
		{"full parse", `<button`, true}, {"full empty", "", true},
		{"full marshal", invalid, true}, {"patch marshal", invalid, false},
		{"root replacement", `<progress progress="NaN"/>`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got, want Session
			for _, s := range []*Session{&got, &want} {
				if _, err := s.RenderFull(before, 300, 200, false); err != nil {
					t.Fatal(err)
				}
			}
			render := got.RenderPatch
			if tt.full {
				render = got.RenderFull
			}
			if bad, err := render(tt.src, 300, 200, false); err == nil || bad != "" {
				t.Fatal("accepted invalid frame", bad)
			}
			expected, err := want.RenderPatch(after, 300, 200, false)
			if err != nil {
				t.Fatal(err)
			}
			actual, err := got.RenderPatch(after, 300, 200, false)
			if err != nil || actual != expected {
				t.Fatalf("after failure got %q, want %q, err=%v", actual, expected, err)
			}
		})
	}
}

func TestWireSiblingIndices(t *testing.T) {
	// A rotation to the front must preserve index zero through the compact
	// JSON encoding. A later insert is indexed after the preceding move.
	var s Session
	raw, err := s.RenderFull(`<div><span key="a">A</span><span key="b">B</span><span key="c">C</span></div>`, 320, 200, false)
	if err != nil {
		t.Fatal(err)
	}
	var first RenderNode
	if err := json.Unmarshal([]byte(raw), &first); err != nil {
		t.Fatal(err)
	}
	raw, err = s.RenderPatch(`<div><span key="c">C</span><span key="d">D</span><span key="a">A</span><span key="b">B</span></div>`, 320, 200, false)
	if err != nil {
		t.Fatal(err)
	}
	var ops []PatchOp
	if err := json.Unmarshal([]byte(raw), &ops); err != nil {
		t.Fatal(err)
	}
	var changes []PatchOp
	for _, op := range ops {
		if op.Op != "u" {
			changes = append(changes, op)
		}
	}
	if len(changes) != 2 || changes[0].Op != "m" || changes[0].ID != first.Children[2].ID || changes[0].Index != 0 ||
		changes[1].Op != "c" || changes[1].Index != 1 || changes[1].Node == nil || changes[1].Node.Text != "D" {
		t.Fatal(raw)
	}
}

func TestScrollRecordKeys(t *testing.T) {
	var s Session
	full, err := s.RenderFull(`<div class="overflow-y-auto"><span key="中文">A</span></div>`, 200, 120, false)
	var root RenderNode
	if err != nil || json.Unmarshal([]byte(full), &root) != nil || len(root.Children) != 1 || root.Children[0].Key != "中文" {
		t.Fatalf("%s: %v", full, err)
	}
	patch, err := s.RenderPatch(`<div class="overflow-y-auto"><span key="new">N</span><span key="中文">B</span></div>`, 200, 120, false)
	var ops []PatchOp
	if err != nil || json.Unmarshal([]byte(patch), &ops) != nil {
		t.Fatalf("%s: %v", patch, err)
	}
	seen := map[string]string{}
	for _, op := range ops {
		if op.Node != nil {
			seen[op.Node.Key] = op.Node.Text
		}
	}
	if seen["new"] != "N" || seen["中文"] != "B" {
		t.Fatal(patch)
	}
}
