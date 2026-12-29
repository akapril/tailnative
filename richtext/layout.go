// Package richtext lays out styled text in rows of native controls.
package richtext

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	tn "github.com/akapril/tailnative"
)

const (
	MaxBytes  = 64 << 10
	MaxBlocks = 512
	MaxRuns   = 2048
	MaxLines  = 1024
	MaxParts  = 4096
)

type Kind string

const (
	Paragraph Kind = ""
	Heading   Kind = "heading"
	ListItem  Kind = "item"
	Quote     Kind = "quote"
	CodeBlock Kind = "code"
	Image     Kind = "image"
	Rule      Kind = "rule"
)

// Run styles literal text. Link is opaque application data.
type Run struct {
	Text, Link           string
	Bold, Emphasis, Code bool
}

// Block is a paragraph by default. Only trusted application code should
// supply local image paths. A zero image height defaults to 160 units.
type Block struct {
	Kind   Kind
	Runs   []Run
	Level  int
	Marker string
	Src    string
	Height int
}

// View is the immutable layout snapshot used by both document widgets.
type View struct {
	Width, Height int
	Lines         []Line
}

// Line reserves Before units of space above its content. Inset includes
// the list marker or left padding. Indices start at one.
type Line struct {
	Index, Height, Before, Inset int
	Marker, Src                  string
	Quote, Pre, Rule             bool
	Parts                        []Part
}

// Part is a single native label or button. LinkIndex is unique per button,
// including wrapped fragments of a single long link.
type Part struct {
	Run
	Pre                   bool
	Index, LinkIndex      int
	Width, Height, Indent int
	Size                  string
}

// Validate checks a document without measuring text or opening files.
func Validate(blocks []Block) error {
	if len(blocks) > MaxBlocks {
		return fmt.Errorf("richtext: more than %d blocks", MaxBlocks)
	}
	bytes, runs := 0, 0
	valid := func(text string) bool {
		bytes += len(text)
		if bytes > MaxBytes || !utf8.ValidString(text) {
			return false
		}
		for _, r := range text {
			if r < 0x20 && r != '\t' && r != '\r' && r != '\n' || r == '\ufffe' || r == '\uffff' {
				return false
			}
		}
		return true
	}
	for i, b := range blocks {
		runs += len(b.Runs)
		if runs > MaxRuns {
			return fmt.Errorf("richtext: more than %d runs", MaxRuns)
		}
		if !valid(b.Src) || !valid(b.Marker) || utf8.RuneCountInString(b.Marker) > 6 || strings.ContainsAny(b.Marker, "\r\n\t") {
			return fmt.Errorf("richtext: invalid block data or size limit at %d", i)
		}
		switch b.Kind {
		case Paragraph, ListItem, Quote, CodeBlock:
		case Heading:
			if b.Level < 1 || b.Level > 6 {
				return fmt.Errorf("richtext: heading level must be 1 through 6")
			}
		case Image:
			if !localPath(b.Src) || b.Height < 0 || b.Height > 4096 || len(b.Runs) > 0 {
				return fmt.Errorf("richtext: expected a local image path and height in 0..4096")
			}
		case Rule:
			if len(b.Runs) > 0 {
				return fmt.Errorf("richtext: rules cannot contain text")
			}
		default:
			return fmt.Errorf("richtext: unknown block %q", b.Kind)
		}
		for _, r := range b.Runs {
			if !valid(r.Text) || len(r.Link) > 2048 || strings.ContainsAny(r.Link, "\r\n\t") || !valid(r.Link) {
				return fmt.Errorf("richtext: invalid text, link or size limit at block %d", i)
			}
		}
	}
	return nil
}

func localPath(path string) bool {
	p := strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")
	if p == "" || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\r\n\t") {
		return false
	}
	if len(p) >= 3 && p[1:3] == ":/" && (p[0] >= 'A' && p[0] <= 'Z' || p[0] >= 'a' && p[0] <= 'z') {
		p = p[2:]
	}
	return !strings.Contains(p, ":") && !strings.HasPrefix(p, "//")
}

// Layout uses TailNative's current text measurer. Call on the UI goroutine
// when using native fonts. It returns no partial view on a validation error.
func Layout(blocks []Block, width int) (View, error) {
	if width < 96 || width > 4096 {
		return View{}, fmt.Errorf("richtext: width must be in 96..4096")
	}
	if err := Validate(blocks); err != nil {
		return View{}, err
	}
	s := layout{view: View{Width: width}}
	for _, b := range blocks {
		if err := s.block(b); err != nil {
			return View{}, err
		}
	}
	return s.view, nil
}

type layout struct {
	view                      View
	line                      Line
	parts, links, used, limit int
}

func (s *layout) finish() error {
	if len(s.view.Lines) >= MaxLines {
		return fmt.Errorf("richtext: more than %d lines", MaxLines)
	}
	s.line.Index = len(s.view.Lines) + 1
	s.view.Height += s.line.Height + s.line.Before
	s.view.Lines = append(s.view.Lines, s.line)
	s.line.Parts = nil
	s.line.Marker = ""
	s.line.Before = 0
	s.used = 0
	return nil
}

func (s *layout) block(b Block) error {
	s.line = Line{Height: 26}
	l := &s.line
	if len(s.view.Lines) > 0 {
		l.Before = 10
	}
	s.limit = s.view.Width
	size, class := 14.0, "text-base"
	switch b.Kind {
	case Heading:
		size = []float64{24, 20, 17, 14, 14, 14}[b.Level-1]
		class = []string{"text-2xl", "text-xl", "text-lg", "text-base", "text-base", "text-base"}[b.Level-1]
		l.Height = int(size) + 12
		if l.Before > 0 {
			l.Before = 16
		}
	case ListItem:
		l.Marker = b.Marker
		if l.Marker == "" {
			l.Marker = "•"
		}
		l.Inset = min(s.limit/2, max(24, 10+advance(l.Marker, 14, 600, false)))
		l.Before = min(l.Before, 4)
	case Quote:
		l.Quote = true
		l.Inset = 14
		s.limit -= 10
		l.Height = 28
	case CodeBlock:
		l.Pre = true
		l.Inset = 12
		s.limit -= 12
		l.Height = 23
	case Image:
		l.Src, l.Height = b.Src, b.Height
		if l.Height == 0 {
			l.Height = 160
		}
		return s.finish()
	case Rule:
		l.Rule, l.Height = true, 1
		return s.finish()
	}
	s.limit -= l.Inset
	for _, r := range b.Runs {
		r.Bold = r.Bold || b.Kind == Heading
		r.Code = r.Code || l.Pre
		if err := s.run(r, size, class); err != nil {
			return err
		}
	}
	return s.finish()
}

func advance(text string, size float64, weight int, mono bool) int {
	if text == "" {
		return 0
	}
	w := tn.MeasureText(text, size, weight, mono, 0).Width
	if w <= 0 || math.IsNaN(w) {
		return 1
	}
	return int(math.Ceil(min(w, 1e6)))
}

func (s *layout) run(r Run, size float64, class string) error {
	weight, pad := 400, 5
	if r.Emphasis || r.Link != "" {
		weight = 600
	}
	if r.Bold {
		weight = 700
	}
	if r.Code {
		size, class = 12.5, "text-sm"
		if !s.line.Pre {
			pad = 12
		}
	}
	if r.Link != "" {
		pad = 16
	}
	width := func(text string) int { return advance(text, size, weight, r.Code) }
	text := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(r.Text, "\r\n", "\n"), "\r", "\n"), "\t", "    ")
	for text != "" {
		part, rest, newline := strings.Cut(text, "\n")
		text = rest
		ends := clusters(part)
		start := 0
		for len(ends) > 0 {
			avail := s.limit - s.used
			n := fit(part, start, ends, avail-pad, width)
			if n < len(ends) {
				if cut := wordBreak(part, ends, n); cut > 0 {
					n = cut
				} else if s.used > 0 {
					if err := s.finish(); err != nil {
						return err
					}
					continue
				}
			}
			// An oversized cluster occupies a line by itself.
			end := ends[max(n, 1)-1]
			chunk := part[start:end]
			if s.parts >= MaxParts {
				return fmt.Errorf("richtext: more than %d controls", MaxParts)
			}
			s.parts++
			p := Part{Run: r, Pre: s.line.Pre, Index: s.parts, Size: class, Height: int(math.Ceil(size * 1.45))}
			p.Text = chunk
			if r.Link != "" {
				s.links++
				p.LinkIndex = s.links
				p.Height = max(22, p.Height)
			}
			if r.Code && !s.line.Pre {
				p.Height = max(21, p.Height)
			}
			p.Width = min(avail, width(chunk)+pad)
			// The template parser trims leading space on labels. Keep its
			// advance separately, including indentation inside code blocks.
			trimmed := strings.TrimLeftFunc(chunk, unicode.IsSpace)
			p.Indent = min(p.Width-1, width(chunk[:len(chunk)-len(trimmed)]))
			p.Width -= p.Indent
			s.line.Parts = append(s.line.Parts, p)
			s.used += p.Indent + p.Width
			if end == len(part) {
				break
			}
			if err := s.finish(); err != nil {
				return err
			}
			ends = ends[max(n, 1):]
			// Keep offsets relative to the original string. Only the next
			// bounded prefix needs measuring, even for a very long token.
			start = end
		}
		if newline {
			if err := s.finish(); err != nil {
				return err
			}
		}
	}
	return nil
}
