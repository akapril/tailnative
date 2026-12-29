package tailnative

func (n *Node) isStage() bool { return n != nil && n.Tag == "div" && n.Type == "stage" }

// Stage places native controls over a drawing in local logical coordinates.
// Its canvas occupies the entire backdrop. Each other child gets its own
// clipped box and can use normal flex or grid layout inside that box.
func layoutStage(stage *Node, w, h float64) {
	for _, c := range stage.Children {
		s := c.Style
		if s.Hidden {
			continue
		}
		if c.Tag == "canvas" {
			layoutNode(c, 0, 0, w, h)
			continue
		}
		x, y := min(float64(c.StageX), w), min(float64(c.StageY), h)
		cw := w - x
		if !s.FullWidth {
			cw = min(cw, max(0, intrinsicWidth(c)))
		}
		ch := h - y
		if !s.FullHeight {
			ch = min(ch, max(0, intrinsicHeight(c, cw)))
		}
		layoutNode(c, x, y, cw, ch)
	}
}

func (n *Node) backdrop() *Node {
	if len(n.Children) > 0 {
		first := n.Children[0]
		if first != nil && first.Tag == "canvas" && !first.Style.Hidden {
			return first
		}
	}
	return nil
}
