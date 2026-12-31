package tailnative

import (
	"math"
	"strings"
	"sync"
	"sync/atomic"
)

// TextMetrics holds measured text dimensions in logical points (pt / dp).
type TextMetrics struct {
	Width  float64
	Height float64
}

// TextMeasurer computes text bounds using a platform-native text engine
// (e.g. AppKit/CoreText, Win32 GDI, Pango, or Android StaticLayout).
// Return TextMetrics{} on temporary failure to use an uncached estimate.
// When maxWidth > 0, implementations should wrap lines to fit maxWidth.
type TextMeasurer interface {
	MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics
}

const (
	measureCacheLimit = 512
	measureMaxTextLen = 512
)

type measureKey struct {
	text   string
	size10 int32
	weight int16
	mono   bool
	maxW10 int32
}

var (
	nativeLineHeight atomic.Bool
	measurerMu       sync.RWMutex
	activeMeasurer   TextMeasurer
	measurerEpoch    uint64
	measureCache     = make(map[measureKey]TextMetrics, 128)
)

// SetTextMeasurer installs the active platform TextMeasurer and clears the cache.
// Passing nil restores the built-in heuristic measurer.
func SetTextMeasurer(m TextMeasurer) {
	// Android accepts sp and returns dp. The font conversion can be nonlinear.
	lines, ok := m.(interface{ NativeLineHeight() bool })
	native := ok && lines.NativeLineHeight()
	measurerMu.Lock()
	activeMeasurer = m
	nativeLineHeight.Store(native)
	measurerEpoch++
	clear(measureCache)
	measurerMu.Unlock()
}

// MeasureText returns cached text bounds using the active platform TextMeasurer
// (or the built-in heuristic fallback when none is installed).
func MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if fontSize <= 0 {
		fontSize = 13
	}
	if text == "" {
		return TextMetrics{Width: 0, Height: fontSize * 1.42}
	}
	useCache := len(text) <= measureMaxTextLen
	var key measureKey
	if useCache {
		key = measureKey{
			text: text, size10: int32(math.Round(fontSize * 10)),
			weight: int16(weight), mono: mono, maxW10: int32(math.Round(maxWidth * 10)),
		}
	}
	measurerMu.RLock()
	if useCache {
		if m, ok := measureCache[key]; ok {
			measurerMu.RUnlock()
			return m
		}
	}
	cur, epoch := activeMeasurer, measurerEpoch
	measurerMu.RUnlock()

	var out TextMetrics
	if cur != nil {
		out = cur.MeasureText(text, fontSize, weight, mono, maxWidth)
		if out == (TextMetrics{}) {
			return heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
		}
	} else {
		out = heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
	}
	if useCache {
		measurerMu.Lock()
		// A font or host switch can retire the measurer while it runs.
		if epoch == measurerEpoch {
			if len(measureCache) >= measureCacheLimit {
				clear(measureCache)
			}
			// A short span can otherwise pin its entire source document.
			key.text = strings.Clone(text)
			measureCache[key] = out
		}
		measurerMu.Unlock()
	}
	return out
}

func heuristicMeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if maxWidth > 0 {
		lines := wrappedLineCount(text, maxWidth, fontSize, mono)
		w := 0.0
		for _, line := range strings.Split(text, "\n") {
			if lw := textAdvanceWeighted(line, fontSize, mono, weight); lw > w {
				w = lw
			}
		}
		if w > maxWidth {
			w = maxWidth
		}
		return TextMetrics{Width: w, Height: float64(lines) * fontSize * 1.42}
	}
	return TextMetrics{
		Width:  textAdvanceWeighted(text, fontSize, mono, weight),
		Height: fontSize * 1.42,
	}
}
