package tailnative

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type goldenNode struct {
	Tag      string       `json:"t"`
	Key      string       `json:"k,omitempty"`
	Text     string       `json:"tx,omitempty"`
	X        float64      `json:"x"`
	Y        float64      `json:"y"`
	W        float64      `json:"w"`
	H        float64      `json:"h"`
	Children []goldenNode `json:"ch,omitempty"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func toGoldenNode(n *Node) goldenNode {
	g := goldenNode{
		Tag:  n.Tag,
		Key:  n.Key,
		Text: n.Text,
		X:    round1(n.X),
		Y:    round1(n.Y),
		W:    round1(n.W),
		H:    round1(n.H),
	}
	for _, c := range n.Children {
		if c != nil && !c.Style.Hidden {
			g.Children = append(g.Children, toGoldenNode(c))
		}
	}
	return g
}

type goldenPatch struct {
	Op       PatchOpKind `json:"op"`
	ID       uint32      `json:"id"`
	ParentID uint32      `json:"pid,omitempty"`
	Index    int         `json:"idx,omitempty"`
	Key      string      `json:"k,omitempty"`
	Text     string      `json:"tx,omitempty"`
}

func compareOrUpdateGolden(t *testing.T, name string, got any) {
	t.Helper()
	b, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	path := filepath.Join("testdata", "golden", name+".json")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden %s (run with UPDATE_GOLDEN=1 to create): %v", path, err)
	}
	// Normalize CRLF checkouts on Windows CI.
	wantStr := strings.ReplaceAll(string(want), "\r\n", "\n")
	if string(b) != wantStr {
		t.Fatalf("golden mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", name, string(b), wantStr)
	}
}

type mockMeasurer struct{ calls int }

func (m *mockMeasurer) MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	m.calls++
	// Deterministic CJK-aware fake metrics (CJK = 1.0*fs, ASCII = 0.5*fs).
	w := 0.0
	for _, r := range text {
		if r > 0x2e7f {
			w += fontSize
		} else {
			w += fontSize * 0.5
		}
	}
	if maxWidth > 0 && w > maxWidth {
		lines := math.Ceil(w / maxWidth)
		return TextMetrics{Width: maxWidth, Height: lines * fontSize * 1.4}
	}
	return TextMetrics{Width: w, Height: fontSize * 1.4}
}

func TestMeasureTextCacheAndCustomMeasurer(t *testing.T) {
	m := &mockMeasurer{}
	SetTextMeasurer(m)
	defer SetTextMeasurer(nil)

	m1 := MeasureText("Hello 世界", 14, 400, false, 0)
	m2 := MeasureText("Hello 世界", 14, 400, false, 0)
	if m1 != m2 {
		t.Fatalf("cached mismatch: %+v vs %+v", m1, m2)
	}
	if m.calls != 1 {
		t.Fatalf("expected 1 measurer call due to LRU cache, got %d", m.calls)
	}
	// Wrapped CJK string should grow height beyond 1 line.
	mw := MeasureText("中文混排 Hello World 测试长文本换行", 14, 400, false, 120)
	if mw.Height <= 14*1.4 {
		t.Fatalf("expected multi-line wrapped height, got %+v", mw)
	}
}

func TestGoldenLayoutsAndReconcile(t *testing.T) {
	SetTextMeasurer(nil) // deterministic built-in heuristic for cross-OS golden snapshots

	// 1. Hello card
	hello := mustLayout(t, `<div class="flex flex-col gap-3 p-4 bg-slate-50">
		<div class="flex flex-row items-center justify-between">
			<h1 class="text-lg font-bold">TailNative</h1>
			<span class="px-3 py-1 rounded-full bg-emerald-100 text-xs font-semibold">2.5 MB</span>
		</div>
		<div class="flex flex-row gap-2">
			<input class="flex-1" placeholder="Name..." />
			<button class="bg-blue-600 text-white rounded-md">Greet</button>
		</div>
	</div>`, false)
	compareOrUpdateGolden(t, "hello_card", toGoldenNode(hello))

	// 2. Grid 2-column layout
	grid := mustLayout(t, `<div class="grid grid-cols-2 gap-3 p-4">
		<div class="p-3 bg-white rounded-lg"><span>A</span></div>
		<div class="p-3 bg-white rounded-lg"><span>B</span></div>
		<div class="p-3 bg-white rounded-lg"><span>C</span></div>
		<div class="p-3 bg-white rounded-lg"><span>D</span></div>
	</div>`, false)
	compareOrUpdateGolden(t, "grid_cards", toGoldenNode(grid))

	// 3. Keyed reconcile patch sequence
	var r Reconciler
	r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-2">
		<span key="a">Alpha</span>
		<span key="b">Beta</span>
		<span key="c">Gamma</span>
	</div>`, false))
	ops, _ := r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-2">
		<span key="c">Gamma!</span>
		<span key="a">Alpha</span>
		<span key="d">Delta</span>
	</div>`, false))
	var gp []goldenPatch
	for _, op := range ops {
		p := goldenPatch{Op: op.Op, ID: op.ID, ParentID: op.ParentID, Index: op.Index}
		if op.Node != nil {
			p.Key = op.Node.Key
			p.Text = op.Node.Text
		}
		gp = append(gp, p)
	}
	compareOrUpdateGolden(t, "keyed_reconcile", gp)
}
