package sidebar_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/akapril/tailnative/sidebar"
	"github.com/akapril/tailnative/treeview"
)

type node = treeview.Node

func pages() []node {
	return []node{
		{ID: "draft", Label: "Draft", Parent: "work"},
		{ID: "disabled", Label: "Hidden", Disabled: true},
		{ID: "home", Label: "Home"},
		{ID: "work", Label: "Work", Parent: "disabled"},
		{ID: "review", Label: "Draft", Parent: "home"},
	}
}

func newNav(t *testing.T, selected string) *sidebar.Model {
	t.Helper()
	nav, err := sidebar.New(pages(), selected)
	if err != nil {
		t.Fatal(err)
	}
	return nav
}

func TestSelectionAndCollapse(t *testing.T) {
	nav := newNav(t, "")
	v := nav.View()
	if nav.Selected() != "work" || v.Selected != "work" || v.Label != "Work" || v.Collapsed || len(v.Rows) != 5 || len(v.Crumbs) != 2 {
		t.Fatal("initial state", v)
	}
	if !v.Crumbs[0].Disabled || !v.Crumbs[1].Current || v.Crumbs[1].ID != "work" || v.Rows[2].ID != "draft" || v.Rows[2].Depth != 2 {
		t.Fatal("ancestry", v)
	}
	if nav.Select("") || nav.Select("disabled") || nav.Select("missing") || nav.Selected() != "work" {
		t.Fatal("invalid destination")
	}
	if !nav.Select("draft") || nav.View().Crumbs[2].ID != "draft" || !nav.View().Rows[2].Selected {
		t.Fatal("did not select a leaf")
	}
	nav.Toggle()
	v = nav.View()
	if !v.Collapsed || !v.Rows[2].Collapsed || v.Rows[2].Short != "3" || v.Label != "Draft" || len(v.Crumbs) != 3 {
		t.Fatal("collapsed state", v)
	}
	if !nav.Select("review") || nav.View().Crumbs[0].ID != "home" || nav.View().Rows[2].Selected {
		t.Fatal("same label used in another branch")
	}
	nav.Toggle()
	v = nav.View()
	v.Rows[0].Label = "edited"
	v.Crumbs[1].Label = "edited"
	if after := nav.View(); after.Collapsed || after.Rows[0].Label == "edited" || after.Crumbs[1].Label == "edited" {
		t.Fatal("aliased view")
	}
}

func TestUpdatesAndFallback(t *testing.T) {
	if _, err := sidebar.New([]node{{ID: "orphan", Label: "Missing", Parent: "missing"}}, ""); err == nil {
		t.Fatal("accepted missing parent")
	}
	for _, bad := range []string{"missing", "disabled"} {
		if _, err := sidebar.New(pages(), bad); err == nil {
			t.Fatal("accepted invalid selection", bad)
		}
	}
	nav := newNav(t, "draft")
	nav.Toggle()
	before := nav.View()
	if err := nav.SetNodes([]node{{ID: "a", Label: "A", Parent: "a"}}); err == nil || !reflect.DeepEqual(nav.View(), before) {
		t.Fatal("invalid replacement changed navigation")
	}
	if err := nav.SetNodes(pages()[1:]); err != nil || nav.Selected() != "work" || !nav.View().Collapsed {
		t.Fatal("did not fall back to nearest enabled ancestor")
	}
	next := pages()
	next[3].Parent = "home"
	next[3].Label = "Research"
	if err := nav.SetNodes(next); err != nil {
		t.Fatal(err)
	}
	next[3].Label = "edited"
	v := nav.View()
	if v.Selected != "work" || v.Label != "Research" || v.Crumbs[0].ID != "home" || v.Crumbs[1].Label != "Research" {
		t.Fatal("reparenting or label snapshot", v)
	}
	if err := nav.SetNodes([]node{{ID: "new", Label: "New"}}); err != nil || nav.Selected() != "new" {
		t.Fatal("first available fallback")
	}
	if err := nav.SetNodes([]node{{ID: "new", Label: "New", Disabled: true}}); err != nil || nav.Selected() != "" || len(nav.View().Crumbs) != 0 || nav.View().Label != "" {
		t.Fatal("no enabled page")
	}
	if err := nav.SetNodes(nil); err != nil || len(nav.View().Rows) != 0 {
		t.Fatal("empty navigation")
	}
}

func TestShortcuts(t *testing.T) {
	nav := newNav(t, "review")
	labels := map[string]string{"home": "H", "review": "审"}
	if err := nav.SetShortcuts(labels); err != nil {
		t.Fatal(err)
	}
	labels["home"] = "changed"
	if v := nav.View(); v.Rows[3].Short != "H" || v.Rows[4].Short != "审" || v.Rows[2].Short != "3" {
		t.Fatal("short labels")
	}
	for _, bad := range []map[string]string{{"missing": "x"}, {"work": ""}, {"draft": "  "}, {"work": "abcd"}, {"home": "X\nY"}} {
		before := nav.View()
		if err := nav.SetShortcuts(bad); err == nil || !reflect.DeepEqual(before, nav.View()) {
			t.Fatal("accepted invalid shortcuts", bad)
		}
	}
	if err := nav.SetNodes(pages()[1:]); err != nil || nav.View().Rows[2].Short != "H" {
		t.Fatal("lost a stable shortcut")
	}
	if err := nav.SetShortcuts(nil); err != nil || nav.View().Rows[2].Short != "3" {
		t.Fatal("reset")
	}
}

func TestBoundedCrumbs(t *testing.T) {
	nodes := make([]node, 1000)
	parent := ""
	for i := range nodes {
		id := strconv.Itoa(i)
		nodes[i] = node{ID: id, Parent: parent, Label: "部门" + id}
		parent = id
	}
	nodes[0].Label = strings.Repeat("北", 1000)
	nav, err := sidebar.New(nodes, "999")
	if err != nil {
		t.Fatal(err)
	}
	v := nav.View()
	if len(v.Crumbs) != 4 || v.Crumbs[0].ID != "0" || !v.Crumbs[1].Ellipsis || v.Crumbs[2].ID != "998" || !v.Crumbs[3].Current || v.Crumbs[3].ID != "999" || v.Rows[999].Depth != 999 {
		t.Fatal("breadcrumb depth", v.Crumbs)
	}
	if v.Rows[0].Label != nodes[0].Label || v.Crumbs[0].Label != nodes[0].Label || !strings.HasSuffix(v.Rows[0].Display, "…") || !strings.HasSuffix(v.Crumbs[0].Display, "…") {
		t.Fatal("long labels must retain full text in the model")
	}
	if !nav.Select("0") || len(nav.View().Crumbs) != 1 || nav.View().Label != nodes[0].Label {
		t.Fatal("root page")
	}
}
