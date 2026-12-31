package android

import (
	"math"
	"unicode/utf16"

	"github.com/akapril/tailnative"
)

// staticLayout measures a Java string, returning width and height in dp.
type staticLayout func(text []uint16, size float32, weight int32, mono bool, maxWidth float32) (float32, float32)

// StaticLayout already accounts for Android's user-selected font scale.
func (staticLayout) NativeLineHeight() bool { return true }

func (measure staticLayout) MeasureText(text string, size float64, weight int, mono bool, maxWidth float64) tailnative.TextMetrics {
	if len(text) == 0 || len(text) > math.MaxInt32 {
		return tailnative.TextMetrics{}
	}
	// JNI NewString accepts UTF-16 with an explicit length, including NUL
	// and surrogate pairs. NewStringUTF uses modified UTF-8.
	units := make([]uint16, 0, len(text))
	for _, r := range text {
		units = utf16.AppendRune(units, r)
	}
	w, h := measure(units, float32(size), int32(weight), mono, float32(maxWidth))
	if !(w >= 0 && w <= math.MaxFloat32 && h > 0 && h <= math.MaxFloat32) {
		return tailnative.TextMetrics{} // Retry native measurement on the next cache miss.
	}
	return tailnative.TextMetrics{Width: float64(w), Height: float64(h)}
}
