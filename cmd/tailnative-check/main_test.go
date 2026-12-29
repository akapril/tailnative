package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCheckDirValidAndInvalid(t *testing.T) {
	okDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(okDir, "ui.html"), []byte(`<div class="p-4"><span>{{if .Ready}}OK{{else}}NO{{end}}</span><button on:click="go">Go</button></div>`), 0o644)
	_ = os.WriteFile(filepath.Join(okDir, "main.go"), []byte(`package main
func main() {
	var app struct{ On func(string, func()) }
	app.On("go", func() {})
}
`), 0o644)
	fs, err := checkDir(okDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("expected no findings, got %+v", fs)
	}

	badDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(badDir, "ui.html"), []byte(`<div>{{if .X}}<blink>hi</blink><button on:click="typo">Go</button></div>`), 0o644)
	_ = os.WriteFile(filepath.Join(badDir, "main.go"), []byte(`package main
func main() {
	var app struct{ On func(string, func()) }
	app.On("go", func() {})
}
`), 0o644)
	fs2, err := checkDir(badDir)
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, f := range fs2 {
		joined += f.msg + "\n"
	}
	for _, want := range []string{"unclosed template block", "unsupported tag <blink>", `unregistered handler "typo"`} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected finding containing %q, got:\n%s", want, joined)
		}
	}
}

func fixture(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestBuiltInComponents(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, "app.go", `package main
func bind() {
 app.On("submit", nil)
 app.On("samples", nil)
}
const view = "<ui-badge tone=\"{{.Tone}}\">{{.Status}}</ui-badge>"
`)
	fixture(t, dir, "ui.html", `<div>
	<toggle %s on:toggle="submit"/>
	{{if .Ready}}<ui-field label="{{.Label}}"><input value="{{.Name}}" on:submit="submit"/></ui-field>
	{{else}}<ui-empty-state title="Empty" description="Add a record">
	  <slot name="actions"><button on:click="samples">Create</button></slot>
	</ui-empty-state>{{end}}
	</div>`)
	fs, err := checkDir(dir)
	if err != nil || len(fs) > 0 {
		t.Fatalf("valid components: %v %v", fs, err)
	}
}

func TestBuiltInComponentFindings(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"unknown": {`<ui-badg/>`, "ui-badg"},
		"prop":    {`<ui-field label="Title" labell="oops"><input/></ui-field>`, "labell"},
		"named-slot-event": {`<ui-empty-state title="Empty" description="Add">
			<slot name="actions"><button on:click="typo">Create</button></slot>
			</ui-empty-state>`, `unregistered handler "typo"`},
		"slot-tag": {`<ui-field label="Title"><blink>oops</blink></ui-field>`, "blink"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			fixture(t, dir, "app.go", "package main\nfunc bind(){ app.On(\"save\", nil) }\nconst view = "+strconv.Quote(tc.src))
			fs, err := checkDir(dir)
			if err != nil || len(fs) == 0 || !strings.Contains(fs[0].msg, tc.want) || filepath.Base(fs[0].file) != "app.go" {
				t.Fatalf("want %q in app.go, got %v %v", tc.want, fs, err)
			}
		})
	}
}

func TestDeclarationsAreNotApplicationTemplates(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, "item.component.html", `<button on:click="{{@action}}">{{@slot}}</button>`)
	fixture(t, dir, "app.go", `package main
const item = "<div><ui-custom title=\"{{@title}}\"/></div>"
const view = "<div><toggle %s on:toggle=\"change\"/></div>"
func bind() { app.On("change", nil) }
`)
	fs, err := checkDir(dir)
	if err != nil || len(fs) > 0 {
		t.Fatalf("declarations and fmt placeholders: %v %v", fs, err)
	}
}

func TestCustomComponentForwardedHandler(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, "components.json", `[{"name":"ui-action","template":"<button on:click=\"{{@on:click}}\">{{@slot}}</button>"}]`)
	fixture(t, dir, "main.go", `package main
func bind() { app.On("go", nil) }
`)
	fixture(t, dir, "ui.html", `<div><ui-badge>Ready</ui-badge><ui-action on:click="go">Go</ui-action></div>`)
	if fs, err := checkDir(dir); err != nil || len(fs) != 1 || !strings.Contains(fs[0].msg, "ui-action") {
		t.Fatalf("undeclared component: %v %v", fs, err)
	}
	defs, err := loadComponents(filepath.Join(dir, "components.json"))
	if err != nil {
		t.Fatal(err)
	}
	if fs, err := checkDir(dir, defs...); err != nil || len(fs) != 0 {
		t.Fatalf("custom component with built-ins: %v %v", fs, err)
	}
	fixture(t, dir, "ui.html", `<ui-action on:click="typo">Go</ui-action>`)
	fs, err := checkDir(dir, defs...)
	if err != nil || len(fs) != 1 || !strings.Contains(fs[0].msg, `unregistered handler "typo" for on:click on <button>`) {
		t.Fatalf("expected error on expanded button: %v %v", fs, err)
	}
}

func TestInvalidComponentFiles(t *testing.T) {
	for name, src := range map[string]string{
		"empty":          "[]",
		"null":           "null",
		"unknown field":  `[{"name":"ui-x","template":"<div/>","defalts":{}}]`,
		"trailing":       `[{"name":"ui-x","template":"<div/>"}] {}`,
		"duplicate":      `[{"name":"ui-badge","template":"<div/>"}]`,
		"empty template": `[{"name":"ui-x"}]`,
		"unused default": `[{"name":"ui-x","template":"<div/>","defaults":{"bad":"1"}}]`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			fixture(t, dir, "components.json", src)
			if _, err := loadComponents(filepath.Join(dir, "components.json")); err == nil {
				t.Fatalf("accepted %s", src)
			}
		})
	}
}

func TestFrameworkTargetsCheckExampleSourcesOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	fixture(t, ".", "go.mod", "module github.com/akapril/tailnative\r\n")
	fixture(t, ".", "driver_web.go", `package tailnative
const shell = "<html><div></div></html>"`)
	for name, src := range map[string]string{
		"desktop/main.go": `package main
const ui = "<div><blink/></div>"`,
		"mobile/ui.html":           "<ui-badge>Ready</ui-badge>",
		"assets/icon.svg":          "<svg/>",
		"test/only_test.go":        "package test",
		"defs/item.component.html": "<div>{{@slot}}</div>",
	} {
		path := filepath.Join("examples", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		fixture(t, ".", path, src)
	}
	dirs, err := checkTargets(nil)
	if err != nil || len(dirs) != 2 || dirs[0] != filepath.Join("examples", "desktop") || dirs[1] != filepath.Join("examples", "mobile") {
		t.Fatalf("expected desktop and mobile examples, got %v %v", dirs, err)
	}
	if fs, err := checkDir(dirs[0]); err != nil || len(fs) != 1 || !strings.Contains(fs[0].msg, "blink") {
		t.Fatalf("inline example template skipped: %v %v", fs, err)
	}
	dirs, err = checkTargets([]string{"."})
	if err != nil || len(dirs) != 1 || dirs[0] != "." {
		t.Fatalf("explicit current directory changed: %v %v", dirs, err)
	}
	if fs, err := checkDir(dirs[0]); err != nil || len(fs) != 1 || !strings.Contains(fs[0].msg, "html") {
		t.Fatalf("explicit check of root skipped browser shell: %v %v", fs, err)
	}
}

func TestDefaultTargetsInApplications(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("examples/demo", 0o755); err != nil {
		t.Fatal(err)
	}
	fixture(t, "examples/demo", "main.go", "package main")
	for _, mod := range []string{"", "module github.com/akapril/tailnative-app\n", "module example.com/app\nrequire github.com/akapril/tailnative v0.1.0\n"} {
		if mod != "" {
			fixture(t, ".", "go.mod", mod)
		}
		if dirs, err := checkTargets(nil); err != nil || len(dirs) != 1 || dirs[0] != "." {
			t.Fatalf("go.mod %q: want current directory, got %v %v", mod, dirs, err)
		}
	}
}

func TestOptionalDragFeedback(t *testing.T) {
	handlers := map[string]bool{"place": true}
	for i, src := range []string{
		`<ui-drag-handle id="s" value="row" on:drop="place"/>`,
		`<ui-drag-handle id="s" value="row" on:drop="place" on:dragover="typo"/>`,
		`<div type="drag-source" on:drop=""/>`,
		`<button on:dragover="">bad</button>`,
	} {
		got := checkTemplate("source.html", src, handlers)
		if (i == 0) != (len(got) == 0) {
			t.Fatalf("%d: %+v", i, got)
		}
	}
}

func TestDocumentAndCanvasBindings(t *testing.T) {
	if !looksLikeTemplate(`<canvas value="{{.Drawing}}"/>`) {
		t.Fatal("standalone canvas in a Go template was skipped")
	}
	handlers := map[string]bool{"go": true}
	for i, src := range []string{
		`<ui-markdown id="article"/>`,
		`<ui-rich-text id="notes" on:link="go"/>`,
		`<ui-canvas id="chart"/>`,
		`<ui-rich-text id="notes" on:link="unknown"/>`,
		`<button on:click="">missing</button>`,
		`<canvas><input/></canvas>`,
	} {
		got := checkTemplate("report.html", src, handlers)
		if (i < 3) != (len(got) == 0) {
			t.Fatalf("%d: %+v", i, got)
		}
	}
}

func TestStageCoordinates(t *testing.T) {
	handlers := map[string]bool{"pick": true}
	for _, src := range []string{
		`<div type="stage"><button x="{{.X}}" y='{{ .Y }}' on:click="pick"/></div>`,
		`<div type="stage"><button x = '{{.Left}}' y = "8192"/></div>`,
		`<ui-graph id="map" on:select="pick"/>`,
		`<ui-diagram id="flow" on:select="pick"/>`,
	} {
		if got := checkTemplate("app.html", src, handlers); len(got) > 0 {
			t.Errorf("%s: %v", src, got)
		}
	}
	for _, attr := range []string{`x="-1"`, `y="8193"`, `x="1.5"`, `y="NaN"`, `x=""`, `x=" "`, `x="{{.X}}px"`, `x="{{.X}}" y="bad"`} {
		src := `<div type="stage"><button ` + attr + `/></div>`
		if got := checkTemplate("app.html", src, handlers); len(got) != 1 || !strings.Contains(got[0].msg, "stage ") {
			t.Errorf("%s: %v", attr, got)
		}
	}
	for _, src := range []string{`<ui-graph id="bad" on:select="unknown"/>`, `<div type="stage"><button x="{{.X}}" on:click=""/></div>`} {
		if got := checkTemplate("app.html", src, handlers); len(got) != 1 || !strings.Contains(got[0].msg, "handler") {
			t.Error("lost handler check", got)
		}
	}
}
