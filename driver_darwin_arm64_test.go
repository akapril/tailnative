//go:build darwin && arm64 && !tailnative_web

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
