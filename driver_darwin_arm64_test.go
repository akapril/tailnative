//go:build darwin && !ios && arm64 && !tailnative_web

package tailnative

import "testing"

func TestCanPatchScrollLayerTransition(t *testing.T) {
	unstyled, err := ParseHTML(`<div class="overflow-y-auto"><p>a</p></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	styled, err := ParseHTML(`<div class="overflow-y-auto bg-white border rounded-xl"><p>a</p></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	b := &widgetBinding{node: unstyled, kids: []*widgetBinding{{node: unstyled.Children[0]}}}
	if canPatch(b, styled) {
		t.Fatal("expected canPatch=false when ScrollY transitions from unstyled to styled")
	}
	bStyled := &widgetBinding{node: styled, kids: []*widgetBinding{{node: styled.Children[0]}}}
	if !canPatch(bStyled, styled) {
		t.Fatal("expected canPatch=true when ScrollY stays styled")
	}
	if canPatch(bStyled, unstyled) {
		t.Fatal("expected canPatch=false when ScrollY transitions from styled to unstyled")
	}
	if !hasLayerStyle(styled.Style) || hasLayerStyle(unstyled.Style) {
		t.Fatalf("hasLayerStyle mismatch: styled=%v unstyled=%v", hasLayerStyle(styled.Style), hasLayerStyle(unstyled.Style))
	}
}

func TestCanPatchVirtualScroll(t *testing.T) {
	big := &Node{Tag: "div", Style: Style{ScrollY: true}, Children: make([]*Node, virtualScrollThreshold+10)}
	for i := range big.Children {
		big.Children[i] = &Node{Tag: "span", Text: "row"}
	}
	b := &widgetBinding{node: big, virtual: true, kids: make([]*widgetBinding, len(big.Children))}
	if !canPatch(b, big) {
		t.Fatal("expected virtual scroll node with nil unmounted kids to stay patchable")
	}
	small := &Node{Tag: "div", Style: Style{ScrollY: true}, Children: big.Children[:5]}
	if canPatch(b, small) {
		t.Fatal("expected virtual -> non-virtual transition to require remount")
	}
}

func TestDarwinThemeNotifications(t *testing.T) {
	var events string
	app := New("test", 240, 160).OnThemeChange(func(dark bool) {
		if dark {
			events += "D"
		} else {
			events += "L"
		}
	})
	h := &darwinHost{host: app}
	for _, mode := range []string{"dark", "dark", "light", "light", "dark"} {
		h.cfg.darkMode = mode
		h.themePending = true
		h.syncTheme()
		if h.themePending || h.dark != (mode == "dark") {
			t.Fatalf("mode %s was not applied", mode)
		}
	}
	if events != "LD" {
		t.Fatalf("theme events %q, want LD", events)
	}
}

func TestDarwinThemePatchCompatibility(t *testing.T) {
	for _, tc := range []struct {
		tag        string
		compatible bool
	}{
		{"input", true}, {"textarea", true}, {"progress", true},
		{"span", false}, {"button", false},
	} {
		plain := &Node{Tag: tc.tag}
		styled := &Node{Tag: tc.tag, Style: Style{Bg: Color{Set: true}}}
		if canPatch(&widgetBinding{node: plain}, styled) != tc.compatible ||
			canPatch(&widgetBinding{node: styled}, plain) != tc.compatible {
			t.Errorf("unexpected theme patch compatibility for %s", tc.tag)
		}
	}
}

// A search result count change must not replace the search field or a sibling
// editor. Keep this test independent of an AppKit window and a display server.
func TestDarwinBranchChangeRetainsParent(t *testing.T) {
	old := &Node{Tag: "div", Children: []*Node{{Tag: "input", ID: "query"}, {Tag: "div", Key: "row"}}}
	b := &widgetBinding{node: old, kids: []*widgetBinding{{node: old.Children[0]}, {node: old.Children[1]}}}
	next := &Node{Tag: "div", Children: []*Node{{Tag: "input", ID: "query"}}}
	if !canPatch(b, next) {
		t.Fatal("removing a sibling forced a parent remount")
	}
	field := b.kids[0]
	h := &darwinHost{}
	h.patch(b, next)
	if len(b.kids) != 1 || b.kids[0] != field {
		t.Fatal("lost search binding")
	}
}

func TestDarwinKeyedBranchesReuseSurvivingBindings(t *testing.T) {
	old := &Node{Tag: "div", Children: []*Node{{Tag: "div", Key: "a"}, {Tag: "div", Key: "b"}, {Tag: "div", Key: "c"}}}
	a, b, c := &widgetBinding{node: old.Children[0]}, &widgetBinding{node: old.Children[1]}, &widgetBinding{node: old.Children[2]}
	root := &widgetBinding{node: old, kids: []*widgetBinding{a, b, c}}
	next := &Node{Tag: "div", Children: []*Node{{Tag: "div", Key: "c"}, {Tag: "div", Key: "a"}}}
	if !canPatch(root, next) {
		t.Fatal("keyed child changes should be local")
	}
	h := &darwinHost{}
	h.patch(root, next)
	if len(root.kids) != 2 || root.kids[0] != c || root.kids[1] != a || c.node != next.Children[0] || a.node != next.Children[1] {
		t.Fatal("surviving children lost their bindings")
	}
}
