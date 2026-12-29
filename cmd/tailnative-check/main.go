// Command tailnative-check statically inspects TailNative app directories for
// unbalanced template blocks, unsupported HTML tags, malformed markup, and
// unregistered on:* event handlers. Built-in widgets are expanded by default.
// Use -components with a JSON array of additional component.Definition values.
// Without directory arguments it checks the current directory, or the examples
// when invoked at the TailNative module root. Pass . to inspect the root itself.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

var allowedTags = map[string]bool{
	"div": true, "section": true,
	"h1": true, "h2": true, "h3": true, "p": true, "span": true, "label": true,
	"input": true, "textarea": true, "button": true,
	"checkbox": true, "toggle": true, "select": true,
	"progress": true, "img": true, "canvas": true,
}

var (
	tplExprRe       = regexp.MustCompile(`\{\{[^}]*\}\}`)
	stageCoordRe    = regexp.MustCompile(`(?i)(\s[xy]\s*=\s*)(?:"\{\{[^}]*\}\}"|'\{\{[^}]*\}\}')`)
	fmtAttrRe       = regexp.MustCompile(`\s+%[sdvq]([\s>])`)
	frameworkModule = regexp.MustCompile(`(?m)^[ \t]*module[ \t]+github\.com/akapril/tailnative[ \t]*(//.*)?\r?$`)
)

type finding struct {
	file string
	msg  string
}

func main() {
	path := flag.String("components", "", "JSON file with additional ui-* definitions (array of name, template, optional defaults)")
	flag.Parse()
	defs, err := loadComponents(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tailnative-check: %s: %v\n", *path, err)
		os.Exit(1)
	}
	dirs, err := checkTargets(flag.Args())
	if err != nil {
		fmt.Fprintf(os.Stderr, "tailnative-check: %v\n", err)
		os.Exit(1)
	}
	var all []finding
	for _, dir := range dirs {
		fs, err := checkDir(dir, defs...)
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

func checkTargets(args []string) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil || !frameworkModule.Match(mod) {
		return []string{"."}, nil
	}
	entries, err := os.ReadDir("examples")
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join("examples", e.Name())
		files, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			if isSource(file) {
				dirs = append(dirs, dir)
				break
			}
		}
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no example sources found in examples/")
	}
	return dirs, nil
}

func isSource(e os.DirEntry) bool {
	name := e.Name()
	return !e.IsDir() && ((strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")) ||
		(strings.HasSuffix(name, ".html") && !strings.HasSuffix(name, ".component.html")))
}

func loadComponents(path string) ([]component.Definition, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var defs []component.Definition
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&defs); err != nil {
		return nil, err
	}
	if len(defs) == 0 || dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("expected one non-empty JSON array of components")
	}
	// Check all definitions, including unused ones and collisions with built-ins.
	if _, err := component.Compile("", append(widgets.All(), defs...)...); err != nil {
		return nil, err
	}
	return defs, nil
}

func checkDir(dir string, defs ...component.Definition) ([]finding, error) {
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
		if !isSource(e) {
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
				if err == nil && !strings.Contains(val, "{{@") && looksLikeTemplate(val) {
					templates = append(templates, tplSource{file: full, src: val})
				}
			}
			return true
		})
	}

	var out []finding
	for _, tpl := range templates {
		out = append(out, checkTemplate(tpl.file, tpl.src, handlers, defs...)...)
	}
	return out, nil
}

func looksLikeTemplate(s string) bool {
	return strings.Contains(s, "<ui-") || strings.Contains(s, "<canvas") ||
		strings.Contains(s, "<div") || strings.Contains(s, "<section") ||
		strings.Contains(s, "on:click=") || strings.Contains(s, "on:change=") ||
		strings.Contains(s, "on:toggle=") || strings.Contains(s, "on:submit=")
}

func checkTemplate(file, src string, handlers map[string]bool, defs ...component.Definition) []finding {
	if strings.Contains(src, "<ui-") {
		// A standalone fmt.Sprintf attribute is not valid markup until formatted.
		src = fmtAttrRe.ReplaceAllString(src, " $1")
		expanded, err := component.Compile(src, append(widgets.All(), defs...)...)
		if err != nil {
			return []finding{{file: file, msg: err.Error()}}
		}
		src = expanded
	}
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
	// Only a fully dynamic x or y attribute needs a numeric placeholder.
	// Keep literal values and suffixes intact for ParseHTML's range checks.
	sanitized := stageCoordRe.ReplaceAllString(src, `$1"0"`)
	sanitized = tplExprRe.ReplaceAllString(sanitized, " ")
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
			// A document with no link handler emits disabled link buttons.
			if ev == "click" && name == "" && n.Tag == "button" && n.Type == "rich-link" {
				continue
			}
			// DragHandle and SortableList can omit hover feedback entirely.
			if ev == "dragover" && name == "" && n.Tag == "div" && n.Type == "drag-source" {
				continue
			}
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
