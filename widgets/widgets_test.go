package widgets_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

func TestContentAndNamedActions(t *testing.T) {
	const src = `<div>
		<ui-badge id="badge" tone="bg-indigo-50 dark:bg-indigo-900">{{.}}</ui-badge>
		<ui-field label="Name" label-class="font-bold"><input id="name" value="{{.}}"/></ui-field>
		<ui-empty-state title="No matches" description="Try another search">
			<slot name="actions"><button id="retry" on:click="retry">Retry</button></slot>
		</ui-empty-state>
	</div>`
	tpl, err := component.Compile(src, widgets.Badge, widgets.Field, widgets.EmptyState)
	if err != nil {
		t.Fatal(err)
	}
	const value = `A & B " <ui-badge/>`
	var light tn.Color
	for _, dark := range []bool{false, true} {
		h, err := tn.New("content", 440, 480).Headless(tpl, value, dark)
		if err != nil {
			t.Fatal(err)
		}
		badge := h.Find("badge")
		if badge == nil || badge.Tag != "span" || badge.Text != value || !badge.Style.Bg.Set || badge.Style.Bg == light {
			t.Fatalf("badge in dark=%v: %+v", dark, badge)
		}
		light = badge.Style.Bg
		if len(h.Root().Children) != 3 {
			t.Fatalf("expected badge, field and empty state: %s", tpl)
		}
		field, empty := h.Root().Children[1], h.Root().Children[2]
		if len(field.Children) != 2 || field.Children[0].Text != "Name" || field.Children[0].Class != "font-bold" || field.Children[1].Value != value {
			t.Fatalf("field lost its label or control: %+v", field)
		}
		if len(empty.Children) != 3 || empty.Children[0].Text != "No matches" || empty.Children[1].Text != "Try another search" || empty.Children[2] != h.Find("retry") {
			t.Fatalf("bad empty state: %+v", empty)
		}
	}
}

func TestSearchAndPagerBindings(t *testing.T) {
	const src = `<div>
		<ui-search id="q" submit-id="find" clear-id="clear" value="{{.Query}}" on:change="edit" on:submit="search" on:clear="reset"/>
		<ui-pager label="Page" prev-id="left" next-id="right" prev-disabled="{{.First}}" on:prev="back" on:next="forward">
			<ui-badge id="count">10</ui-badge>
		</ui-pager>
	</div>`
	tpl, err := widgets.All().Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	a := tn.New("controls", 560, 220)
	data := struct {
		Query string
		First bool
	}{First: true}
	var last string
	for _, name := range []string{"edit", "search", "reset", "back", "forward"} {
		a.On(name, func(e tn.Event) { last = e.Name })
	}
	h, err := a.Headless(tpl, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("left") != nil || h.Find("count") == nil {
		t.Fatal("pager must preserve disabled state and leading content")
	}
	data.First, data.Query = false, "needle"
	for _, step := range []struct{ id, event, want string }{
		{"q", "change", "edit"}, {"q", "submit", "search"}, {"clear", "click", "reset"},
		{"find", "click", "search"}, {"right", "click", "forward"}, {"left", "click", "back"},
	} {
		if err := h.Send(step.id, step.event, tn.Event{}); err != nil || last != step.want {
			t.Fatalf("%s %s dispatched %q, want %q: %v", step.id, step.event, last, step.want, err)
		}
	}
	if h.Find("q").Value != data.Query {
		t.Fatal("search value was frozen at compile time")
	}
}

func TestAllReturnsIndependentDefaults(t *testing.T) {
	for _, d := range widgets.All() {
		d.Defaults["class"] = "changed"
	}
	for _, d := range widgets.All() {
		if d.Defaults["class"] == "changed" {
			t.Errorf("default styles leaked into %s", d.Name)
		}
	}
}

func TestRequiredProps(t *testing.T) {
	for src, prop := range map[string]string{
		`<ui-field/>`: "label",
		`<ui-search on:change="edit" on:submit="search"/>`: "on:clear",
		`<ui-pager label="1" on:next="more"/>`:             "on:prev",
		`<ui-empty-state title="Empty"/>`:                  "description",
	} {
		if _, err := widgets.All().Compile(src); err == nil || !strings.Contains(err.Error(), prop) {
			t.Errorf("%s should require %s, got %v", src, prop, err)
		}
	}
}
