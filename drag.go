package tailnative

import (
	"math"
	"strconv"
)

// splitAxis restricts pointer capture to an enabled divider with a handler.
func splitAxis(n *Node) string {
	if n == nil || n.Tag != "div" || n.Disabled || n.Style.Hidden || n.Events["drag"] == "" {
		return ""
	}
	switch n.Type {
	case "split-x":
		return "x"
	case "split-y":
		return "y"
	}
	return ""
}

// Drivers keep the original logical position until release, even when a
// layout clamps the divider at either end during the drag.
func dragValue(origin, delta float64) string {
	return strconv.Itoa(max(0, int(math.Round(origin+delta))))
}

func splitHandle(n *Node) bool {
	return n != nil && n.Tag == "div" && (n.Type == "split-x" || n.Type == "split-y")
}

// layoutSplit is applied to the three expanded slots only. The generic
// flex layout handles a single visible pane when its sibling is collapsed.
func layoutSplit(n *Node, w, h float64) bool {
	if n.Type != "split" || n.Tag != "div" || len(n.Children) != 3 || !splitHandle(n.Children[1]) {
		return false
	}
	a, handle, b := n.Children[0], n.Children[1], n.Children[2]
	size, err := strconv.Atoi(handle.Value)
	if err != nil {
		return false
	}
	vertical := handle.Type == "split-y"
	length := w
	if vertical {
		length = h
	}
	grip := min(12.0, max(0, length))
	free := max(0, length-grip)
	minA, minB := max(0, a.Min), max(0, b.Min)
	first := min(max(float64(size), minA), free-minB)
	if minA+minB > free {
		// Shrink both minimums proportionally without mutating the preferred size.
		first = math.Round(free * minA / (minA + minB))
	}
	first = max(0, min(free, first))
	if vertical {
		layoutNode(a, 0, 0, w, first)
		layoutNode(handle, 0, first, w, grip)
		layoutNode(b, 0, first+grip, w, free-first)
	} else {
		layoutNode(a, 0, 0, first, h)
		layoutNode(handle, first, 0, grip, h)
		layoutNode(b, first+grip, 0, free-first, h)
	}
	return true
}
