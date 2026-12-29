package tailnative

import "strings"

// A drag source is a dedicated grip. Native capture must survive ordinary
// styling and position changes without turning a plain view into a grip.
func dragSource(n *Node) bool {
	return n != nil && n.Tag == "div" && n.Type == "drag-source"
}

func dropEnabled(n *Node) bool { return dragSource(n) && dropEndpoint(n) }

func dropEndpoint(n *Node) bool {
	return !n.Disabled && !n.Style.Hidden && !(n.Style.HasOpacity && n.Style.Opacity == 0) &&
		n.Events["drop"] != "" && n.Value != "" && !strings.ContainsAny(n.Value, "\r\n")
}

type dropGesture struct {
	x, y                          float64
	source, handler, over, target string
	active                        bool
}

func (g *dropGesture) begin(n *Node, x, y float64) {
	*g = dropGesture{}
	if dropEnabled(n) {
		*g = dropGesture{x: x, y: y, source: n.Value, handler: n.Events["drop"], over: n.Events["dragover"]}
	}
}

func (g *dropGesture) cancel() Event {
	var ev Event
	if g.target != "" && g.over != "" {
		ev = Event{Name: g.over, Value: g.source + "\n"}
	}
	*g = dropGesture{}
	return ev
}

// rebind invalidates capture across successive patches even when an app
// restores the original ID before the next mouse event. Keep the old hover
// until release or cancellation so no callbacks run during a patch.
func (g *dropGesture) rebind(n *Node) {
	if g.handler != "" && (!dropEnabled(n) || n.Value != g.source || n.Events["drop"] != g.handler || n.Events["dragover"] != g.over) {
		g.handler = ""
	}
}

// update uses logical content coordinates. A callback may have replaced all
// Node pointers, so revalidate the original identity on every native event.
func (g *dropGesture) update(root, n *Node, x, y float64, release bool) Event {
	g.rebind(n)
	if g.handler == "" {
		return g.cancel()
	}
	if !g.active {
		dx, dy := x-g.x, y-g.y
		if dx*dx+dy*dy < 16 {
			if release {
				return g.cancel()
			}
			return Event{}
		}
		g.active = true
	}
	target, _ := dropHit(root, x, y, g.handler, "")
	if release {
		if target == "" {
			return g.cancel()
		}
		ev := Event{Name: g.handler, Value: g.source + "\n" + target}
		*g = dropGesture{}
		return ev
	}
	if target == g.target {
		return Event{}
	}
	g.target = target
	if g.over == "" {
		return Event{}
	}
	return Event{Name: g.over, Value: g.source + "\n" + target}
}

// Walk only the frontmost hit path, clipping at each ancestor. Scroll offsets
// live in the native host, so a scroll viewport is an opaque boundary here.
func dropHit(n *Node, x, y float64, handler, target string) (string, bool) {
	if n == nil || n.Style.Hidden || (n.Style.HasOpacity && n.Style.Opacity == 0) {
		return "", false
	}
	x, y = x-n.X, y-n.Y
	if x < 0 || y < 0 || x >= n.W || y >= n.H {
		return "", false
	}
	if n.Style.ScrollY || n.Disabled && (n.Type == "drop-target" || target == "") {
		return "", true
	}
	if n.Tag == "div" && n.Type == "drop-target" {
		if !dropEndpoint(n) || n.Events["drop"] != handler {
			return "", true
		}
		target = n.Value
	}
	for i := len(n.Children) - 1; i >= 0; i-- {
		if v, hit := dropHit(n.Children[i], x, y, handler, target); hit {
			return v, true
		}
	}
	return target, true
}

func sameGrip(a, b *Node) bool {
	return splitHandle(a) == splitHandle(b) && dragSource(a) == dragSource(b)
}
