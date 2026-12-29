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
//   - {{.Field}} / {{.A.B}} / {{.}} (XML-escaped)
//   - {{if [not] .Cond}}...{{else if ...}}...{{else}}...{{end}}
//   - {{if eq .A .B}} / {{if ne .A .B}} (fields, quoted strings, ints, floats, bools)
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
		case '\'':
			b.WriteString("&apos;")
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
		case expr == "else" || expr == "end" || strings.HasPrefix(expr, "else if "):
			if stopAtBlock {
				return out.String(), start, nil
			}
			return "", 0, fmt.Errorf("unexpected {{%s}}", expr)

		case strings.HasPrefix(expr, "if "):
			branches, endAfter, err := splitIfBranches(src, strings.TrimSpace(expr[3:]), after)
			if err != nil {
				return "", 0, err
			}
			for _, br := range branches {
				matched := br.cond == ""
				if !matched {
					var err error
					matched, err = evalCond(br.cond, ctx)
					if err != nil {
						return "", 0, err
					}
				}
				if matched {
					s, _, err := evalTpl(br.body, ctx, false)
					if err != nil {
						return "", 0, err
					}
					out.WriteString(s)
					break
				}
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

type ifBranch struct {
	cond string // empty for {{else}}
	body string
}

func splitIfBranches(src, firstCond string, start int) ([]ifBranch, int, error) {
	var branches []ifBranch
	curCond := firstCond
	bodyStart := start
	seenElse := false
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
			return nil, 0, fmt.Errorf("unclosed action in if block")
		}
		expr := strings.TrimSpace(src[tagStart+2 : tagStart+2+closeIdx])
		tagAfter := tagStart + 2 + closeIdx + 2
		switch {
		case strings.HasPrefix(expr, "if ") || strings.HasPrefix(expr, "range "):
			depth++
		case depth == 1 && seenElse && (expr == "else" || strings.HasPrefix(expr, "else if ")):
			return nil, 0, fmt.Errorf("unexpected {{%s}} after {{else}}", expr)
		case expr == "else" && depth == 1:
			branches = append(branches, ifBranch{cond: curCond, body: src[bodyStart:tagStart]})
			curCond = ""
			bodyStart = tagAfter
			seenElse = true
		case strings.HasPrefix(expr, "else if ") && depth == 1:
			branches = append(branches, ifBranch{cond: curCond, body: src[bodyStart:tagStart]})
			curCond = strings.TrimSpace(expr[8:])
			bodyStart = tagAfter
		case expr == "end":
			depth--
			if depth == 0 {
				branches = append(branches, ifBranch{cond: curCond, body: src[bodyStart:tagStart]})
				return branches, tagAfter, nil
			}
		}
		i = tagAfter
	}
	return nil, 0, fmt.Errorf("unclosed {{if}} block")
}

func evalCond(expr string, ctx reflect.Value) (bool, error) {
	expr = strings.TrimSpace(expr)
	neg := false
	if strings.HasPrefix(expr, "not ") {
		neg = true
		expr = strings.TrimSpace(expr[4:])
	}
	var res bool
	switch {
	case strings.HasPrefix(expr, "eq ") || strings.HasPrefix(expr, "ne "):
		op := expr[:2]
		args, err := splitTplArgs(expr[3:])
		if err != nil {
			return false, err
		}
		if len(args) != 2 {
			return false, fmt.Errorf("%s expects 2 arguments, got %d", op, len(args))
		}
		eq := valuesEqual(evalArg(args[0], ctx), evalArg(args[1], ctx))
		if op == "eq" {
			res = eq
		} else {
			res = !eq
		}
	default:
		res = isTruthy(evalArg(expr, ctx))
	}
	if neg {
		return !res, nil
	}
	return res, nil
}

func splitTplArgs(s string) ([]string, error) {
	var args []string
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' || s[i] == '\'' {
			q := s[i]
			start := i
			i++
			escaped := false
			for i < len(s) {
				ch := s[i]
				if escaped {
					escaped = false
				} else if ch == '\\' {
					escaped = true
				} else if ch == q {
					i++
					goto doneQuote
				}
				i++
			}
			return nil, fmt.Errorf("unclosed string literal in template expression")
		doneQuote:
			args = append(args, s[start:i])
			continue
		}
		start := i
		for i < len(s) && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		args = append(args, s[start:i])
	}
	return args, nil
}

func evalArg(tok string, ctx reflect.Value) reflect.Value {
	tok = strings.TrimSpace(tok)
	if len(tok) >= 2 && ((tok[0] == '"' && tok[len(tok)-1] == '"') || (tok[0] == '\'' && tok[len(tok)-1] == '\'')) {
		var b strings.Builder
		inner := tok[1 : len(tok)-1]
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\\' && i+1 < len(inner) {
				i++
			}
			b.WriteByte(inner[i])
		}
		return reflect.ValueOf(b.String())
	}
	switch tok {
	case "true":
		return reflect.ValueOf(true)
	case "false":
		return reflect.ValueOf(false)
	case "nil":
		return reflect.Value{}
	}
	if n, err := strconv.ParseInt(tok, 10, 64); err == nil {
		return reflect.ValueOf(n)
	}
	if f, err := strconv.ParseFloat(tok, 64); err == nil {
		return reflect.ValueOf(f)
	}
	return lookupField(ctx, tok)
}

func valuesEqual(a, b reflect.Value) bool {
	a = deref(a)
	b = deref(b)
	if !a.IsValid() || !b.IsValid() {
		return !a.IsValid() && !b.IsValid()
	}
	if a.Kind() == reflect.String && b.Kind() == reflect.String {
		return a.String() == b.String()
	}
	if a.Kind() == reflect.Bool && b.Kind() == reflect.Bool {
		return a.Bool() == b.Bool()
	}
	if isIntKind(a.Kind()) && isIntKind(b.Kind()) {
		return a.Int() == b.Int()
	}
	if isUintKind(a.Kind()) && isUintKind(b.Kind()) {
		return a.Uint() == b.Uint()
	}
	if isNumberKind(a.Kind()) && isNumberKind(b.Kind()) {
		return toFloat64(a) == toFloat64(b)
	}
	if a.Type() == b.Type() && a.Comparable() && b.Comparable() {
		return a.Equal(b)
	}
	return false
}

func isIntKind(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Int64
}

func isUintKind(k reflect.Kind) bool {
	return k >= reflect.Uint && k <= reflect.Uint64
}

func isNumberKind(k reflect.Kind) bool {
	return isIntKind(k) || isUintKind(k) || k == reflect.Float32 || k == reflect.Float64
}

func toFloat64(v reflect.Value) float64 {
	switch {
	case isIntKind(v.Kind()):
		return float64(v.Int())
	case isUintKind(v.Kind()):
		return float64(v.Uint())
	default:
		return v.Float()
	}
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
	// A pointer can lead back to the interface that contains it. Check
	// for cycles without allocating a visited set for ordinary fields.
	slow := v
	for hops := 0; v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface); hops++ {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
		if hops%2 == 1 {
			slow = slow.Elem()
			if v == slow {
				return reflect.Value{}
			}
		}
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
			field, ok := cur.Type().FieldByName(part)
			if !ok || !field.IsExported() {
				return reflect.Value{}
			}
			// A promoted field may sit behind a nil embedded pointer.
			cur, _ = cur.FieldByIndexErr(field.Index)
		case reflect.Map:
			key := reflect.ValueOf(part)
			t := cur.Type().Key()
			if t.Kind() == reflect.String {
				if key.Type() != t {
					key = key.Convert(t)
				}
			} else if !key.Type().AssignableTo(t) {
				return reflect.Value{}
			}
			cur = cur.MapIndex(key)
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
		if !v.CanInterface() {
			return ""
		}
		return fmt.Sprint(v.Interface())
	}
}
