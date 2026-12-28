// Package component expands reusable UI definitions into ordinary TailNative
// templates. Compile once before starting the host, then render as usual.
package component

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Definition declares a custom ui-* element. A {{@name}} reference requires
// an attribute unless Defaults provides a literal fallback. {{@slot}} and
// {{@slot.name}} insert optional child templates from the caller.
type Definition struct {
	Name     string
	Template string
	Defaults map[string]string
}

// Compile expands registered components and returns a normal TailNative
// template. Both src and defs are trusted template source. Supply user data
// later to App.Run, never by concatenating it into a template.
func Compile(src string, defs ...Definition) (string, error) {
	c := make(compiler, len(defs))
	for _, d := range defs {
		if tail, ok := strings.CutPrefix(d.Name, "ui-"); !ok || !validName(tail) {
			return "", fmt.Errorf("component: invalid name %q (expected ui-...)", d.Name)
		}
		if c[d.Name] != nil {
			return "", fmt.Errorf("component: duplicate definition <%s>", d.Name)
		}
		if strings.TrimSpace(d.Template) == "" {
			return "", fmt.Errorf("component: empty template for <%s>", d.Name)
		}
		c[d.Name] = &definition{Definition: d}
	}
	for _, d := range defs {
		if _, err := c.resolve(d.Name, 0); err != nil {
			return "", err
		}
	}
	if i := strings.Index(src, "{{@"); i >= 0 {
		name, _, _ := strings.Cut(src[i+3:], "}}")
		return "", fmt.Errorf("component: placeholder %q outside a definition", name)
	}
	if len(src) > maxSize {
		return "", fmt.Errorf("template exceeds 4 MiB")
	}
	if !strings.Contains(src, "<ui-") && !strings.Contains(src, "<slot") {
		return src, nil
	}
	return c.expand(src, 0)
}

const (
	maxDepth = 64
	maxSize  = 4 << 20
)

func validName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r >= 'a' && r <= 'z' || i > 0 && (r >= '0' && r <= '9' || r == '-') {
			continue
		}
		return false
	}
	return true
}

type compiler map[string]*definition
type definition struct {
	Definition
	visiting bool
	parts    []string // alternating literal text and parameter names
	fields   map[string]bool
}

// Resolve each definition once, independently of registration order. Expanding
// dependencies first keeps a child's placeholders out of its parent's scope.
func (c compiler) resolve(name string, depth int) (*definition, error) {
	d := c[name]
	if d == nil {
		return nil, fmt.Errorf("unknown component <%s>", name)
	}
	if d.visiting {
		return nil, fmt.Errorf("component cycle at <%s>", name)
	}
	if d.parts != nil {
		return d, nil
	}
	d.visiting = true
	body, err := c.expand(d.Template, depth)
	if err != nil {
		return nil, fmt.Errorf("component <%s>: %w", name, err)
	}
	d.visiting = false
	d.fields = make(map[string]bool)
	for {
		text, rest, ok := strings.Cut(body, "{{@")
		d.parts = append(d.parts, text)
		if !ok {
			break
		}
		key, tail, closed := strings.Cut(rest, "}}")
		if !closed || !(validName(key) || validNameAfter(key, "slot.") || validNameAfter(key, "on:")) {
			return nil, fmt.Errorf("component <%s>: invalid placeholder %q", name, key)
		}
		d.parts = append(d.parts, key)
		d.fields[key] = true
		body = tail
	}
	for key := range d.Defaults {
		if !d.fields[key] || isSlot(key) {
			return nil, fmt.Errorf("component <%s>: invalid default %q", name, key)
		}
	}
	return d, nil
}

func validNameAfter(key, prefix string) bool {
	tail, ok := strings.CutPrefix(key, prefix)
	return ok && validName(tail)
}

func isSlot(k string) bool { return k == "slot" || strings.HasPrefix(k, "slot.") }

// Callers provide XML source and can forward template actions. Defaults
// are plain text. Both can land in a differently quoted attribute.
func escapeValue(value string, source bool) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '{':
			if source && strings.HasPrefix(value[i:], "{{") {
				// expand has already checked that every action is closed.
				end := i + 2 + strings.Index(value[i+2:], "}}") + 2
				out.WriteString(value[i:end])
				i = end - 1
			} else {
				out.WriteString("&#123;")
			}
		case '}':
			out.WriteString("&#125;")
		case '"':
			out.WriteString("&quot;")
		case '\'':
			out.WriteString("&apos;")
		case '<':
			out.WriteString("&lt;")
		case '>':
			out.WriteString("&gt;")
		case '&':
			if source {
				out.WriteByte('&')
			} else {
				out.WriteString("&amp;")
			}
		default:
			out.WriteByte(value[i])
		}
	}
	return out.String()
}

func (d *definition) apply(dst *strings.Builder, props map[string]string) error {
	for key := range props {
		if !d.fields[key] {
			return fmt.Errorf("unknown attribute or slot %q", key)
		}
	}
	for i, s := range d.parts {
		if i%2 == 1 {
			key := s
			val, ok := props[key]
			if !ok && !isSlot(key) {
				fallback, exists := d.Defaults[key]
				if !exists {
					return fmt.Errorf("missing required attribute %q", key)
				}
				val = escapeValue(fallback, false)
			}
			s = val
		}
		if err := appendSource(dst, s); err != nil {
			return err
		}
	}
	return nil
}

// Read only component boundaries from XML. Copy the original source between
// them verbatim so native tags, whitespace, comments and control flow survive.
type source struct {
	*xml.Decoder
	src, masked string
	defs        compiler
}

func (c compiler) expand(src string, depth int) (string, error) {
	if depth > maxDepth {
		return "", fmt.Errorf("component nesting exceeds %d", maxDepth)
	}
	if len(src) > maxSize {
		return "", fmt.Errorf("template exceeds 4 MiB")
	}
	// XML cannot parse conditions between native attributes or quoted
	// comparisons inside a value. Hide actions without changing byte offsets.
	masked := src
	if strings.Contains(src, "{{") {
		buf := []byte(src)
		for start := 0; start < len(src); {
			i := strings.Index(src[start:], "{{")
			if i < 0 {
				break
			}
			i += start
			end := strings.Index(src[i+2:], "}}")
			if end < 0 {
				return "", fmt.Errorf("unclosed template action at byte %d", i)
			}
			start = i + end + 4
			for j := i; j < start; j++ {
				buf[j] = 'x'
			}
		}
		masked = string(buf)
	}
	d := xml.NewDecoder(strings.NewReader(masked))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	p := source{d, src, masked, c}
	return p.body("", nil, depth)
}

func appendSource(out *strings.Builder, s string) error {
	if len(s) > maxSize-out.Len() {
		return fmt.Errorf("expanded template exceeds 4 MiB")
	}
	out.WriteString(s)
	return nil
}

func (p *source) body(until string, props map[string]string, depth int) (string, error) {
	if depth > maxDepth {
		return "", fmt.Errorf("component nesting exceeds %d", maxDepth)
	}
	var out strings.Builder
	var native []string
	last := int(p.InputOffset())
	for {
		start := int(p.InputOffset())
		tok, err := p.RawToken()
		if err == io.EOF && until == "" {
			if err := appendSource(&out, p.src[last:]); err != nil {
				return "", err
			}
			break
		}
		if err == io.EOF {
			return "", fmt.Errorf("unclosed <%s>", until)
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if name != "slot" && !strings.HasPrefix(name, "ui-") {
				if !void(name) {
					native = append(native, name)
				}
				continue
			}
			if err := appendSource(&out, p.src[last:start]); err != nil {
				return "", err
			}
			if name == "slot" {
				if props == nil || len(native) != 0 {
					return "", fmt.Errorf("slot must be a direct child of a component")
				}
				if len(t.Attr) != 1 || t.Attr[0].Name.Space != "" || t.Attr[0].Name.Local != "name" || !validName(t.Attr[0].Value) || strings.Contains(p.src[start:p.InputOffset()], "{{") {
					return "", fmt.Errorf("slot requires a literal name")
				}
				key := "slot." + t.Attr[0].Value
				if _, ok := props[key]; ok {
					return "", fmt.Errorf("duplicate %s", key)
				}
				content, err := p.body(name, nil, depth+1)
				if err != nil {
					return "", err
				}
				props[key] = content
			} else if err := p.call(&out, t, start, depth+1); err != nil {
				return "", fmt.Errorf("<%s> at byte %d: %w", name, start, err)
			}
			last = int(p.InputOffset())
		case xml.EndElement:
			name := t.Name.Local
			if void(name) {
				continue
			}
			if n := len(native); n > 0 && native[n-1] == name {
				native = native[:n-1]
				continue
			}
			if name != until || len(native) != 0 {
				return "", fmt.Errorf("unexpected </%s>", name)
			}
			if err := appendSource(&out, p.src[last:start]); err != nil {
				return "", err
			}
			return out.String(), nil
		}
	}
	if len(native) > 0 {
		return "", fmt.Errorf("unclosed <%s>", native[len(native)-1])
	}
	return out.String(), nil
}

func void(name string) bool {
	for _, s := range xml.HTMLAutoClose {
		if name == s {
			return true
		}
	}
	return false
}

func (p *source) call(dst *strings.Builder, t xml.StartElement, start, depth int) error {
	d, err := p.defs.resolve(t.Name.Local, depth)
	if err != nil {
		return err
	}
	props := make(map[string]string, len(t.Attr))
	for _, a := range t.Attr {
		k := a.Name.Local
		if a.Name.Space != "" {
			k = a.Name.Space + ":" + k
		}
		if _, ok := props[k]; ok || isSlot(k) {
			return fmt.Errorf("duplicate or reserved attribute %q", k)
		}
		// RawToken already parsed the names. Locate each quoted value in
		// the original start tag, before XML decodes entities such as &#123;.
		end := int(p.InputOffset())
		raw := p.masked[start:end]
		left := strings.IndexAny(raw, "'\"")
		if left < 0 || strings.Count(raw[:left], "=") != 1 {
			return fmt.Errorf("quote the value for %q", k)
		}
		right := strings.IndexByte(raw[left+1:], raw[left])
		if right < 0 {
			return fmt.Errorf("unclosed value for %q", k)
		}
		offset := start + left + 1
		props[k] = escapeValue(p.src[offset:offset+right], true)
		start = offset + right + 1
	}
	body, err := p.body(t.Name.Local, props, depth)
	if err != nil {
		return err
	}
	if strings.TrimSpace(body) != "" {
		props["slot"] = body
	}
	return d.apply(dst, props)
}

// Library groups component definitions for repeated compilation.
type Library []Definition

// Compile expands src with this library.
func (l Library) Compile(src string) (string, error) { return Compile(src, l...) }
