# Native Canvas

Use `canvas.Scene` for a small chart, map or diagram. Go describes the drawing in logical coordinates. Each host draws it in a single native view. [Ink](../examples/13-ink/) builds a weekly traffic chart and keeps the seven values in native text labels below it.

## Draw a chart

Save this program as `main.go` in a directory inside the module and run `go run .`. Resize the window to see the chart scale and stay centered.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/canvas"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    scene := canvas.Scene{Width: 300, Height: 180}
    scene.Line(16, 156, 284, 156, 2, 0x94a3b8)
    for i, height := range []int{44, 68, 91, 58, 112, 78, 96} {
        x := 36 + 38*i
        scene.Rect(x-11, 155-height, 22, height, 0x2563eb)
        scene.Ellipse(x-4, 141-height, 8, 8, 0x0f766e)
    }
    value, err := scene.Encode()
    if err != nil { log.Fatal(err) }
    data := struct{ Canvas string }{value}
    lib := component.Library{widgets.Canvas()}
    app := tn.New("Week", 520, 350).TemplateCompiler(lib.Compile)
    const ui = `<div class="bg-white p-5">
        <ui-canvas id="visits" class="flex-1 bg-slate-100"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

`ui-canvas` binds `.Canvas` by default. Set `data=".Plot"` to use another field. Its default class is `h-36 w-full`. A custom class replaces the default, so include a height or a flex size. The underlying leaf is `<canvas id="visits" value="{{.Canvas}}"/>`. It accepts no children. Place captions, accessible values and controls alongside it.

## Geometry and updates

- Coordinates are integers measured from the upper left. Positive Y points down. Width and height are each 1 through 8192. Colors are opaque sRGB values written as `0xRRGGBB`. Choose colors explicitly for each theme.
- `Line(x, y, x2, y2, stroke, rgb)` joins two points in the scene. The stroke is 1 through 64 units wide. The view clips strokes at its edges.
- `Rect(x, y, w, h, rgb)` and `Ellipse(x, y, w, h, rgb)` fill shapes inside a positive bounding box contained in the scene. Later shapes paint over earlier ones. `Scene.Fit(w, h)` returns the uniform scale and the two centering offsets.
- To redraw, build a new scene, call `Encode`, assign the successful string to the bound field and refresh the app. Keep the control ID and key stable. A value update replaces the drawing as a whole. There is no per-shape selection, animation or pointer API.
- A frame holds at most 1,024 operations. `Encode` returns `canvas.ErrInvalid` on invalid input. Keep the old value on error to preserve a chart during editing. Sending an empty or malformed value clears the drawing. An invalid frame never displays a partial result.

## Transport and renderers

`canvas.Decode` validates an entire C1 stream up to 65,536 bytes. The header is `C1 width height`. Each following line is `kind x y a b stroke rrggbb` with decimal coordinates and six hexadecimal color digits. For `L`, the pair `a b` is the second endpoint. For `R` and `E` it is the width and height, and the stroke field is zero. Use `Encode` to generate these strings. The [mobile protocol](mobile.md) carries the string in `v` with `t` set to `canvas`.

AppKit and UIKit use Core Graphics paths and shape layers. Windows uses GDI, GTK3 uses Cairo and Android uses `android.graphics.Canvas`. Edge smoothing and subpixel rounding vary by driver. The optional `tailnative_web` preview translates validated geometry into SVG. See the [platform matrix](api.md#cross-platform-feature-matrix) for runtime coverage.
