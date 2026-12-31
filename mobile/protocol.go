// Package mobile serializes a laid-out TailNative Node tree into a compact
// JSON payload so native mobile shells (Android Views, iOS, etc.) can render
// TailNative apps without a WebView or adding encoding/json to desktop builds.
package mobile

import (
	"encoding/json"
	"fmt"

	"github.com/akapril/tailnative"
)

// RenderNode is a flattened, layout-resolved UI element for native mobile rendering.
type RenderNode struct {
	Key         string            `json:"k,omitempty"`
	ID          uint32            `json:"id,omitempty"`
	Tag         string            `json:"t"`
	Overlay     string            `json:"ov,omitempty"`
	Text        string            `json:"tx,omitempty"`
	Value       string            `json:"v,omitempty"`
	Placeholder string            `json:"ph,omitempty"`
	Type        string            `json:"ty,omitempty"`
	Options     string            `json:"op,omitempty"`
	Src         string            `json:"src,omitempty"`
	Checked     bool              `json:"ck,omitempty"`
	Disabled    bool              `json:"dis,omitempty"`
	Progress    float64           `json:"pr,omitempty"`
	X           float64           `json:"x"`
	Y           float64           `json:"y"`
	W           float64           `json:"w"`
	H           float64           `json:"h"`
	Bg          uint32            `json:"bg,omitempty"`
	Border      uint32            `json:"bd,omitempty"`
	BorderW     float64           `json:"bw,omitempty"`
	Radius      float64           `json:"r,omitempty"`
	Color       uint32            `json:"c,omitempty"`
	FontSize    float64           `json:"fs,omitempty"`
	FontWeight  int               `json:"fw,omitempty"`
	Align       int               `json:"al,omitempty"`
	Mono        bool              `json:"mo,omitempty"`
	ScrollY     bool              `json:"sy,omitempty"`
	PadBottom   float64           `json:"pb,omitempty"`
	Wrap        bool              `json:"wr,omitempty"`
	Truncate    bool              `json:"tr,omitempty"`
	Opacity     float64           `json:"opac,omitempty"`
	HasOpacity  bool              `json:"hop,omitempty"`
	Events      map[string]string `json:"ev,omitempty"`
	Children    []RenderNode      `json:"ch,omitempty"`
}

// argb packs a TailNative Color into Android/ARGB uint32 (0xAARRGGBB).
func argb(c tailnative.Color) uint32 {
	if !c.Set {
		return 0
	}
	a := uint32(max(0, min(255, int(c.A*255+0.5))))
	r := uint32(max(0, min(255, int(c.R*255+0.5))))
	g := uint32(max(0, min(255, int(c.G*255+0.5))))
	b := uint32(max(0, min(255, int(c.B*255+0.5))))
	return (a << 24) | (r << 16) | (g << 8) | b
}

// ConvertReconciled converts a ReconciledNode tree (with stable IDs) into RenderNode.
func ConvertReconciled(rn *tailnative.ReconciledNode) RenderNode {
	if rn == nil || rn.Node == nil {
		return RenderNode{}
	}
	out := nodeToRenderNode(rn.Node, rn.ID)
	if len(rn.Children) > 0 {
		out.Children = make([]RenderNode, 0, len(rn.Children))
		for _, c := range rn.Children {
			if c != nil && c.Node != nil {
				out.Children = append(out.Children, ConvertReconciled(c))
			}
		}
	}
	return out
}

// ConvertTree converts a laid-out TailNative Node tree into a RenderNode tree.
func ConvertTree(n *tailnative.Node) RenderNode {
	if n == nil {
		return RenderNode{}
	}
	out := nodeToRenderNode(n, 0)
	if len(n.Children) > 0 {
		out.Children = make([]RenderNode, 0, len(n.Children))
		for _, c := range n.Children {
			if c != nil && !c.Style.Hidden {
				out.Children = append(out.Children, ConvertTree(c))
			}
		}
	}
	return out
}

func nodeToRenderNode(n *tailnative.Node, id uint32) RenderNode {
	s := n.Style
	return RenderNode{
		ID:          id,
		Key:         n.Key,
		Tag:         n.Tag,
		Overlay:     n.Overlay,
		Text:        n.Text,
		Value:       n.Value,
		Placeholder: n.Placeholder,
		Type:        n.Type,
		Options:     n.Options,
		Src:         n.Src,
		Checked:     n.Checked,
		Disabled:    n.Disabled,
		Progress:    n.Progress,
		X:           n.X,
		Y:           n.Y,
		W:           n.W,
		H:           n.H,
		Bg:          argb(s.Bg),
		Border:      argb(s.BorderColor),
		BorderW:     s.BorderWidth,
		Radius:      s.Radius,
		Color:       argb(s.TextColor),
		FontSize:    s.FontSize,
		FontWeight:  s.FontWeight,
		Align:       s.Align,
		Mono:        s.Mono,
		ScrollY:     s.ScrollY,
		PadBottom:   s.PadBottom,
		Wrap:        s.WrapText,
		Truncate:    s.Truncate,
		Opacity:     s.Opacity,
		HasOpacity:  s.HasOpacity,
		Events:      n.Events,
	}
}

// PatchOp is the JSON wire representation of one incremental UI mutation.
type PatchOp struct {
	Op       string      `json:"op"`
	ID       uint32      `json:"id"`
	ParentID uint32      `json:"pid,omitempty"`
	Index    int         `json:"idx,omitempty"`
	Node     *RenderNode `json:"n,omitempty"`
}

// Session tracks the previous reconciled tree so mobile hosts receive compact
// incremental JSON patch arrays instead of rebuilding the entire native tree.
type Session struct {
	rec tailnative.Reconciler
}

// Reset forces the next Render call to send a full tree snapshot.
func (s *Session) Reset() {
	s.rec.Reset()
}

// RenderFull starts a new reconciliation tree on success and returns a
// full JSON RenderNode tree carrying stable IDs on every node.
func (s *Session) RenderFull(html string, width, height float64, dark bool) (string, error) {
	return s.render(html, width, height, dark, true)
}

// RenderPatch diffs html against the last successfully encoded tree and returns
// a JSON array of PatchOp mutations (or "" when nothing changed). If the root
// changed or no prior tree exists, it returns a full JSON RenderNode object.
func (s *Session) RenderPatch(html string, width, height float64, dark bool) (string, error) {
	return s.render(html, width, height, dark, false)
}

func (s *Session) render(html string, width, height float64, dark, full bool) (string, error) {
	root, err := tailnative.ParseHTML(html, dark)
	if err != nil {
		return "", err
	}
	if root == nil {
		return "", fmt.Errorf("empty template root")
	}
	tailnative.Layout(root, width, height)
	return s.encode(root, full)
}

// RenderTree encodes a fresh, already laid-out tree as an initial frame or
// incremental patch. The session retains the tree, so do not mutate it.
// Reset before calling when the native Activity needs a new full frame.
func (s *Session) RenderTree(root *tailnative.Node) (string, error) {
	if root == nil {
		return "", fmt.Errorf("empty template root")
	}
	return s.encode(root, false)
}

func (s *Session) encode(root *tailnative.Node, full bool) (string, error) {
	// Reconcile creates a fresh tree. Commit its root and ID counter only
	// after encoding so a rejected frame cannot advance the client's base.
	next := s.rec
	if full {
		next.Reset()
	}
	ops, rn := next.Reconcile(root)
	if len(ops) == 0 {
		return "", nil
	}
	b, err := encodeFrame(ops, rn)
	if err != nil {
		return "", err
	}
	s.rec = next
	return string(b), nil
}

func encodeFrame(ops []tailnative.PatchOp, rn *tailnative.ReconciledNode) ([]byte, error) {
	if len(ops) == 1 && ops[0].Op == tailnative.PatchReplace {
		return json.Marshal(ConvertReconciled(rn))
	}
	wire := make([]PatchOp, 0, len(ops))
	for _, op := range ops {
		w := PatchOp{
			Op:       string(op.Op),
			ID:       op.ID,
			ParentID: op.ParentID,
			Index:    op.Index,
		}
		if op.Op == tailnative.PatchCreate {
			if sub := findReconciled(rn, op.ID); sub != nil {
				cn := ConvertReconciled(sub)
				w.Node = &cn
			} else if op.Node != nil {
				cn := ConvertTree(op.Node)
				cn.ID = op.ID
				w.Node = &cn
			}
		} else if op.Op == tailnative.PatchUpdate && op.Node != nil {
			cn := nodeToRenderNode(op.Node, op.ID)
			w.Node = &cn
		}
		wire = append(wire, w)
	}
	return json.Marshal(wire)
}

func findReconciled(root *tailnative.ReconciledNode, id uint32) *tailnative.ReconciledNode {
	if root == nil {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if got := findReconciled(c, id); got != nil {
			return got
		}
	}
	return nil
}

// MarshalTree parses, lays out, and encodes HTML into compact JSON for native mobile shells.
func MarshalTree(html string, width, height float64, dark bool) (string, error) {
	root, err := tailnative.ParseHTML(html, dark)
	if err != nil {
		return "", err
	}
	if root == nil {
		return "", fmt.Errorf("empty template root")
	}
	tailnative.Layout(root, width, height)
	b, err := json.Marshal(ConvertTree(root))
	if err != nil {
		return "", err
	}
	return string(b), nil
}
