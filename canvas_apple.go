//go:build (darwin || ios) && arm64 && !tailnative_web

package tailnative

import (
	"sync"

	"github.com/akapril/tailnative/canvas"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// QuartzCore is already loaded by both Apple drivers. Resolve path functions
// only for applications that actually draw a canvas.
var paths struct {
	once          sync.Once
	create        func() uintptr
	move, line    func(uintptr, uintptr, float64, float64)
	rect, ellipse func(uintptr, uintptr, canvasBounds)
	release       func(uintptr)
}

type canvasBounds struct{ x, y, w, h float64 }

func loadPaths() {
	purego.RegisterLibFunc(&paths.create, purego.RTLD_DEFAULT, "CGPathCreateMutable")
	purego.RegisterLibFunc(&paths.move, purego.RTLD_DEFAULT, "CGPathMoveToPoint")
	purego.RegisterLibFunc(&paths.line, purego.RTLD_DEFAULT, "CGPathAddLineToPoint")
	purego.RegisterLibFunc(&paths.rect, purego.RTLD_DEFAULT, "CGPathAddRect")
	purego.RegisterLibFunc(&paths.ellipse, purego.RTLD_DEFAULT, "CGPathAddEllipseInRect")
	purego.RegisterLibFunc(&paths.release, purego.RTLD_DEFAULT, "CGPathRelease")
}

// The backing layer belongs to a dedicated leaf view. Replace its shape
// layers in one transaction so old geometry never animates into a new scene.
func drawAppleCanvas(view objc.ID, n *Node, colorClass string) {
	sel := objc.RegisterName
	parent := view.Send(sel("layer"))
	if parent == 0 {
		return
	}
	tx := objc.ID(objc.GetClass("CATransaction"))
	tx.Send(sel("begin"))
	defer tx.Send(sel("commit"))
	tx.Send(sel("setDisableActions:"), true)
	parent.Send(sel("setSublayers:"), objc.ID(0))
	parent.Send(sel("setMasksToBounds:"), true)
	scene, err := canvas.Decode(n.Value)
	if err != nil || len(scene.Ops) == 0 || n.W <= 0 || n.H <= 0 {
		return
	}
	paths.once.Do(loadPaths)
	scale, ox, oy := scene.Fit(n.W, n.H)
	color := objc.ID(objc.GetClass(colorClass))
	layers := objc.ID(objc.GetClass("CAShapeLayer"))
	for _, op := range scene.Ops {
		path := paths.create()
		if path == 0 {
			return
		}
		x, y := ox+float64(op.X)*scale, oy+float64(op.Y)*scale
		a, b := float64(op.A)*scale, float64(op.B)*scale
		shape := layers.Send(sel("layer"))
		shape.Send(sel("setFrame:"), canvasBounds{0, 0, n.W, n.H})
		// Avoid the application-wide text color cache for arbitrary artwork.
		c := color.Send(sel("colorWithRed:green:blue:alpha:"), float64(op.RGB>>16)/255, float64(op.RGB>>8&255)/255, float64(op.RGB&255)/255, 1.0)
		cg := c.Send(sel("CGColor"))
		switch op.Kind {
		case 'L':
			paths.move(path, 0, x, y)
			paths.line(path, 0, ox+a, oy+b)
			shape.Send(sel("setFillColor:"), objc.ID(0))
			shape.Send(sel("setStrokeColor:"), cg)
			shape.Send(sel("setLineWidth:"), float64(op.Width)*scale)
		case 'R', 'E':
			add := paths.rect
			if op.Kind == 'E' {
				add = paths.ellipse
			}
			add(path, 0, canvasBounds{x, y, a, b})
			shape.Send(sel("setFillColor:"), cg)
		}
		shape.Send(sel("setPath:"), path)
		paths.release(path)
		parent.Send(sel("addSublayer:"), shape)
	}
}
