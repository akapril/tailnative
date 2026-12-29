package tailnative

// Root overlays paint after normal children without taking flex or grid space.
// Keep declaration order within each group and the top dialog above toasts.
func layoutOverlays(root *Node, first int, width, height float64) {
	var panels []*Node
	content := root.Children[:first]
	for _, n := range root.Children[first:] {
		if n.Overlay == "" {
			content = append(content, n)
		} else {
			panels = append(panels, n)
		}
	}
	root.Children = content
	layoutNode(root, 0, 0, width, height)
	var modal *Node
	for _, n := range panels {
		if !n.Style.Hidden && n.Overlay == "dialog" {
			modal = n
		}
	}
	// Only popovers anchored inside the active dialog may appear above it.
	// Layout each panel after its host so an anchor can be inside a panel.
	var owned []*Node
	for _, n := range panels {
		if n == modal {
			continue
		}
		if modal != nil && n.Overlay == "popover" {
			if a, _, _ := findAnchor(modal, n.Anchor, true); a != nil {
				owned = append(owned, n)
				continue
			}
		}
		if !n.Style.Hidden {
			placeOverlay(root, n)
		}
		root.Children = append(root.Children, n)
	}
	if modal != nil {
		for _, n := range root.Children {
			blockBackground(n, true)
		}
		placeOverlay(root, modal)
		root.Children = append(root.Children, modal)
		for _, n := range owned {
			if !n.Style.Hidden {
				placeOverlay(root, n)
			}
			root.Children = append(root.Children, n)
		}
	}
}

// Each render parses a fresh tree, restoring the template's disabled flags
// when a dialog closes. Preserve the original bindings across patches.
func blockBackground(n *Node, top bool) {
	// Disable the group and its actual controls. Applying disabled styling to
	// every nested decoration compounds opacity on some native hosts.
	switch n.Tag {
	case "input", "textarea", "select", "button", "toggle", "checkbox":
		n.Disabled = true
	default:
		if top || len(n.Events) > 0 {
			n.Disabled = true
		}
	}
	for _, c := range n.Children {
		blockBackground(c, false)
	}
}

func placeOverlay(root, n *Node) {
	gap := min(8.0, max(0, root.W/2), max(0, root.H/2))
	w := max(0, root.W-2*gap)
	if n.Style.HasWidth {
		w = min(w, n.Style.Width)
	}
	if n.Style.MaxWidth > 0 {
		w = min(w, n.Style.MaxWidth)
	}
	h := min(max(0, root.H-2*gap), intrinsicHeight(n, w))
	x, y := (root.W-w)/2, (root.H-h)/2
	switch n.Overlay {
	case "toast":
		y = root.H - h - 16
	case "popover", "menu":
		if a, ax, ay := findAnchor(root, n.Anchor, false); a != nil {
			x, y = ax, ay+a.H+gap
			if x+w > root.W-gap {
				x = ax + a.W - w
			}
			if y+h > root.H-gap && ay > root.H-ay-a.H {
				y = ay - gap - h
			}
		}
	}
	x = max(gap, min(x, root.W-w-gap))
	y = max(gap, min(y, root.H-h-gap))
	layoutNode(n, x, y, w, h)
}

// Scroll offsets belong to native hosts. Fall back to centered placement for
// anchors inside scrolling content instead of guessing their current position.
// Modal ownership only needs the ID, so that lookup can cross scroll views.
func findAnchor(parent *Node, id string, includeScrolled bool) (*Node, float64, float64) {
	if id == "" || (parent.Style.ScrollY && !includeScrolled) {
		return nil, 0, 0
	}
	for _, c := range parent.Children {
		if c.Style.Hidden {
			continue
		}
		if c.ID == id {
			return c, c.X, c.Y
		}
		if a, x, y := findAnchor(c, id, includeScrolled); a != nil {
			return a, x + c.X, y + c.Y
		}
	}
	return nil, 0, 0
}
