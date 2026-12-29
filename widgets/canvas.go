package widgets

import "github.com/akapril/tailnative/component"

// Canvas binds an encoded canvas.Scene. Set class to give the drawing
// its own viewport. Colors in the stream are independent of the UI theme.
func Canvas() component.Definition {
	return component.Definition{
		Name:     "ui-canvas",
		Template: `<canvas id="{{@id}}" class="{{@class}}" value="{{ {{@data}} }}"/>`,
		Defaults: map[string]string{"data": ".Canvas", "class": "h-36 w-full"},
	}
}
