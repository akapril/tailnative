// Package markdown turns a small Markdown subset into richtext data. It
// never evaluates templates, opens links, reads files or loads images.
package markdown

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/akapril/tailnative/richtext"
)

// Layout parses and measures a document at the requested logical width.
func Layout(source string, width int) (richtext.View, error) {
	blocks, err := Parse(source)
	if err != nil {
		return richtext.View{}, err
	}
	return richtext.Layout(blocks, width)
}

// Parse supports headings, flat lists, block quotes, rules, fenced code,
// emphasis, inline code and links. Images contribute only their alt text.
func Parse(source string) ([]richtext.Block, error) {
	if len(source) > richtext.MaxBytes || !utf8.ValidString(source) || strings.IndexByte(source, 0) >= 0 {
		return nil, fmt.Errorf("markdown: expected UTF-8 text up to %d bytes without NUL", richtext.MaxBytes)
	}
	source = strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(source, "\n")
	var out []richtext.Block
	runs := 0
	for i := 0; i < len(lines); {
		raw := lines[i]
		line := strings.TrimSpace(raw)
		i++
		if line == "" {
			continue
		}
		if len(out) >= richtext.MaxBlocks {
			return nil, fmt.Errorf("markdown: too many blocks")
		}
		b, text := classify(line)
		switch b.Kind {
		case richtext.CodeBlock:
			fence := line[:3]
			start := i
			for i < len(lines) && strings.TrimSpace(lines[i]) != fence {
				i++
			}
			b.Runs = []richtext.Run{{Text: strings.Join(lines[start:i], "\n"), Code: true}}
			i++
		case richtext.Rule:
		default:
			if b.Kind == richtext.Paragraph {
				var paragraph strings.Builder
				paragraph.WriteString(text)
				for i < len(lines) {
					next := strings.TrimSpace(lines[i])
					kind, _ := classify(next)
					if next == "" || kind.Kind != richtext.Paragraph {
						break
					}
					if strings.HasSuffix(lines[i-1], "  ") {
						paragraph.WriteByte('\n')
					} else {
						paragraph.WriteByte(' ')
					}
					paragraph.WriteString(next)
					i++
				}
				text = paragraph.String()
			}
			b.Runs = inline(text)
		}
		runs += len(b.Runs)
		if runs > richtext.MaxRuns {
			return nil, fmt.Errorf("markdown: too many styled runs")
		}
		out = append(out, b)
	}
	if err := richtext.Validate(out); err != nil {
		return nil, err
	}
	return out, nil
}

func classify(s string) (richtext.Block, string) {
	var b richtext.Block
	switch {
	case strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~"):
		b.Kind = richtext.CodeBlock
	case s == "---" || s == "***" || s == "___":
		b.Kind = richtext.Rule
	case strings.HasPrefix(s, ">"):
		b.Kind = richtext.Quote
		s = strings.TrimSpace(s[1:])
	case strings.HasPrefix(s, "#"):
		n := len(s) - len(strings.TrimLeft(s, "#"))
		if n <= 6 && n < len(s) && s[n] == ' ' {
			b.Kind, b.Level = richtext.Heading, n
			s = strings.TrimSpace(s[n:])
		}
	case len(s) >= 2 && s[1] == ' ' && strings.IndexByte("-*+", s[0]) >= 0:
		b.Kind, b.Marker = richtext.ListItem, "•"
		s = strings.TrimSpace(s[2:])
	default:
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i > 0 && i <= 4 && i+1 < len(s) && (s[i] == '.' || s[i] == ')') && s[i+1] == ' ' {
			b.Kind, b.Marker = richtext.ListItem, s[:i+1]
			s = strings.TrimSpace(s[i+1:])
		}
	}
	return b, s
}
