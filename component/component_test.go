package component_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
)

var tag = component.Definition{
	Name: "ui-tag", Template: `<span class="text-sm {{@class}}">{{@title}}</span>`,
	Defaults: map[string]string{"class": "text-indigo-600"},
}
var pane = component.Definition{
	Name: "ui-pane", Template: `<section key="{{@key}}"><ui-tag title="{{@title}}"/>{{@slot}}<div>{{@slot.actions}}</div></section>`,
}

func TestNestedPropsAndSlotsRemainInCallerScope(t *testing.T) {
	src := `<div>{{range .}}<ui-pane key="row-{{.ID}}" title="A &amp; {{.Name}}">
	    <input id="name-{{.ID}}" value="{{.Name}}" />
	    <slot name="actions"><button id="done-{{.ID}}" value="{{.ID}}" on:click="done">Done</button></slot>
	</ui-pane>{{end}}</div>`
	tpl, err := component.Compile(src, pane, tag)
	if err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		ID   int
		Name string
	}{{1, `" & <ui-tag/> {{.ID}}`}, {2, "二"}}
	a := tn.New("Test", 440, 330)
	var selected string
	a.On("done", func(ev tn.Event) { selected = ev.Value })
	h, err := a.Headless(tpl, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	first := h.Root().Children[0]
	if first.Key != "row-1" || first.Children[0].Text != "A & "+rows[0].Name || first.Children[0].Class != "text-sm text-indigo-600" || h.Find("name-2").Value != "二" {
		t.Fatalf("bad expansion: %s, first=%+v", tpl, first)
	}
	if err := h.Send("done-2", "click", tn.Event{}); err != nil || selected != "2" {
		t.Fatalf("event: %q %v", selected, err)
	}
}

func TestForwardEventPropAndConditional(t *testing.T) {
	button := component.Definition{Name: "ui-action", Template: `<button id="action" on:click="{{@on:click}}" disabled="{{@disabled}}">{{@slot}}</button>`}
	tpl, err := component.Compile(`<ui-action on:click="go" disabled="{{if .Busy}}true{{else}}false{{end}}">A &amp; B</ui-action>`, button)
	if err != nil {
		t.Fatal(err)
	}
	m := struct{ Busy bool }{true}
	h, err := tn.New("t", 200, 100).Headless(tpl, &m, false)
	if err != nil || h.Find("action") != nil {
		t.Fatalf("disabled: %v", err)
	}
	m.Busy = false
	if err = h.Render(); err != nil || h.Find("action").Text != "A & B" || h.Find("action").Events["click"] != "go" {
		t.Fatalf("binding: %v", err)
	}
}

func TestNestedSameComponentAndSiblingOverride(t *testing.T) {
	box := component.Definition{Name: "ui-box", Template: `<div>{{@slot}}</div>`}
	tpl, err := component.Compile(`<ui-box><ui-box><ui-tag title="one" class="red"/></ui-box><ui-tag title="two"/></ui-box>`, box, tag)
	want := `<div><div><span class="text-sm red">one</span></div><span class="text-sm text-indigo-600">two</span></div>`
	if err != nil || tpl != want {
		t.Fatalf("got %q %v", tpl, err)
	}
}

func TestInvalidTemplatesDoNotReturnPartialOutput(t *testing.T) {
	for name, tc := range map[string]struct {
		src, reason string
		defs        []component.Definition
	}{
		"typo":                 {`<div><ui-missing/></div>`, "ui-missing", nil},
		"missing prop":         {`<ui-tag/>`, "title", []component.Definition{tag}},
		"unknown prop":         {`<ui-tag title="Hi" typo="x"/>`, "typo", []component.Definition{tag}},
		"duplicate prop":       {`<ui-tag title="Hi" title="Bye"/>`, "title", []component.Definition{tag}},
		"unexpected body":      {`<ui-tag title="Hi">lost</ui-tag>`, "slot", []component.Definition{tag}},
		"wrong slot":           {`<ui-pane key="k" title="t"><slot name="typo"/></ui-pane>`, "typo", []component.Definition{tag, pane}},
		"duplicate slot":       {`<ui-pane key="k" title="t"><slot name="actions"/><slot name="actions"/></ui-pane>`, "actions", []component.Definition{pane, tag}},
		"orphan":               {`<div><slot name="actions"/></div>`, "slot", nil},
		"malformed":            {`<ui-tag title="hi"></div>`, "div", []component.Definition{tag}},
		"duplicate definition": {"", "ui-tag", []component.Definition{tag, tag}},
		"reserved":             {"", "button", []component.Definition{{Name: "button", Template: "<button/>"}}},
		"unused default":       {"", "typo", []component.Definition{{Name: "ui-box", Template: "<div/>", Defaults: map[string]string{"typo": "x"}}}},
		"empty":                {"", "ui-blank", []component.Definition{{Name: "ui-blank"}}},
		"cycle":                {"", "ui-a", []component.Definition{{Name: "ui-a", Template: "<ui-b/>"}, {Name: "ui-b", Template: "<ui-a/>"}}},
		"stray placeholder":    {`<div>{{@missing}}</div>`, "missing", nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := component.Compile(tc.src, tc.defs...)
			if got != "" || err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("expected error containing %q, got %q, %v", tc.reason, got, err)
			}
		})
	}
}

func TestPlainTemplatePreserved(t *testing.T) {
	const native = `<div>{{if .Ok}}<input disabled>{{end}}<!-- <ui-fake/> --></div>`
	got, err := component.Compile(native)
	if err != nil || got != native {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestCompileLimitsIncludeNativeTailAndNesting(t *testing.T) {
	const limit = 4 << 20
	d := component.Definition{Name: "ui-wide", Template: "<span>" + strings.Repeat("a", limit-18) + "</span>"}
	if out, err := component.Compile("<div><ui-wide/></div>", d); err == nil || out != "" {
		t.Errorf("accepted %d byte expansion", len(out))
	}
	loop := component.Definition{Name: "ui-box", Template: "<div>{{@slot}}</div>"}
	if _, err := component.Compile(strings.Repeat("<ui-box>", 70)+strings.Repeat("</ui-box>", 70), loop); err == nil {
		t.Error("deeply nested calls accepted")
	}
}

func TestLiteralDefaultsSurviveForwarding(t *testing.T) {
	const val = `" & {{.Secret}} <b> ' «`
	wrapper := component.Definition{Name: "ui-wrap", Template: `<ui-tag title="{{@copy}}"/>`, Defaults: map[string]string{"copy": val}}
	tpl, err := component.Compile("<ui-wrap/>", tag, wrapper)
	if err != nil {
		t.Fatal(err)
	}
	h, err := tn.New("test", 200, 90).Headless(tpl, map[string]string{"Secret": "injected"}, false)
	if err != nil || h.Root().Text != val {
		t.Fatalf("literal was reinterpreted: %s %v", tpl, err)
	}
}

func TestNativeTemplateControlFlowBesideComponents(t *testing.T) {
	src := `<div><input {{if .Busy}}disabled="true"{{end}}/><ui-tag title="{{if eq .Label 'a&lt;b'}}low{{else}}high{{end}}"/></div>`
	tpl, err := component.Compile(src, tag)
	if err != nil {
		t.Fatal(err)
	}
	h, err := tn.New("test", 240, 200).Headless(tpl, struct {
		Busy  bool
		Label string
	}{true, "a&lt;b"}, false)
	if err != nil || !h.Root().Children[0].Disabled || h.Root().Children[1].Text != "low" {
		t.Fatalf("broken control flow: %v %v", tpl, err)
	}
}

func TestLiteralBracesInComponentSource(t *testing.T) {
	tpl, err := component.Compile(`<ui-tag title="&#123;&#123;.Secret&#125;&#125;"/>`, tag)
	if err != nil {
		t.Fatal(err)
	}
	h, err := tn.New("test", 240, 160).Headless(tpl, map[string]string{"Secret": "expanded"}, false)
	if err != nil || h.Root().Text != "{{.Secret}}" {
		t.Fatalf("encoded literal became a template action: %s, %v", tpl, err)
	}
}
