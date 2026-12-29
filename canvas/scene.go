// Package canvas describes small, ordered drawings in logical coordinates.
// Native drivers draw a scene into a view with uniform scaling and centering.
package canvas

import (
	"errors"
	"strconv"
	"strings"
)

const (
	MaxSize   = 8192
	MaxOps    = 1024
	MaxStroke = 64
	maxBytes  = 65536
)

var ErrInvalid = errors.New("canvas: invalid size, operation or command stream")

// Scene uses a top-left origin. Ops are painted in order, with opaque sRGB
// colors. Construct one per chart or preview, then bind Encode's result.
type Scene struct {
	Width, Height int
	Ops           []Op
}

// Op is a line to (A, B) or a filled rectangle/ellipse with size A by B.
type Op struct {
	Kind              byte
	X, Y, A, B, Width int
	RGB               uint32
}

// Fit maps the scene into a view of the given logical size.
func (s Scene) Fit(w, h float64) (scale, ox, oy float64) {
	if s.Width <= 0 || s.Height <= 0 || w <= 0 || h <= 0 {
		return 0, 0, 0
	}
	scale = min(w/float64(s.Width), h/float64(s.Height))
	return scale, (w - scale*float64(s.Width)) / 2, (h - scale*float64(s.Height)) / 2
}

func (s *Scene) Line(x, y, x2, y2, stroke int, rgb uint32) { s.add(Op{'L', x, y, x2, y2, stroke, rgb}) }
func (s *Scene) Rect(x, y, w, h int, rgb uint32)           { s.add(Op{'R', x, y, w, h, 0, rgb}) }
func (s *Scene) Ellipse(x, y, w, h int, rgb uint32)        { s.add(Op{'E', x, y, w, h, 0, rgb}) }

func (s *Scene) add(op Op) {
	// Retain one overflow operation so Encode rejects a truncated scene.
	if len(s.Ops) <= MaxOps {
		s.Ops = append(s.Ops, op)
	}
}

func (s Scene) sizeOK() bool {
	return s.Width > 0 && s.Width <= MaxSize && s.Height > 0 && s.Height <= MaxSize
}

func (s Scene) valid(o Op) bool {
	if o.RGB > 0xffffff || o.X < 0 || o.X > s.Width || o.Y < 0 || o.Y > s.Height {
		return false
	}
	switch o.Kind {
	case 'L':
		return o.A >= 0 && o.A <= s.Width && o.B >= 0 && o.B <= s.Height && o.Width >= 1 && o.Width <= MaxStroke
	case 'R', 'E':
		return o.Width == 0 && o.A > 0 && o.A <= s.Width-o.X && o.B > 0 && o.B <= s.Height-o.Y
	}
	return false
}

// Encode validates every operation before publishing the scene.
func (s Scene) Encode() (string, error) {
	if !s.sizeOK() || len(s.Ops) > MaxOps {
		return "", ErrInvalid
	}
	b := make([]byte, 0, 12+len(s.Ops)*32)
	b = append(b, "C1 "...)
	b = strconv.AppendInt(b, int64(s.Width), 10)
	b = append(b, ' ')
	b = strconv.AppendInt(b, int64(s.Height), 10)
	const hex = "0123456789abcdef"
	for _, op := range s.Ops {
		if !s.valid(op) {
			return "", ErrInvalid
		}
		b = append(b, '\n', op.Kind)
		for _, v := range [...]int{op.X, op.Y, op.A, op.B, op.Width} {
			b = append(b, ' ')
			b = strconv.AppendInt(b, int64(v), 10)
		}
		b = append(b, ' ')
		for n := 20; n >= 0; n -= 4 {
			b = append(b, hex[(op.RGB>>n)&15])
		}
	}
	return string(b), nil
}

func number(s string) int {
	if len(s) == 0 || len(s) > 4 {
		return -1
	}
	v := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return -1
		}
		v = 10*v + int(s[i]-'0')
	}
	return v
}

// Decode parses the bounded C1 format. Errors never return partial drawings.
func Decode(value string) (Scene, error) {
	if len(value) > maxBytes || !strings.HasPrefix(value, "C1 ") {
		return Scene{}, ErrInvalid
	}
	count := strings.Count(value, "\n")
	if count > MaxOps {
		return Scene{}, ErrInvalid
	}
	header, rest, _ := strings.Cut(value[3:], "\n")
	w, h, _ := strings.Cut(header, " ")
	s := Scene{Width: number(w), Height: number(h)}
	if !s.sizeOK() {
		return Scene{}, ErrInvalid
	}
	s.Ops = make([]Op, 0, count)
	for range count {
		var row string
		row, rest, _ = strings.Cut(rest, "\n")
		if len(row) < 2 || row[1] != ' ' {
			return Scene{}, ErrInvalid
		}
		op := Op{Kind: row[0]}
		row = row[2:]
		for _, dst := range [...]*int{&op.X, &op.Y, &op.A, &op.B, &op.Width} {
			var val string
			val, row, _ = strings.Cut(row, " ")
			*dst = number(val)
		}
		if len(row) != 6 || !s.valid(op) {
			return Scene{}, ErrInvalid
		}
		color, err := strconv.ParseUint(row, 16, 24)
		if err != nil {
			return Scene{}, ErrInvalid
		}
		op.RGB = uint32(color)
		s.Ops = append(s.Ops, op)
	}
	return s, nil
}
