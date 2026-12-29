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

// RenderFull always resets reconciliation state and returns a full JSON RenderNode tree
// carrying stable IDs on every node.
func (s *Session) RenderFull(html string, width, height float64, dark bool) (string, error) {
	s.rec.Reset()
	root, err := tailnative.ParseHTML(html, dark)
	if err != nil {
		return "", err
	}
	if root == nil {
		return "", fmt.Errorf("empty template root")
	}
	tailnative.Layout(root, width, height)
	_, rn := s.rec.Reconcile(root)
	b, err := json.Marshal(ConvertReconciled(rn))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// RenderPatch diffs html against the last rendered tree and returns a JSON array
// of PatchOp mutations (or "" when nothing changed). If the root changed or no
// prior tree exists, it returns a full JSON RenderNode object.
func (s *Session) RenderPatch(html string, width, height float64, dark bool) (string, error) {
	root, err := tailnative.ParseHTML(html, dark)
	if err != nil {
		return "", err
	}
	if root == nil {
		return "", fmt.Errorf("empty template root")
	}
	tailnative.Layout(root, width, height)
	ops, rn := s.rec.Reconcile(root)
	if len(ops) == 0 {
		return "", nil
	}
	if len(ops) == 1 && ops[0].Op == tailnative.PatchReplace {
		b, err := json.Marshal(ConvertReconciled(rn))
		if err != nil {
			return "", err
		}
		return string(b), nil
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
	b, err := json.Marshal(wire)
	if err != nil {
		return "", err
	}
	return string(b), nil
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
