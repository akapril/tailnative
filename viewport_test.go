package tailnative

import (
	"math"
	"testing"
)

func TestViewportInsetsAndFontReflow(t *testing.T) {
	root, err := ParseHTML(`<div><div class="p-2"><span class="text-base">Title</span></div><input/><button class="h-8">Fixed</button></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	group, field, fixed := root.Children[0], root.Children[1], root.Children[2]
	label := group.Children[0]
	for _, scale := range []float64{1, 2, 2, 1.5, 1} {
		layoutViewport(root, 400, 800, viewport{top: 20, left: 34, bottom: 10, right: 6, fontScale: scale})
		if root.X != 34 || root.Y != 20 || root.W != 360 || root.H != 770 || group.X != 0 || group.Y != 0 || label.X != 8 || label.Y != 8 {
			t.Fatal("incorrect safe area", root, group, label)
		}
		if label.Style.FontSize != 14*scale || field.Style.FontSize != 13*scale || fixed.H != 32 {
			t.Fatal("scale compounded or fixed row resized", label.Style.FontSize, field.Style.FontSize, fixed.H)
		}
		if scale == 2 && field.H <= 28 || scale == 1 && field.H != 28 {
			t.Fatalf("input height %v at %v", field.H, scale)
		}
	}
	layoutViewport(root, 20, 10, viewport{left: 40, top: 11, right: math.Inf(1), bottom: -1, fontScale: math.NaN()})
	if root.X != 20 || root.Y != 10 || root.W != 0 || root.H != 0 || label.Style.FontSize != 14 {
		t.Fatal(root)
	}
}

type scaledLineMetric struct{ testMetric }

func (scaledLineMetric) NativeLineHeight() bool { return true }
func TestViewportNativeLineHeight(t *testing.T) {
	defer SetTextMeasurer(nil)
	root, err := ParseHTML(`<div><span>Hi</span><input/><button class="h-8">OK</button></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []float64{42, 28} {
		SetTextMeasurer(scaledLineMetric{func() TextMetrics { return TextMetrics{Width: 50, Height: line} }})
		Layout(root, 300, 500)
		a, b, c := root.Children[0], root.Children[1], root.Children[2]
		if a.Style.FontSize != 13 || a.H != line || b.H != line+12 || c.H != 32 {
			t.Fatal(a.H, b.H, c.H)
		}
	}
}
