package markdown

import (
	"strings"

	"github.com/akapril/tailnative/richtext"
)

// Each recognized span consumes its closer. An unmatched opener remains
// literal. An inner '[' stops a failed link probe so nested openers cannot
// rescan the entire tail for every byte.
func inline(s string) []richtext.Run {
	var runs []richtext.Run
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			runs = append(runs, richtext.Run{Text: text.String()})
			text.Reset()
		}
	}
	for i := 0; i < len(s); {
		if len(runs) > richtext.MaxRuns {
			break
		}
		c := s[i]
		switch c {
		case '\\':
			if i+1 < len(s) && strings.ContainsRune("\\`*_{}[]()#!+-.", rune(s[i+1])) {
				text.WriteByte(s[i+1])
				i += 2
				continue
			}
		case '!', '[':
			image := c == '!'
			start := i
			if image {
				start++
			}
			if label, dest, n := link(s[start:]); n > 0 {
				if image {
					text.WriteString(label)
				} else {
					flush()
					runs = append(runs, richtext.Run{Text: label, Link: dest})
				}
				i = start + n
				continue
			}
		case '`', '*', '_':
			if c == '_' && i > 0 && word(s[i-1]) {
				break
			}
			n := 1
			if c != '`' && i+1 < len(s) && s[i+1] == c {
				n = 2
			}
			start := i + n
			if k := strings.Index(s[start:], s[i:start]); k > 0 {
				end := start + k
				if c == '_' && end+n < len(s) && word(s[end+n]) {
					break
				}
				if c != '`' && (s[start] == ' ' || s[end-1] == ' ') {
					break
				}
				flush()
				runs = append(runs, richtext.Run{Text: s[start:end], Code: c == '`', Bold: n == 2, Emphasis: c != '`' && n == 1})
				i = end + n
				continue
			}
		}
		text.WriteByte(c)
		i++
	}
	flush()
	return runs
}

func word(b byte) bool { return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func link(s string) (label, dest string, consumed int) {
	if len(s) < 5 || s[0] != '[' {
		return
	}
	end := strings.IndexAny(s[1:], "[]\n") + 1
	if end == 0 || s[end] != ']' || end+1 >= len(s) || s[end+1] != '(' {
		return
	}
	start := end + 2
	depth := 1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '[', '\n', ' ', '\t':
			return
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				if i == start {
					return
				}
				return s[1:end], s[start:i], i + 1
			}
		}
	}
	return
}
