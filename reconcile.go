package tailnative

// PatchOpKind identifies an incremental UI mutation emitted by Reconciler.
type PatchOpKind string

const (
	PatchReplace PatchOpKind = "x" // Replace entire root tree (first render or root tag change)
	PatchCreate  PatchOpKind = "c" // Create and insert a new node subtree under ParentID
	PatchRemove  PatchOpKind = "r" // Remove node ID (and its descendants) from ParentID
	PatchMove    PatchOpKind = "m" // Move existing node ID within ParentID to Index
	PatchUpdate  PatchOpKind = "u" // Update changed properties/geometry on existing node ID
)

// PatchOp is one mutation produced when diffing two laid-out Node trees.
type PatchOp struct {
	Op       PatchOpKind
	ID       uint32
	ParentID uint32
	Index    int   // zero-based insertion index after applying prior ops and detaching a moved node
	Node     *Node // populated for PatchReplace, PatchCreate, PatchUpdate
}

// ReconciledNode associates a laid-out Node snapshot with a stable integer ID.
type ReconciledNode struct {
	ID       uint32
	Node     *Node
	Children []*ReconciledNode
}

// Reconciler diffs consecutive laid-out Node trees into ordered PatchOp lists.
// Nodes keep their stable ID across renders whenever Tag and Key (or positional
// index when unkeyed) match.
type Reconciler struct {
	nextID uint32
	prev   *ReconciledNode
}

// Reset clears previous tree state so the next Reconcile emits PatchReplace.
func (r *Reconciler) Reset() {
	r.prev = nil
}

// Prev returns the last reconciled tree (or nil before the first render).
func (r *Reconciler) Prev() *ReconciledNode {
	return r.prev
}

func (r *Reconciler) allocID() uint32 {
	r.nextID++
	return r.nextID
}

// Reconcile assigns stable IDs to next, updates r.prev, and returns the
// ordered patch operations to transform the previous tree into next.
// Returns (ops, root) where root carries the assigned IDs (useful for initial mount).
func (r *Reconciler) Reconcile(next *Node) ([]PatchOp, *ReconciledNode) {
	if next == nil {
		if r.prev == nil {
			return nil, nil
		}
		oldID := r.prev.ID
		r.prev = nil
		return []PatchOp{{Op: PatchRemove, ID: oldID}}, nil
	}
	if r.prev == nil || r.prev.Node.Tag != next.Tag || r.prev.Node.Key != next.Key ||
		r.prev.Node.Style.ScrollY != next.Style.ScrollY || !sameMountKind(r.prev.Node, next) {
		rn := r.buildTree(next)
		r.prev = rn
		return []PatchOp{{Op: PatchReplace, ID: rn.ID, Node: next}}, rn
	}

	var ops []PatchOp
	nextRoot := r.diffNode(r.prev, next, 0, &ops)
	r.prev = nextRoot
	return ops, nextRoot
}

func (r *Reconciler) buildTree(n *Node) *ReconciledNode {
	rn := &ReconciledNode{
		ID:   r.allocID(),
		Node: n,
	}
	for _, c := range n.Children {
		if c == nil || c.Style.Hidden {
			continue
		}
		rn.Children = append(rn.Children, r.buildTree(c))
	}
	return rn
}

func visibleChildren(n *Node) []*Node {
	if len(n.Children) == 0 {
		return nil
	}
	out := make([]*Node, 0, len(n.Children))
	for _, c := range n.Children {
		if c != nil && !c.Style.Hidden {
			out = append(out, c)
		}
	}
	return out
}

// sameMountKind distinguishes native views whose setup cannot be patched.
// Stage backdrops mount before their controls. Recreate this local container
// if the backing view changes so it can never cover existing controls.
func sameMountKind(a, b *Node) bool {
	if splitHandle(a) != splitHandle(b) || dragSource(a) != dragSource(b) || a.isStage() != b.isStage() {
		return false
	}
	// Several hosts choose a different native class or style at mount.
	if a != nil && b != nil && a.Tag == "input" && (a.Type == "password") != (b.Type == "password") {
		return false
	}
	if !a.isStage() {
		return true
	}
	left, right := a.backdrop(), b.backdrop()
	if left == nil || right == nil {
		return left == right
	}
	return left.Key == right.Key && left.ID == right.ID
}

// matchChildren maps each new child to its previous index or -1. AppKit
// keeps its own native bindings but shares this identity policy.
func matchChildren(oldCount int, oldAt func(int) *Node, nextKids []*Node) ([]int, []bool) {
	// Index keyed old children by (Tag, Key).
	keyedOld := map[string]int{}
	usedOld := make([]bool, oldCount)
	for i := range oldCount {
		ok := oldAt(i)
		if ok.Key != "" {
			keyedOld[ok.Tag+"\x00"+ok.Key] = i
		}
	}

	matchedOld := make([]int, len(nextKids))
	for i := range matchedOld {
		matchedOld[i] = -1
	}

	// Pass 1: match keyed children by (Tag, Key).
	for i, nk := range nextKids {
		if nk.Key == "" {
			continue
		}
		if oi, ok := keyedOld[nk.Tag+"\x00"+nk.Key]; ok && !usedOld[oi] {
			if old := oldAt(oi); old.Style.ScrollY == nk.Style.ScrollY && old.Overlay == nk.Overlay && sameMountKind(old, nk) {
				matchedOld[i] = oi
				usedOld[oi] = true
			}
		}
	}

	// Pass 2: match unkeyed children positionally when Tag & ScrollY match.
	for i, nk := range nextKids {
		if nk.Key != "" || i >= oldCount || usedOld[i] {
			continue
		}
		ok := oldAt(i)
		if ok.Key == "" && ok.Tag == nk.Tag && ok.Overlay == nk.Overlay && ok.Style.ScrollY == nk.Style.ScrollY && sameMountKind(ok, nk) {
			matchedOld[i] = i
			usedOld[i] = true
		}
	}

	return matchedOld, usedOld
}

// moveChildren first orders the surviving siblings. New children are then
// inserted left to right at their final indices. A move's index must refer
// to the list at that step, not the original or final list.
//
// Fixing the prefix and pulling nodes left, or fixing the suffix and pushing
// nodes right, both take linear time. Choose the cheaper direction so moving
// one item to either end never detaches all its siblings. Reuse the match
// bitmap to track which survivors are still in the unsorted middle.
func moveChildren(old *ReconciledNode, matches []int, remaining []bool, ops *[]PatchOp) {
	count, push, max := 0, 0, -1
	for _, oi := range matches {
		if oi < 0 {
			continue
		}
		count++
		if oi < max {
			push++
		} else {
			max = oi
		}
	}
	if push == 0 {
		return
	}
	pull, min := 0, len(remaining)
	for i := len(matches) - 1; i >= 0; i-- {
		oi := matches[i]
		if oi < 0 {
			continue
		}
		if oi > min {
			pull++
		} else {
			min = oi
		}
	}
	step, edge, target := 1, 0, 0
	if push <= pull {
		step, edge, target = -1, len(remaining)-1, count-1
	}
	for i := range matches {
		if step < 0 {
			i = len(matches) - 1 - i
		}
		oi := matches[i]
		if oi < 0 {
			continue
		}
		for !remaining[edge] {
			edge += step
		}
		if edge != oi {
			*ops = append(*ops, PatchOp{Op: PatchMove, ID: old.Children[oi].ID, ParentID: old.ID, Index: target})
		}
		remaining[oi] = false
		target += step
	}
}

func (r *Reconciler) diffNode(old *ReconciledNode, next *Node, parentID uint32, ops *[]PatchOp) *ReconciledNode {
	if !nodeEqual(old.Node, next) {
		*ops = append(*ops, PatchOp{
			Op:       PatchUpdate,
			ID:       old.ID,
			ParentID: parentID,
			Node:     next,
		})
	}

	newRN := &ReconciledNode{
		ID:   old.ID,
		Node: next,
	}

	oldKids := old.Children
	nextKids := visibleChildren(next)
	if len(oldKids) == 0 && len(nextKids) == 0 {
		return newRN
	}

	matchedOld, usedOld := matchChildren(len(oldKids), func(i int) *Node { return oldKids[i].Node }, nextKids)

	// Emit removals first so stale views/IDs are cleared before inserts/reuses.
	for oi, ok := range oldKids {
		if !usedOld[oi] {
			*ops = append(*ops, PatchOp{
				Op:       PatchRemove,
				ID:       ok.ID,
				ParentID: old.ID,
			})
		}
	}

	moveChildren(old, matchedOld, usedOld, ops)
	newRN.Children = make([]*ReconciledNode, len(nextKids))
	for i, nk := range nextKids {
		oi := matchedOld[i]
		if oi < 0 {
			created := r.buildTree(nk)
			newRN.Children[i] = created
			*ops = append(*ops, PatchOp{
				Op:       PatchCreate,
				ID:       created.ID,
				ParentID: old.ID,
				Index:    i,
				Node:     nk,
			})
			continue
		}
		newRN.Children[i] = r.diffNode(oldKids[oi], nk, old.ID, ops)
	}

	return newRN
}

func nodeEqual(a, b *Node) bool {
	if a.Tag != b.Tag || a.Overlay != b.Overlay ||
		a.Text != b.Text ||
		a.Value != b.Value ||
		a.Placeholder != b.Placeholder ||
		a.Src != b.Src ||
		a.Type != b.Type ||
		a.Options != b.Options ||
		a.Checked != b.Checked ||
		a.Disabled != b.Disabled ||
		a.Progress != b.Progress ||
		a.X != b.X ||
		a.Y != b.Y ||
		a.W != b.W ||
		a.H != b.H {
		return false
	}
	if !styleEqual(a.Style, b.Style) {
		return false
	}
	return eventsEqual(a.Events, b.Events)
}

func styleEqual(a, b Style) bool {
	return a.Bg == b.Bg &&
		a.BorderColor == b.BorderColor &&
		a.BorderWidth == b.BorderWidth &&
		a.Radius == b.Radius &&
		a.TextColor == b.TextColor &&
		a.FontSize == b.FontSize &&
		a.FontWeight == b.FontWeight &&
		a.Align == b.Align &&
		a.Mono == b.Mono &&
		a.ScrollY == b.ScrollY &&
		a.PadBottom == b.PadBottom &&
		a.WrapText == b.WrapText &&
		a.Truncate == b.Truncate &&
		a.HasOpacity == b.HasOpacity &&
		a.Opacity == b.Opacity
}

func eventsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		if vb, ok := b[k]; !ok || va != vb {
			return false
		}
	}
	return true
}

// PatchRemove names only the subtree root. Drivers with flat binding tables
// need all surviving IDs, but only when at least one subtree was removed.
func retainedNodeIDs(ops []PatchOp, root *ReconciledNode) map[uint32]bool {
	for _, op := range ops {
		if op.Op != PatchRemove {
			continue
		}
		ids := make(map[uint32]bool)
		var visit func(*ReconciledNode)
		visit = func(n *ReconciledNode) {
			if n == nil {
				return
			}
			ids[n.ID] = true
			for _, child := range n.Children {
				visit(child)
			}
		}
		visit(root)
		return ids
	}
	return nil
}
