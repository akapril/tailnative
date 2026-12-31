package tailnative

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Layout computes logical-point rectangles (top-left origin) for the tree.
func Layout(root *Node, width, height float64) {
	if root == nil {
		return
	}
	for i, c := range root.Children {
		if c.Overlay != "" {
			layoutOverlays(root, i, width, height)
			return
		}
	}
	layoutNode(root, 0, 0, width, height)
}

// visibleRange returns the half-open index range [first, last) of vertically
// stacked children whose span intersects [visTop-overscan, visBot+overscan].
func visibleRange(children []*Node, visTop, visBot, overscan float64) (first, last int) {
	n := len(children)
	if n == 0 {
		return 0, 0
	}
	lo := visTop - overscan
	hi := visBot + overscan
	// Binary search the first child whose bottom edge (Y+H) reaches lo.
	l, r := 0, n
	for l < r {
		mid := int(uint(l+r) >> 1)
		if children[mid].Y+children[mid].H < lo {
			l = mid + 1
		} else {
			r = mid
		}
	}
	first = l
	if first >= n || children[first].Y > hi {
		return 0, 0
	}
	last = first + 1
	for last < n && children[last].Y <= hi {
		last++
	}
	return first, last
}

func textAdvance(s string, size float64, mono bool) float64 {
	return textAdvanceWeighted(s, size, mono, 400)
}

func textAdvanceWeighted(s string, size float64, mono bool, weight int) float64 {
	factor := 0.56
	if mono {
		factor = 0.62
	}
	weightScale := 1.0
	if weight >= 600 {
		weightScale = 1.06
	}
	w := 0.0
	for _, r := range s {
		switch {
		case r > 0x2e7f:
			w += size * 1.04
		case r == '—' || r == '–' || r == '…':
			w += size * 1.02 * weightScale
		case r == ' ':
			w += size * 0.30
		case r == 'M' || r == 'W':
			w += size * 0.90 * weightScale
		case r == 'm' || r == 'w':
			w += size * 0.82 * weightScale
		case r >= 'A' && r <= 'Z':
			w += size * max(factor, 0.66) * weightScale
		default:
			w += size * factor * weightScale
		}
	}
	return w
}

func wrappedLineCount(text string, availW, fontSize float64, mono bool) int {
	if text == "" {
		return 1
	}
	lines := strings.Split(text, "\n")
	if availW <= fontSize {
		return len(lines)
	}
	total := 0
	for _, line := range lines {
		if line == "" {
			total++
			continue
		}
		w := textAdvanceWeighted(line, fontSize, mono, 400)
		// Add modest slack for word-boundary wrapping in AppKit NSLineBreakByWordWrapping.
		n := int(math.Ceil((w * 1.05) / availW))
		if n < 1 {
			n = 1
		}
		total += n
	}
	if total < 1 {
		return 1
	}
	return total
}

func intrinsicHeight(n *Node, availW float64) float64 {
	s := n.Style
	if s.Hidden {
		return 0
	}
	if s.HasHeight {
		return s.Height
	}
	switch n.Tag {
	case "button":
		return controlHeight(n, 30, 6)
	case "input":
		return controlHeight(n, 28, 12)
	case "textarea":
		return controlHeight(n, 76, 16)
	case "select":
		return controlHeight(n, 28, 8)
	case "toggle":
		return 24
	case "checkbox":
		return controlHeight(n, 22, 2)
	case "progress":
		return max(6, s.PadTop+s.PadBottom+8)
	case "canvas":
		return 144
	case "img":
		if s.HasWidth {
			return s.Width
		}
		return 24
	case "h1", "h2", "h3", "p", "span", "label":
		if s.WrapText {
			inner := max(0, availW-s.PadLeft-s.PadRight-4)
			h := MeasureText(n.Text, s.FontSize, s.FontWeight, s.Mono, inner).Height
			return h + s.PadTop + s.PadBottom
		}
		line := s.FontSize * 1.42
		if nativeLineHeight.Load() {
			text := n.Text
			if text == "" {
				text = "Mg"
			}
			line = MeasureText(text, s.FontSize, s.FontWeight, s.Mono, 0).Height
		}
		return line + s.PadTop + s.PadBottom
	}
	if len(n.Children) == 0 {
		return max(s.MinHeight, s.PadTop+s.PadBottom)
	}
	innerW := max(0, availW-s.PadLeft-s.PadRight)
	if s.IsGrid && s.GridCols > 0 {
		var kids []*Node
		for _, c := range n.Children {
			if !c.Style.Hidden {
				kids = append(kids, c)
			}
		}
		if len(kids) == 0 {
			return max(s.MinHeight, s.PadTop+s.PadBottom)
		}
		cols := s.GridCols
		colW := max(0, (innerW-s.Gap*float64(cols-1))/float64(cols))
		total := 0.0
		rows := (len(kids) + cols - 1) / cols
		for r := 0; r < rows; r++ {
			if r > 0 {
				total += s.Gap
			}
			rowH := 0.0
			for c := 0; c < cols; c++ {
				idx := r*cols + c
				if idx >= len(kids) {
					break
				}
				if ch := intrinsicHeight(kids[idx], colW); ch > rowH {
					rowH = ch
				}
			}
			total += rowH
		}
		return max(s.MinHeight, total+s.PadTop+s.PadBottom)
	}
	if s.FlexDir == "row" {
		maxH := 0.0
		for _, c := range n.Children {
			if c.Style.Hidden {
				continue
			}
			if ch := intrinsicHeight(c, innerW); ch > maxH {
				maxH = ch
			}
		}
		return max(s.MinHeight, maxH+s.PadTop+s.PadBottom)
	}
	total := 0.0
	visible := 0
	for _, c := range n.Children {
		if c.Style.Hidden {
			continue
		}
		if visible > 0 {
			total += s.Gap
		}
		total += intrinsicHeight(c, innerW)
		visible++
	}
	return max(s.MinHeight, total+s.PadTop+s.PadBottom)
}

func intrinsicWidth(n *Node) float64 {
	s := n.Style
	if s.Hidden {
		return 0
	}
	if s.HasWidth {
		return s.Width
	}
	switch n.Tag {
	case "button":
		adv := MeasureText(n.Text, s.FontSize, s.FontWeight, s.Mono, 0).Width
		w := adv + 30
		if s.PadLeft > 0 || s.PadRight > 0 {
			w = adv + s.PadLeft + s.PadRight + 16
		}
		return max(s.MinWidth, max(68, w))
	case "toggle":
		return 42
	case "checkbox":
		return MeasureText(n.Text, s.FontSize, s.FontWeight, s.Mono, 0).Width + 26
	case "select":
		return max(96, s.MinWidth)
	case "canvas":
		return max(240, s.MinWidth)
	case "img":
		if s.HasHeight {
			return s.Height
		}
		return 24
	case "h1", "h2", "h3", "p", "span", "label":
		if s.FullWidth {
			return 0
		}
		extra := 12.0
		if s.Bg.Set || s.Radius > 0 || s.BorderWidth > 0 {
			extra = 18.0
		}
		if utf8.RuneCountInString(n.Text) == 0 {
			extra = 0
		}
		return max(s.MinWidth, MeasureText(n.Text, s.FontSize, s.FontWeight, s.Mono, 0).Width+s.PadLeft+s.PadRight+extra)
	}
	if len(n.Children) > 0 && s.FlexDir == "row" {
		total := s.PadLeft + s.PadRight
		visible := 0
		for _, c := range n.Children {
			if c.Style.Hidden {
				continue
			}
			cw := intrinsicWidth(c)
			if cw <= 0 {
				return 0
			}
			if visible > 0 {
				total += s.Gap
			}
			total += cw
			visible++
		}
		return max(s.MinWidth, total)
	}
	if len(n.Children) > 0 && s.FlexDir == "col" {
		maxW := 0.0
		for _, c := range n.Children {
			if c.Style.Hidden {
				continue
			}
			cw := intrinsicWidth(c)
			if cw <= 0 {
				return 0
			}
			if cw > maxW {
				maxW = cw
			}
		}
		if maxW > 0 {
			return max(s.MinWidth, maxW+s.PadLeft+s.PadRight)
		}
	}
	return s.MinWidth
}

func layoutNode(n *Node, x, y, w, h float64) {
	if n.Style.MaxWidth > 0 && w > n.Style.MaxWidth {
		w = n.Style.MaxWidth
	}
	n.X, n.Y, n.W, n.H = x, y, w, h
	s := n.Style
	if s.Hidden || len(n.Children) == 0 {
		return
	}
	if n.isStage() {
		layoutStage(n, w, h)
		return
	}
	if layoutSplit(n, w, h) {
		return
	}
	// Children are positioned in the parent's local coordinate space (0,0 = parent top-left).
	innerX := s.PadLeft
	innerY := s.PadTop
	innerW := max(0, w-s.PadLeft-s.PadRight)
	innerH := max(0, h-s.PadTop-s.PadBottom)

	var kids []*Node
	for _, c := range n.Children {
		if !c.Style.Hidden {
			kids = append(kids, c)
		}
	}
	if len(kids) == 0 {
		return
	}

	if s.ScrollY {
		cy := s.PadTop
		rowW := max(0, innerW-12) // reserve space for vertical scroller
		for i, c := range kids {
			if i > 0 {
				cy += s.Gap
			}
			ch := intrinsicHeight(c, rowW)
			layoutNode(c, s.padLeftOrZero(), cy, rowW, ch)
			cy += ch
		}
		return
	}

	if s.IsGrid && s.GridCols > 0 {
		cols := s.GridCols
		colW := max(0, (innerW-s.Gap*float64(cols-1))/float64(cols))
		rows := (len(kids) + cols - 1) / cols
		cy := innerY
		for r := 0; r < rows; r++ {
			rowH := 0.0
			start := r * cols
			end := min(len(kids), start+cols)
			for i := start; i < end; i++ {
				if ch := intrinsicHeight(kids[i], colW); ch > rowH {
					rowH = ch
				}
			}
			for i := start; i < end; i++ {
				c := i - start
				cx := innerX + float64(c)*(colW+s.Gap)
				layoutNode(kids[i], cx, cy, colW, rowH)
			}
			cy += rowH + s.Gap
		}
		return
	}

	if s.FlexDir == "row" {
		totalGap := s.Gap * float64(len(kids)-1)
		sizes := make([]float64, len(kids))
		fixedW := 0.0
		growSum := 0.0
		for i, c := range kids {
			if c.Style.FlexGrow > 0 {
				growSum += c.Style.FlexGrow
				continue
			}
			cw := intrinsicWidth(c)
			if cw <= 0 {
				if c.Style.FullWidth || c.Tag == "input" || c.Tag == "progress" {
					growSum += 1
					continue
				}
				cw = 120
			}
			sizes[i] = cw
			fixedW += cw
		}
		remW := max(0, innerW-fixedW-totalGap)
		usedW := fixedW + totalGap
		for i, c := range kids {
			if c.Style.FlexGrow > 0 && growSum > 0 {
				sizes[i] = remW * (c.Style.FlexGrow / growSum)
				usedW += sizes[i]
			} else if sizes[i] == 0 && growSum > 0 {
				sizes[i] = remW * (1 / growSum)
				usedW += sizes[i]
			}
		}

		cx := innerX
		gap := s.Gap
		switch {
		case s.JustifyBetween && len(kids) > 1 && growSum == 0:
			free := max(0, innerW-fixedW)
			gap = free / float64(len(kids)-1)
		case s.JustifyCenter && growSum == 0:
			cx = innerX + max(0, (innerW-usedW)/2)
		case s.JustifyEnd && growSum == 0:
			cx = innerX + max(0, innerW-usedW)
		}

		for i, c := range kids {
			cw := sizes[i]
			ch := intrinsicHeight(c, cw)
			if c.Style.FullHeight || (c.Style.HasHeight && c.Style.Height <= innerH) {
				if c.Style.FullHeight {
					ch = innerH
				}
			}
			if innerH > 0 && ch > innerH {
				ch = innerH
			}
			cy := innerY
			if s.ItemsCenter {
				cy = innerY + (innerH-ch)/2
			} else if s.ItemsEnd {
				cy = innerY + (innerH - ch)
			}
			layoutNode(c, cx, cy, cw, ch)
			cx += cw + gap
		}
		return
	}

	// Column layout.
	totalGap := s.Gap * float64(len(kids)-1)
	sizes := make([]float64, len(kids))
	fixedH := 0.0
	growSum := 0.0
	for i, c := range kids {
		if c.Style.FlexGrow > 0 {
			growSum += c.Style.FlexGrow
			continue
		}
		ch := intrinsicHeight(c, innerW)
		sizes[i] = ch
		fixedH += ch
	}
	remH := max(0, innerH-fixedH-totalGap)
	usedH := fixedH + totalGap
	for i, c := range kids {
		if c.Style.FlexGrow > 0 && growSum > 0 {
			sizes[i] = remH * (c.Style.FlexGrow / growSum)
			usedH += sizes[i]
		}
	}

	cy := innerY
	switch {
	case s.JustifyCenter && growSum == 0:
		cy = innerY + max(0, (innerH-usedH)/2)
	case s.JustifyEnd && growSum == 0:
		cy = innerY + max(0, innerH-usedH)
	}

	for i, c := range kids {
		ch := sizes[i]
		cw := innerW
		if c.Style.HasWidth && !c.Style.FullWidth && c.Style.Width < innerW {
			cw = c.Style.Width
		}
		if c.Style.MaxWidth > 0 {
			cw = min(cw, c.Style.MaxWidth)
		}
		cx := innerX
		if s.ItemsCenter {
			cx = innerX + (innerW-cw)/2
		} else if s.ItemsEnd {
			cx = innerX + (innerW - cw)
		}
		layoutNode(c, cx, cy, cw, ch)
		cy += ch + s.Gap
	}
}

func (s Style) padLeftOrZero() float64 {
	if s.PadLeft > 0 {
		return s.PadLeft
	}
	return 0
}
