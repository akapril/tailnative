package cascader_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/akapril/tailnative/cascader"
	"github.com/akapril/tailnative/treeview"
)

type node = treeview.Node

func nodes() []node {
	return []node{
		{ID: "port", Parent: "north", Label: "Port"},
		{ID: "skip", Label: "Archive", Disabled: true},
		{ID: "inside", Parent: "skip", Label: "Archive child"},
		{ID: "remote", Label: "Remote"},
		{ID: "local", Label: "Local"},
		{ID: "north", Parent: "local", Label: "North"},
		{ID: "south", Parent: "local", Label: "South"},
		{ID: "off", Parent: "north", Label: "Closed", Disabled: true},
		{ID: "hill", Parent: "north", Label: "Hill"},
		{ID: "port2", Parent: "south", Label: "Port"},
	}
}

func picker(t *testing.T, size int) *cascader.Picker {
	t.Helper()
	p, err := cascader.New(nodes(), size)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDrillAndBack(t *testing.T) {
	p := picker(t, 2)
	if p.View().Open || p.View().Rows != nil || p.Selected() != "" || p.Current() != "" || p.Action("next") || p.Action("prev") || p.Action("back") || p.Action("submit") || p.Action("unknown") || p.Choose("remote") {
		t.Fatal("invalid or closed action")
	}
	p.Open()
	v := p.View()
	if v.HasBack || v.Trail != "" || v.Page != 1 || v.Pages != 2 || v.Rows[0].ID != "skip" || p.Choose("skip") || p.Action("back") || p.Action("prev") || p.Choose("local") || p.Choose("north") {
		t.Fatal("root", v)
	}
	v.Rows[0].Label = "mutated"
	if p.View().Rows[0].Label == "mutated" {
		t.Fatal("view aliases source")
	}
	if !p.Action("next") || p.Action("next") || !p.Action("prev") || p.Current() != "remote" || p.Action("up") || !p.Action("down") || p.Current() != "local" || p.Action("down") {
		t.Fatal("keyboard paging", p.View())
	}
	if !p.Action("submit") || p.Selected() != "" || p.View().Trail != "Local" || p.Current() != "north" || p.Choose("remote") {
		t.Fatal("first level", p.View())
	}
	p.Open()
	if !p.Choose("north") || p.View().Trail != "Local / North" || p.View().Pages != 2 || p.Choose("off") || !p.Action("down") || p.Current() != "hill" || !p.Action("up") || !p.Action("submit") {
		t.Fatal("nested page", p.View())
	}
	if p.IsOpen() || p.Selected() != "port" || p.View().Label != "Local / North / Port" {
		t.Fatal("commit", p.View())
	}
	if !p.Action("toggle") || p.Current() != "port" || !p.View().Rows[0].Selected || !p.Action("back") || p.Current() != "north" || !p.Action("back") || p.Current() != "local" || p.View().Page != 2 {
		t.Fatal("back", p.View())
	}
	if !p.Choose("local") || !p.Choose("south") || p.Selected() != "port" || !p.Action("toggle") || p.Selected() != "port" {
		t.Fatal("draft replaced selection")
	}
	if !p.Action("up") || !p.Action("back") || !p.Choose("south") || !p.Choose("port2") || p.Selected() != "port2" || p.View().Label != "Local / South / Port" {
		t.Fatal("same label, different ID", p.View())
	}
	if !p.Action("down") || !p.Action("close") || !p.Action("clear") || p.Selected() != "" || p.View().Label != "" || p.IsOpen() {
		t.Fatal("clear")
	}
}

func TestSetNodes(t *testing.T) {
	if _, err := cascader.New(nil, -1); err == nil {
		t.Fatal("page size")
	}
	if _, err := cascader.New([]node{{ID: "a", Label: "Self", Parent: "a"}}, 1); err == nil {
		t.Fatal("cycle")
	}
	p := picker(t, math.MaxInt)
	if !p.SetSelected("hill") || p.SetSelected("inside") || p.SetSelected("off") || p.SetSelected("north") || p.SetSelected("bad") || p.Selected() != "hill" {
		t.Fatal("preset")
	}
	p.Open()
	before := p.View()
	if p.SetNodes([]node{{ID: "missing", Label: "orphan", Parent: "other"}}) == nil || !reflect.DeepEqual(before, p.View()) {
		t.Fatal("invalid change")
	}
	next := nodes()
	next[8].Parent = "south"
	next[8].Label = "New"
	if err := p.SetNodes(next); err != nil {
		t.Fatal(err)
	}
	next[8].Label = "mutated"
	if p.Current() != "hill" || p.View().Label != "Local / South / New" || p.View().Trail != "Local / South" || p.View().Rows[0].Label != "New" {
		t.Fatal("reparented preset", p.View())
	}
	next[6].Disabled = true
	if err := p.SetNodes(next); err != nil || p.Selected() != "" || p.View().HasBack || p.View().Trail != "" {
		t.Fatal("disabled parent kept selection")
	}
	p.SetSelected("remote")
	if err := p.SetNodes(append(next, node{ID: "added", Parent: "remote", Label: "Added"})); err != nil || p.Selected() != "" {
		t.Fatal("selection retained after becoming a branch")
	}
	p.SetSelected("added")
	if err := p.SetNodes(nil); err != nil || p.Selected() != "" {
		t.Fatal("removed node")
	}
	p.Open()
	if p.Choose("") || p.Action("down") || p.Action("up") || p.Action("submit") || p.View().Pages != 1 {
		t.Fatal("empty page")
	}
}

func TestKeyboardFromDisabledPage(t *testing.T) {
	p := picker(t, 1)
	p.Open()
	if p.Current() != "" || p.Action("up") || !p.Action("down") || p.Current() != "remote" || !p.Action("submit") || p.Selected() != "remote" {
		t.Fatal("disabled first row")
	}
	if !p.SetSelected("hill") {
		t.Fatal("preset")
	}
	p.Open()
	if !p.Action("prev") || p.Current() != "" || !p.Action("up") || p.Current() != "port" {
		t.Fatal("up across disabled page")
	}
}

func TestCancelSiblingAfterBack(t *testing.T) {
	p := picker(t, 4)
	p.SetSelected("port")
	p.Open()
	p.Action("back")
	p.Choose("south")
	p.Close()
	if p.Selected() != "port" || p.View().Label != "Local / North / Port" {
		t.Fatal("drilling changed saved path", p.View())
	}
	p.Open()
	if p.View().Trail != "Local / North" || p.Current() != "port" {
		t.Fatal("did not return to original branch")
	}
}
