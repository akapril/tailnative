package treeselect_test

import (
	"reflect"
	"testing"

	"github.com/akapril/tailnative/treeselect"
	"github.com/akapril/tailnative/treeview"
)

type node = treeview.Node

func nodes() []node {
	return []node{
		{ID: "leaf", Label: "LOFT", Parent: "section"},
		{ID: "group", Label: "Rooms"},
		{ID: "section", Label: "Floor", Parent: "group", Disabled: true},
		{ID: "single", Label: "LOFT"},
		{ID: "closed", Label: "Secret", Disabled: true},
	}
}

func picker(t *testing.T, size int) *treeselect.Picker {
	t.Helper()
	p, err := treeselect.New(nodes(), size)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTreeSelect(t *testing.T) {
	p := picker(t, 2)
	if p.Selected() != "" || p.View().Open || p.View().Rows != nil || p.Toggle("group") || p.Choose("group") || p.Action("submit") || p.Action("prev") || p.Action("next") || p.Action("missing") {
		t.Fatal("closed or invalid action")
	}
	if !p.Action("toggle") || p.Current() != "group" || p.Choose("leaf") || p.Toggle("section") || p.Toggle("single") || p.Action("prev") {
		t.Fatal("initial page", p.View())
	}
	if !p.Toggle("group") || !p.Toggle("section") || p.Choose("section") || p.Choose("single") {
		t.Fatal("disabled branch or hidden row")
	}
	if !p.Action("next") || p.Current() != "leaf" || !p.Action("down") || p.Current() != "single" || p.Action("down") || !p.Action("up") || p.Selected() != "" {
		t.Fatal("draft cursor", p.View())
	}
	if !p.Action("submit") || p.IsOpen() || p.Selected() != "leaf" || p.View().Label != "Rooms / Floor / LOFT" || p.Current() != "" {
		t.Fatal("committed value", p.View())
	}
	p.Open()
	p.Open()
	if !p.View().Rows[0].Selected || !p.View().Rows[0].Active || p.View().Page != 2 || !p.Action("prev") || !p.Toggle("group") || p.Selected() != "leaf" {
		t.Fatal("reopen or collapse", p.View())
	}
	if !p.Action("close") || !p.Action("down") || p.Current() != "leaf" || p.View().Page != 2 {
		t.Fatal("selected row was not revealed")
	}
	if !p.Action("up") || p.Current() != "group" || p.Action("up") || !p.Choose("group") || p.Selected() != "group" {
		t.Fatal("branch selection")
	}
	if p.SetSelected("section") || p.SetSelected("gone") || p.Selected() != "group" {
		t.Fatal("accepted invalid selection")
	}
	if !p.Action("clear") || p.Selected() != "" || p.View().Label != "" || p.IsOpen() {
		t.Fatal("clear")
	}
}

func TestFilter(t *testing.T) {
	p := picker(t, 1)
	p.Input("  loft ")
	v := p.View()
	if !v.Open || v.Query != "  loft " || v.Page != 3 || v.Pages != 4 || p.Current() != "leaf" || p.Toggle("group") || !p.Action("prev") || p.Current() != "" || p.Action("submit") {
		t.Fatal("filter should target direct matches and keep ancestors", v)
	}
	if !p.Action("prev") || p.Toggle("group") || !p.Action("down") || p.Current() != "leaf" || !p.Action("submit") {
		t.Fatal("keyboard across disabled row")
	}
	p.Input("secret")
	if p.Current() != "" || p.Action("submit") {
		t.Fatal("disabled matches")
	}
	p.Input("nothing")
	if p.View().Pages != 1 || p.Current() != "" || p.Action("submit") || p.Action("down") {
		t.Fatal("empty state")
	}
	p.Input("   ")
	if p.View().Filtering || p.View().Pages != 3 || !p.Action("toggle") || p.Selected() != "leaf" || p.View().Query != "" {
		t.Fatal("search changed expansion or selection")
	}
	p.Action("up")
	p.Input("floor")
	p.Close()
	if p.Selected() != "leaf" || p.View().Query != "" {
		t.Fatal("dismissal")
	}
}

func TestReplacements(t *testing.T) {
	if _, err := treeselect.New(nil, 0); err == nil {
		t.Fatal("size")
	}
	if _, err := treeselect.New([]node{{ID: "a", Parent: "a", Label: "Self"}}, 2); err == nil {
		t.Fatal("cycle")
	}
	p := picker(t, 2)
	if !p.SetSelected("leaf") {
		t.Fatal("preset")
	}
	p.Input("loft")
	before := p.View()
	if p.SetNodes([]node{{Label: "bad"}}) == nil || !reflect.DeepEqual(before, p.View()) {
		t.Fatal("invalid change")
	}
	next := nodes()
	next[0].Parent = "group"
	next[0].Label = "Blue loft"
	if err := p.SetNodes(next); err != nil {
		t.Fatal(err)
	}
	next[0].Label = "alias"
	if p.View().Label != "Rooms / Blue loft" || p.Current() != "leaf" || !p.IsOpen() || p.View().Query != "loft" {
		t.Fatal("replacement", p.View())
	}
	next[0].Disabled = true
	if err := p.SetNodes(next); err != nil || p.Selected() != "" || p.View().Label != "" || p.Current() != "single" {
		t.Fatal("disabled replacement", p.View())
	}
	p.Close()
	p.SetSelected("group")
	if err := p.SetNodes(nil); err != nil || p.Selected() != "" || p.View().Label != "" {
		t.Fatal("removed selection")
	}
	p.Open()
	if p.Current() != "" || p.Choose("") || p.Toggle("") {
		t.Fatal("empty")
	}
}

func TestReplacementWhileOpen(t *testing.T) {
	p := picker(t, 3)
	p.Open()
	if err := p.SetNodes(nodes()[3:]); err != nil || p.Current() != "single" {
		t.Fatal("missing cursor after deleting branch")
	}
}
