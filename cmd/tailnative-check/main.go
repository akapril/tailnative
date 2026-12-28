// Command tailnative-check statically inspects TailNative app directories for
// unbalanced template blocks, unsupported HTML tags, malformed markup, and
// unregistered on:* event handlers.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/akapril/tailnative"
)

var allowedTags = map[string]bool{
	"div": true, "section": true,
	"h1": true, "h2": true, "h3": true, "p": true, "span": true, "label": true,
	"input": true, "textarea": true, "button": true,
	"checkbox": true, "toggle": true, "select": true,
	"progress": true, "img": true,
}

var (
	tplExprRe = regexp.MustCompile(`\{\{[^}]*\}\}`)
	fmtAttrRe = regexp.MustCompile(`\s+%[sdvq]([\s>])`)
)

type finding struct {
	file string
	msg  string
}

func main() {
	flag.Parse()
	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	var all []finding
	for _, dir := range dirs {
		fs, err := checkDir(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "tailnative-check: %s: %v\n", dir, err)
			os.Exit(1)
		}
		all = append(all, fs...)
	}
	if len(all) > 0 {
		for _, f := range all {
			fmt.Fprintf(os.Stderr, "%s: %s\n", f.file, f.msg)
		}
		os.Exit(1)
	}
	fmt.Printf("tailnative-check: OK (%d dir(s))\n", len(dirs))
}

func checkDir(dir string) ([]finding, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	handlers := map[string]bool{}
	type tplSource struct {
		file string
		src  string
	}
	var templates []tplSource
	fset := token.NewFileSet()

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		full := filepath.Join(dir, name)
		if strings.HasSuffix(name, ".html") {
			raw, err := os.ReadFile(full)
			if err != nil {
				return nil, err
			}
			templates = append(templates, tplSource{file: full, src: string(raw)})
			continue
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, full, nil, 0)
		if err != nil {
			return nil, err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			// Collect app.On("event", ...) registrations.
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "On" && len(call.Args) >= 2 {
					if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if ev, err := strconv.Unquote(lit.Value); err == nil && ev != "" {
							handlers[ev] = true
						}
					}
				}
			}
			// Collect inline HTML template string literals.
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				val, err := strconv.Unquote(lit.Value)
				if err == nil && looksLikeTemplate(val) {
					templates = append(templates, tplSource{file: full, src: val})
				}
			}
			return true
		})
	}

	var out []finding
	for _, tpl := range templates {
		out = append(out, checkTemplate(tpl.file, tpl.src, handlers)...)
	}
	return out, nil
}

func looksLikeTemplate(s string) bool {
	return strings.Contains(s, "<div") || strings.Contains(s, "<section") ||
		strings.Contains(s, "on:click=") || strings.Contains(s, "on:change=") ||
		strings.Contains(s, "on:toggle=") || strings.Contains(s, "on:submit=")
}

func checkTemplate(file, src string, handlers map[string]bool) []finding {
	var out []finding
	// 1. Check balanced {{if}} / {{range}} / {{end}} blocks.
	depth := 0
	for _, tok := range tplExprRe.FindAllString(src, -1) {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(tok, "{{"), "}}"))
		switch {
		case strings.HasPrefix(inner, "if ") || strings.HasPrefix(inner, "range "):
			depth++
		case inner == "end":
			depth--
			if depth < 0 {
				out = append(out, finding{file: file, msg: "unmatched {{end}}"})
				depth = 0
			}
		case inner == "else" || strings.HasPrefix(inner, "else if "):
			if depth == 0 {
				out = append(out, finding{file: file, msg: fmt.Sprintf("{{%s}} outside {{if}}/{{range}}", inner)})
			}
		}
	}
	if depth != 0 {
		out = append(out, finding{file: file, msg: fmt.Sprintf("unclosed template block (%d missing {{end}})", depth)})
	}

	// 2. Replace template expressions and standalone fmt attribute placeholders before parsing HTML.
	sanitized := tplExprRe.ReplaceAllString(src, " ")
	sanitized = fmtAttrRe.ReplaceAllString(sanitized, " $1")
	root, err := tailnative.ParseHTML(sanitized, false)
	if err != nil {
		out = append(out, finding{file: file, msg: fmt.Sprintf("HTML parse error: %v", err)})
		return out
	}
	if root == nil {
		return out
	}

	// 3. Walk tree checking tags and event handler registrations.
	var walk func(n *tailnative.Node)
	walk = func(n *tailnative.Node) {
		if n == nil {
			return
		}
		if !allowedTags[n.Tag] {
			out = append(out, finding{file: file, msg: fmt.Sprintf("unsupported tag <%s>", n.Tag)})
		}
		for ev, name := range n.Events {
			if strings.TrimSpace(name) == "" {
				out = append(out, finding{file: file, msg: fmt.Sprintf("empty handler for on:%s on <%s>", ev, n.Tag)})
				continue
			}
			if len(handlers) > 0 && !handlers[name] {
				out = append(out, finding{file: file, msg: fmt.Sprintf("unregistered handler %q for on:%s on <%s>", name, ev, n.Tag)})
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}
