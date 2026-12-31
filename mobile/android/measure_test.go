package android

import (
	"encoding/json"
	"math"
	"slices"
	"testing"

	"github.com/akapril/tailnative"
	"github.com/akapril/tailnative/mobile"
)

func TestStaticLayoutArguments(t *testing.T) {
	measure := staticLayout(func(text []uint16, size float32, weight int32, mono bool, width float32) (float32, float32) {
		want := []uint16{'中', 0, 0xd83d, 0xde00, '\n', 'a', 0x301, 0xfffd}
		if !slices.Equal(text, want) || size != 13.5 || weight != 600 || !mono || width != 80.25 {
			t.Fatalf("unexpected arguments %x %v %v %v %v", text, size, weight, mono, width)
		}
		return 66.5, 32.75
	})
	got := measure.MeasureText("中\x00😀\na\u0301\xff", 13.5, 600, true, 80.25)
	if got != (tailnative.TextMetrics{Width: 66.5, Height: 32.75}) {
		t.Fatalf("unexpected dp bounds %+v", got)
	}
}

func TestStaticLayoutBounds(t *testing.T) {
	for _, bounds := range [][2]float32{
		{-1, 10}, {10, 0}, {10, -1}, {float32(math.NaN()), 10}, {10, float32(math.Inf(1))},
	} {
		measure := staticLayout(func([]uint16, float32, int32, bool, float32) (float32, float32) {
			return bounds[0], bounds[1]
		})
		if got := measure.MeasureText("label", 14, 400, false, 0); got != (tailnative.TextMetrics{}) {
			t.Errorf("invalid bounds %v should request fallback, got %+v", bounds, got)
		}
	}
	measure := staticLayout(func([]uint16, float32, int32, bool, float32) (float32, float32) {
		return 0, 42
	})
	if got := measure.MeasureText("\n", 14, 400, false, 0); got.Height != 42 {
		t.Errorf("lost zero-width line height %+v", got)
	}
}

func TestStaticLayoutRenderAndReconfigure(t *testing.T) {
	defer tailnative.SetTextMeasurer(nil)
	var session mobile.Session
	const html = `<div class="flex flex-col"><p class="break-words font-bold font-mono">测试</p></div>`
	var calls int
	var height float32
	measure := staticLayout(func(_ []uint16, _ float32, weight int32, mono bool, width float32) (float32, float32) {
		if width > 0 {
			if !mono || weight != 700 {
				t.Fatalf("unexpected typeface %d mono=%v", weight, mono)
			}
			calls++
		}
		return 32, height
	})
	for _, h := range []float32{47, 62} {
		height = h
		calls = 0
		tailnative.SetTextMeasurer(measure)
		for range 2 {
			raw := Render(&session, html, 200, 400, false, true)
			var root mobile.RenderNode
			if err := json.Unmarshal([]byte(raw), &root); err != nil || len(root.Children) != 1 || root.Children[0].H != float64(h) {
				t.Fatalf("expected wrapped height %v in %s (%v)", h, raw, err)
			}
		}
		if calls != 1 {
			t.Fatalf("wrapped calls per configuration = %d, want 1", calls)
		}
	}
}
