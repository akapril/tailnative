package tailnative

import (
	"fmt"
	"strings"
)

// Headless renders one logical window and dispatches template events without
// starting a native driver. Use it synchronously on a single goroutine.
// It does not simulate OS dialogs, input methods, focus or hit testing.
type Headless struct {
	app   *App
	tpl   string
	data  any
	dark  bool
	root  *Node
	nodes map[string]*Node
}

// Headless renders the first frame using a dedicated App before Run. It uses
// the app's dimensions, handlers and dispatch queue without installing a host.
func (a *App) Headless(tpl string, data any, dark bool) (*Headless, error) {
	tpl, err := a.compile(tpl)
	if err != nil {
		return nil, err
	}
	h := &Headless{app: a, tpl: tpl, data: data, dark: dark}
	if err := h.Render(); err != nil {
		return nil, err
	}
	return h, nil
}

// Root returns the last successful layout, including hidden and disabled
// nodes. Treat the returned tree as read-only.
func (h *Headless) Root() *Node { return h.root }

// Find returns a read-only node for a unique, visible, enabled ID, or nil.
// A hidden, transparent or disabled ancestor excludes its entire subtree.
func (h *Headless) Find(id string) *Node { return h.nodes[id] }

func (h *Headless) checkDetached() error {
	h.app.mu.Lock()
	defer h.app.mu.Unlock()
	if h.app.wakeFn != nil {
		return fmt.Errorf("headless: app is attached to a host")
	}
	return nil
}

// Render drains one batch of queued work and lays out a fresh frame. On error
// the previous tree stays available. Changes to application data are retained.
func (h *Headless) Render() error {
	if err := h.checkDetached(); err != nil {
		return err
	}
	h.app.drainQueue()
	src, err := renderTemplate(h.tpl, h.data)
	if err != nil {
		return err
	}
	root, err := ParseHTML(src, h.dark)
	if err != nil {
		return err
	}
	if root == nil {
		return fmt.Errorf("headless: template produced no root element")
	}
	h.app.mu.Lock()
	width, height := h.app.width, h.app.height
	h.app.mu.Unlock()
	Layout(root, width, height)
	nodes := make(map[string]*Node)
	indexHeadless(nodes, root)
	h.root, h.nodes = root, nodes
	return nil
}

func indexHeadless(nodes map[string]*Node, n *Node) {
	if n.Style.Hidden || n.Disabled || (n.Style.HasOpacity && n.Style.Opacity == 0) {
		return
	}
	if strings.TrimSpace(n.ID) != "" {
		if _, exists := nodes[n.ID]; exists {
			nodes[n.ID] = nil // Ambiguous IDs must never dispatch to the first match.
		} else {
			nodes[n.ID] = n
		}
	}
	for _, child := range n.Children {
		indexHeadless(nodes, child)
	}
}

// Send dispatches a named binding and renders the result. The template
// selects the handler and the click value. Input keys receive the editor text.
func (h *Headless) Send(id, event string, ev Event) error {
	if err := h.checkDetached(); err != nil {
		return err
	}
	node, ok := h.nodes[id]
	if !ok {
		return fmt.Errorf("headless: no visible enabled node with id %q", id)
	}
	if node == nil {
		return fmt.Errorf("headless: ambiguous id %q", id)
	}
	name := node.Events[event]
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("headless: node %q has no %q binding", id, event)
	}
	payload := Event{Name: name}
	switch event {
	case "click", "contextmenu":
		payload.Value = node.Value
	case "drag":
		if splitAxis(node) == "" {
			return fmt.Errorf("headless: drag requires a split divider")
		}
		payload.Value = ev.Value
	case "scroll":
		if !node.Style.ScrollY {
			return fmt.Errorf("headless: scroll requires overflow-y-auto")
		}
		payload.Value = ev.Value
	case "up", "down", "escape":
		if node.Tag != "input" {
			return fmt.Errorf("headless: %s requires an input", event)
		}
		payload.Value = ev.Value
	case "change", "submit":
		payload.Value = ev.Value
		if event == "change" && (node.Tag == "checkbox" || node.Tag == "toggle") {
			payload.Checked = ev.Checked
		}
	case "toggle":
		payload.Checked = ev.Checked
	default:
		return fmt.Errorf("headless: unsupported event %q", event)
	}
	if !h.app.emitEvent(name, payload) {
		return fmt.Errorf("headless: no handler registered for %q", name)
	}
	return h.Render()
}

// Drop dispatches an in-window drop between two enabled template IDs. It
// reuses the native endpoint contract without synthesizing mouse coordinates.
func (h *Headless) Drop(sourceID, targetID string) error {
	if err := h.checkDetached(); err != nil {
		return err
	}
	source, target := h.Find(sourceID), h.Find(targetID)
	if !dropEnabled(source) || target == nil || target.Tag != "div" || target.Type != "drop-target" || !dropEndpoint(target) || target.Events["drop"] != source.Events["drop"] {
		return fmt.Errorf("headless: incompatible drop from %q to %q", sourceID, targetID)
	}
	name := source.Events["drop"]
	if !h.app.emitEvent(name, Event{Name: name, Value: source.Value + "\n" + target.Value}) {
		return fmt.Errorf("headless: no handler registered for %q", name)
	}
	return h.Render()
}
