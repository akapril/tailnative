package codeeditor

import (
	"go/scanner"
	"go/token"
	"strings"
)

// Row holds one numbered preview line. Text is shortened only in the preview.
type Row struct {
	Number int
	Active bool
	Parts  []Part
}

// Part is a colored run. Width is a logical pixel estimate for a 12-point mono font.
type Part struct {
	Text, Kind string
	Width      int
}

const (
	plain byte = iota
	keyword
	literal
	comment
	match
)

var names = [...]string{"plain", "keyword", "literal", "comment", "match"}

func (e *Editor) rows(first, active int, highlight bool) []Row {
	from := 0
	for i := 1; i < first; i++ {
		from += strings.IndexByte(e.text[from:], '\n') + 1
	}
	rest := e.text[from:]
	var rows []Row
	end := from
	for i := first; i < first+pageSize; i++ {
		line, tail, more := strings.Cut(rest, "\n")
		end += len(line)
		rows = append(rows, Row{Number: i, Active: i == active})
		if !more || i == first+pageSize-1 {
			break
		}
		end++
		rest = tail
	}
	// Scan the prefix too, so raw strings and block comments retain their
	// colors across page boundaries. Store colors only for the visible page.
	kinds := make([]byte, end-from)
	if e.language == "go" {
		colorGo(e.text[:end], from, kinds)
	}
	if highlight {
		for j := e.at; j < min(e.at+len(e.query), end); j++ {
			kinds[j-from] = match
		}
	}
	offset := 0
	for i := range rows {
		line, _, _ := strings.Cut(e.text[from+offset:end], "\n")
		rows[i].Parts = parts(line, kinds[offset:offset+len(line)])
		offset += len(line) + 1
	}
	return rows
}

func colorGo(src string, from int, kinds []byte) {
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, len(src))
	// Incomplete source is common while typing. Never surface parser errors.
	scan.Init(file, []byte(src), func(token.Position, string) {}, scanner.ScanComments)
	for {
		pos, tok, lit := scan.Scan()
		var kind byte
		switch {
		case tok == token.EOF:
			return
		case tok == token.COMMENT:
			kind = comment
		case tok.IsKeyword():
			kind = keyword
		case tok.IsLiteral() && tok != token.IDENT:
			kind = literal
		default:
			continue
		}
		start := file.Offset(pos) - from
		for j := max(start, 0); j < min(start+len(lit), len(kinds)); j++ {
			kinds[j] = kind
		}
	}
}

// NSTextField reserves insets even for a one-character run. Charge those
// against the same row budget as the actual glyphs. Reserve the last 16
// points for an ellipsis, including for lines made of many tiny tokens.
func parts(line string, kinds []byte) []Part {
	const budget = 416
	const insets = 5
	var result []Part
	width, start := 0, 0
	for i, r := range line {
		if kinds[i] == match {
			if width > budget-88 {
				start = i
				result = append(result, Part{"…", "plain", 16})
			}
			break
		}
		if i == 0 || kinds[i] != kinds[i-1] {
			width += insets
		}
		width += cellWidth(r)
	}
	width = len(result) * 16
	var buf strings.Builder
	var current byte
	used := 0
	flush := func() {
		if used > 0 {
			result = append(result, Part{buf.String(), names[current], used})
			buf.Reset()
			used = 0
		}
	}
	for i, r := range line[start:] {
		if kind := kinds[start+i]; kind != current {
			flush()
			current = kind
		}
		w := cellWidth(r)
		if used == 0 {
			w += insets
		}
		if width+w > budget {
			flush()
			result = append(result, Part{"…", "plain", 16})
			break
		}
		if r == '\t' {
			buf.WriteString("    ")
		} else {
			buf.WriteRune(r)
		}
		used += w
		width += w
	}
	flush()
	return result
}

func cellWidth(r rune) int {
	if r == '\t' {
		return 32
	}
	if r > 127 {
		return 16
	}
	return 8
}
