package tailnative

import (
	"strings"
	"testing"
)

func TestTemplateLiteralAttributes(t *testing.T) {
	value := "O'Malley & \"friends\" <3"
	h, err := New("literal", 200, 80).Headless(`<input id="name" value='{{.}}'/>`, value, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := h.Find("name").Value; got != value {
		t.Fatalf("value = %q", got)
	}
}

func TestTemplateFieldLookup(t *testing.T) {
	type key string
	type Nested struct{ Title string }
	type boxed struct{ Value any }
	for _, tt := range []struct {
		name, tpl string
		data      any
		want      string
	}{
		{"int-key", "{{.Title}}", map[int]string{1: "wrong"}, ""},
		{"string-alias", "{{.Title}}", map[key]string{"Title": "ok"}, "ok"},
		{"any-key", "{{.Title}}", map[any]string{"Title": "ok"}, "ok"},
		{"nil-embedding", "{{.Title}}", struct{ *Nested }{}, ""},
		{"value-embedding", "{{.Title}}", struct{ *Nested }{&Nested{"ok"}}, "ok"},
		{"private-string", "{{.internal}}", struct{ internal string }{"hidden"}, ""},
		{"private-map", "{{.hidden.name}}", struct{ hidden map[string]string }{map[string]string{"name": "private"}}, ""},
		{"unexported", "{{.internal}}", struct{ internal []string }{[]string{"private"}}, ""},
		{"dynamic-equality", "{{if eq .A .B}}yes{{else}}no{{end}}", struct{ A, B boxed }{boxed{[]int{1}}, boxed{[]int{1}}}, "no"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renderTemplate(tt.tpl, tt.data)
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestTemplateStructure(t *testing.T) {
	for _, tpl := range []string{
		"{{if true}}a{{else}}b{{else}}c{{end}}",
		"{{if true}}a{{else}}b{{else if true}}c{{end}}",
	} {
		if _, err := renderTemplate(tpl, nil); err == nil {
			t.Errorf("accepted %s", tpl)
		}
	}
	a := New("test", 300, 100)
	a.tpl = "{{if .}}<div/>{{end}}"
	a.data = false
	if root, err := a.renderTree(false); err == nil || root != nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("empty root: %v %v", root, err)
	}
}

func TestTemplateCyclicInterface(t *testing.T) {
	var x any
	x = &x
	got, err := renderTemplate("{{if .}}loop{{end}}{{.}}", x)
	if err != nil || got != "" {
		t.Fatalf("%q, %v", got, err)
	}
}
