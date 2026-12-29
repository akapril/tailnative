package tailnative

import "testing"

func TestStageLayout(t *testing.T) {
	root, err := ParseHTML(`<div class="p-3"><div type="stage" class="w-[400px] h-[210px]">
<canvas id="links"/><button x="60" y="70" class="w-20 h-8">Open</button>
<div x="300" y="180" class="w-32 h-12"><button class="w-full h-6">B</button></div>
<div x="12" y="40" class="hidden w-24 h-12"></div>
</div></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 480, 300)
	stage := root.Children[0]
	bg, a, b := stage.Children[0], stage.Children[1], stage.Children[2]
	if bg.X != 0 || bg.Y != 0 || bg.W != 400 || bg.H != 210 || a.X != 60 || a.Y != 70 || a.W != 80 || a.H != 32 ||
		b.X != 300 || b.Y != 180 || b.W != 100 || b.H != 30 || b.Children[0].W != 100 || stage.Children[3].W != 0 {
		t.Fatalf("stage bounds: %v %v, %v %v, %v %v", bg.W, bg.H, a.X, a.Y, b.W, b.H)
	}
	Layout(root, 480, 300)
	if a.X != 60 || a.Y != 70 {
		t.Fatal("position drift")
	}
}

func TestStageInvalidCoordinates(t *testing.T) {
	for _, bad := range []string{"-1", "NaN", "3.5", "1e8", "8193"} {
		if _, err := ParseHTML(`<div type="stage"><button x="`+bad+`"/></div>`, false); err == nil {
			t.Error("accepted", bad)
		}
	}
	if _, err := ParseHTML(`<div><span x="legacy"/></div>`, false); err != nil {
		t.Fatal(err)
	}
}

func TestStageBackLayer(t *testing.T) {
	for _, bad := range []string{`<div type="stage"><button/><canvas/></div>`, `<div type="stage"><canvas/><canvas/></div>`} {
		if _, err := ParseHTML(bad, false); err == nil {
			t.Error("accepted invalid backdrop", bad)
		}
	}
	var r Reconciler
	render := func(kind, back string) *ReconciledNode {
		t.Helper()
		n, err := ParseHTML(`<div><div key="wrap" type="`+kind+`">`+back+`<button key="b">Select</button></div></div>`, false)
		if err != nil {
			t.Fatal(err)
		}
		_, root := r.Reconcile(n)
		return root.Children[0]
	}
	plain := render("", "")
	empty := render("stage", "")
	first := render("stage", `<canvas key="bg"/>`)
	value := render("stage", `<canvas key="bg" value="C1 3 4"/>`)
	hidden := render("stage", `<canvas key="bg" class="hidden"/>`)
	shown := render("stage", `<canvas key="bg"/>`)
	changed := render("stage", `<canvas key="new"/>`)
	if plain.ID == empty.ID || empty.ID == first.ID || first.ID != value.ID || first.Children[0].ID != value.Children[0].ID || value.ID == hidden.ID || hidden.ID == shown.ID || shown.ID == changed.ID {
		t.Fatal("invalid stage reuse")
	}
}
