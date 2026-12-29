package tailnative

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ParseHTML parses the restricted HTML/Tailwind subset into a Node tree.
// Void elements like <input>, <img>, <progress> may be self-closed (<input ... />).
func ParseHTML(src string, dark bool) (*Node, error) {
	dec := xml.NewDecoder(strings.NewReader(src))
	dec.Strict = false
	dec.AutoClose = xml.HTMLAutoClose
	dec.Entity = xml.HTMLEntity

	var stack []*Node
	var root *Node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			tag := strings.ToLower(t.Name.Local)
			n := &Node{Tag: tag}
			for _, a := range t.Attr {
				// Guard against xml.Decoder namespace stripping on "on:click".
				if a.Name.Space == "on" && a.Name.Local != "" {
					if n.Events == nil {
						n.Events = map[string]string{}
					}
					n.Events[strings.ToLower(a.Name.Local)] = a.Value
					continue
				}
				name := strings.ToLower(a.Name.Local)
				switch {
				case name == "class":
					n.Class = a.Value
				case name == "id":
					n.ID = a.Value
				case name == "key":
					n.Key = a.Value
				case name == "overlay":
					if len(stack) != 1 || tag != "div" || (a.Value != "dialog" && a.Value != "menu" && a.Value != "popover" && a.Value != "toast") {
						return nil, fmt.Errorf("overlay %q requires a direct child div and kind dialog, menu, popover or toast", a.Value)
					}
					n.Overlay = a.Value
				case name == "anchor":
					n.Anchor = a.Value
				case name == "placeholder":
					n.Placeholder = a.Value
				case name == "value":
					n.Value = a.Value
				case name == "src":
					n.Src = a.Value
				case name == "type":
					n.Type = strings.ToLower(a.Value)
				case name == "options":
					n.Options = a.Value
				case name == "checked":
					n.Checked = a.Value == "" || a.Value == "true" || a.Value == "checked"
				case name == "disabled":
					n.Disabled = a.Value == "" || a.Value == "true" || a.Value == "disabled"
				case name == "min":
					n.Min, _ = strconv.ParseFloat(a.Value, 64)
				case name == "max":
					n.Max, _ = strconv.ParseFloat(a.Value, 64)
				case name == "progress":
					n.Progress, _ = strconv.ParseFloat(a.Value, 64)
				case strings.HasPrefix(name, "on:"):
					if n.Events == nil {
						n.Events = map[string]string{}
					}
					n.Events[name[3:]] = a.Value
				case strings.HasPrefix(name, "on-"):
					if n.Events == nil {
						n.Events = map[string]string{}
					}
					n.Events[name[3:]] = a.Value
				}
			}
			n.Style = ParseStyle(n.Class, dark)
			if len(stack) == 0 {
				root = n
			} else {
				p := stack[len(stack)-1]
				p.Children = append(p.Children, n)
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			trimmed := bytes.TrimSpace(t)
			if len(trimmed) == 0 {
				continue
			}
			txt := string(trimmed)
			cur := stack[len(stack)-1]
			if cur.Text == "" {
				cur.Text = txt
			} else {
				cur.Text += " " + txt
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return root, nil
}
