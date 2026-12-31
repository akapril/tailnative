package tailnative

import "math"

// viewport uses the host's logical client coordinates. Backing pixels never
// enter layout. Insets belong to the root, while text scale belongs to fonts.
type viewport struct {
	top, left, bottom, right float64
	fontScale                float64
}

func logicalExtent(v float64) float64 {
	if v > 0 && !math.IsInf(v, 1) {
		return v
	}
	return 0
}

func layoutViewport(root *Node, width, height float64, v viewport) {
	if root == nil {
		return
	}
	width, height = logicalExtent(width), logicalExtent(height)
	left, top := min(width, logicalExtent(v.left)), min(height, logicalExtent(v.top))
	scale := logicalExtent(v.fontScale)
	if scale == 0 {
		scale = 1
	}
	scaleFonts(root, scale)
	Layout(root, max(0, width-left-logicalExtent(v.right)), max(0, height-top-logicalExtent(v.bottom)))
	root.X, root.Y = left, top
}

// Resizing can reuse a previously laid-out tree. Always start with the
// template size, including when returning to the default text preference.
func scaleFonts(n *Node, scale float64) {
	if n.baseFontSize == 0 && scale != 1 {
		n.baseFontSize = n.Style.FontSize
	}
	if n.baseFontSize > 0 {
		n.Style.FontSize = n.baseFontSize * scale
		if scale == 1 {
			n.baseFontSize = 0
		}
	}
	for _, child := range n.Children {
		scaleFonts(child, scale)
	}
}

// Keep the native control minimums and explicit h-* sizes. When the host
// renders in sp, MeasureText returns the already scaled height in dp.
func controlHeight(n *Node, minimum, padding float64) float64 {
	s := n.Style
	if !nativeLineHeight.Load() && n.baseFontSize == 0 {
		return minimum
	}
	line := MeasureText("Mg", s.FontSize, s.FontWeight, s.Mono, 0).Height
	return max(minimum, line+padding)
}
