package tailnative

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// renderTemplate evaluates a lightweight Go-like template subset with zero
// dependency on html/template, text/template, regexp, net/url, or encoding/json.
// Supported:
//   - {{.Field}} / {{.A.B}} (XML-escaped)
//   - {{if .Cond}}...{{else}}...{{end}} and {{if not .Cond}}...{{end}}
//   - {{range .Slice}}...{{end}}
func renderTemplate(tpl string, data any) (string, error) {
	out, _, err := evalTpl(tpl, reflect.ValueOf(data), false)
	return out, err
}

func escapeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func evalTpl(src string, ctx reflect.Value, stopAtBlock bool) (string, int, error) {
	var out strings.Builder
	i := 0
	for i < len(src) {
		open := strings.Index(src[i:], "{{")
		if open < 0 {
			out.WriteString(src[i:])
			return out.String(), len(src), nil
		}
		out.WriteString(src[i : i+open])
		start := i + open
		closeIdx := strings.Index(src[start+2:], "}}")
		if closeIdx < 0 {
			return "", 0, fmt.Errorf("unclosed template action at %d", start)
		}
		expr := strings.TrimSpace(src[start+2 : start+2+closeIdx])
		after := start + 2 + closeIdx + 2

		switch {
		case expr == "else" || expr == "end":
			if stopAtBlock {
				return out.String(), start, nil
			}
			return "", 0, fmt.Errorf("unexpected {{%s}}", expr)

		case strings.HasPrefix(expr, "if "):
			condStr := strings.TrimSpace(expr[3:])
			neg := false
			if strings.HasPrefix(condStr, "not ") {
				neg = true
				condStr = strings.TrimSpace(condStr[4:])
			}
			cond := isTruthy(lookupField(ctx, condStr))
			if neg {
				cond = !cond
			}
			trueBody, trueEnd, elseEnd, endAfter, err := splitIfBlock(src, after)
			if err != nil {
				return "", 0, err
			}
			if cond {
				s, _, err := evalTpl(trueBody, ctx, false)
				if err != nil {
					return "", 0, err
				}
				out.WriteString(s)
			} else if elseEnd >= 0 {
				falseBody := src[trueEnd:elseEnd]
				s, _, err := evalTpl(falseBody, ctx, false)
				if err != nil {
					return "", 0, err
				}
				out.WriteString(s)
			}
			i = endAfter

		case strings.HasPrefix(expr, "range "):
			path := strings.TrimSpace(expr[6:])
			body, endAfter, err := findMatchingEnd(src, after)
			if err != nil {
				return "", 0, err
			}
			val := deref(lookupField(ctx, path))
			if val.IsValid() && (val.Kind() == reflect.Slice || val.Kind() == reflect.Array) {
				for idx := 0; idx < val.Len(); idx++ {
					s, _, err := evalTpl(body, val.Index(idx), false)
					if err != nil {
						return "", 0, err
					}
					out.WriteString(s)
				}
			}
			i = endAfter

		default:
			val := lookupField(ctx, expr)
			out.WriteString(escapeText(formatValue(val)))
			i = after
		}
	}
	return out.String(), i, nil
}

func splitIfBlock(src string, start int) (trueBody string, falseStart, falseEnd, endAfter int, err error) {
	depth := 1
	elsePos := -1
	elseAfter := -1
	i := start
	for i < len(src) {
		open := strings.Index(src[i:], "{{")
		if open < 0 {
			break
		}
		tagStart := i + open
		closeIdx := strings.Index(src[tagStart+2:], "}}")
		if closeIdx < 0 {
			return "", -1, -1, 0, fmt.Errorf("unclosed action in if block")
		}
		expr := strings.TrimSpace(src[tagStart+2 : tagStart+2+closeIdx])
		tagAfter := tagStart + 2 + closeIdx + 2
		switch {
		case strings.HasPrefix(expr, "if ") || strings.HasPrefix(expr, "range "):
			depth++
		case expr == "else" && depth == 1 && elsePos < 0:
			elsePos = tagStart
			elseAfter = tagAfter
		case expr == "end":
			depth--
			if depth == 0 {
				if elsePos >= 0 {
					return src[start:elsePos], elseAfter, tagStart, tagAfter, nil
				}
				return src[start:tagStart], -1, -1, tagAfter, nil
			}
		}
		i = tagAfter
	}
	return "", -1, -1, 0, fmt.Errorf("unclosed {{if}} block")
}

func findMatchingEnd(src string, start int) (string, int, error) {
	depth := 1
	i := start
	for i < len(src) {
		open := strings.Index(src[i:], "{{")
		if open < 0 {
			break
		}
		tagStart := i + open
		closeIdx := strings.Index(src[tagStart+2:], "}}")
		if closeIdx < 0 {
			return "", 0, fmt.Errorf("unclosed action in range block")
		}
		expr := strings.TrimSpace(src[tagStart+2 : tagStart+2+closeIdx])
		tagAfter := tagStart + 2 + closeIdx + 2
		switch {
		case strings.HasPrefix(expr, "if ") || strings.HasPrefix(expr, "range "):
			depth++
		case expr == "end":
			depth--
			if depth == 0 {
				return src[start:tagStart], tagAfter, nil
			}
		}
		i = tagAfter
	}
	return "", 0, fmt.Errorf("unclosed {{range}} block")
}

func deref(v reflect.Value) reflect.Value {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	return v
}

func lookupField(ctx reflect.Value, path string) reflect.Value {
	if path == "." {
		return ctx
	}
	path = strings.TrimPrefix(path, ".")
	cur := ctx
	for _, part := range strings.Split(path, ".") {
		if part == "" {
			continue
		}
		cur = deref(cur)
		if !cur.IsValid() {
			return reflect.Value{}
		}
		switch cur.Kind() {
		case reflect.Struct:
			cur = cur.FieldByName(part)
		case reflect.Map:
			cur = cur.MapIndex(reflect.ValueOf(part))
		default:
			return reflect.Value{}
		}
	}
	return cur
}

func isTruthy(v reflect.Value) bool {
	v = deref(v)
	if !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.String:
		return v.Len() > 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return v.Float() != 0
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() > 0
	default:
		return true
	}
}

func formatValue(v reflect.Value) string {
	v = deref(v)
	if !v.IsValid() {
		return ""
	}
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	default:
		return fmt.Sprint(v.Interface())
	}
}
