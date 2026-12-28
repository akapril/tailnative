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
	Tag         string            `json:"t"`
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

// ConvertTree converts a laid-out TailNative Node tree into a RenderNode tree.
func ConvertTree(n *tailnative.Node) RenderNode {
	if n == nil {
		return RenderNode{}
	}
	s := n.Style
	out := RenderNode{
		Tag:         n.Tag,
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
