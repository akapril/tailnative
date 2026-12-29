package widgets_test

import (
	"math"
	"strconv"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/pagination"
	"github.com/akapril/tailnative/widgets"
)

func TestPaginationEvents(t *testing.T) {
	p, err := pagination.New(392, 10)
	if err != nil {
		t.Fatal(err)
	}
	data := struct{ Results pagination.View }{p.View()}
	const tpl = `<div><ui-pagination id="nav" data=".Results" jump="true" jump-label="跳页" empty-label="没有结果" on:action="page"/></div>`
	app := tn.New("Pages", 420, 80).TemplateCompiler(component.Library{widgets.Pagination()}.Compile)
	var ok bool
	app.On("page", func(e tn.Event) {
		ok = p.Action(e.Value)
		data.Results = p.View()
	})
	h, err := app.Headless(tpl, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("nav-prev") != nil || h.Find("nav-jump").Placeholder != "跳页" || h.Find("nav-page-2").Key == "" {
		t.Fatal("wrong initial state")
	}
	for _, step := range []struct {
		id, event, value string
		page             int
		accepted         bool
	}{
		{"nav-next", "click", "", 2, true},
		{"nav-page-40", "click", "", 40, true},
		{"nav-prev", "click", "", 39, true},
		{"nav-jump", "submit", "12", 12, true},
		{"nav-jump", "submit", "bad", 12, false},
		{"nav-jump", "submit", "41", 12, false},
		{"nav-page-11", "click", "", 11, true},
	} {
		if err := h.Send(step.id, step.event, tn.Event{Value: step.value}); err != nil {
			t.Fatal(err)
		}
		if ok != step.accepted || p.Page() != step.page || (h.Find("nav-next") == nil) != (p.Page() == 40) {
			t.Fatal("unexpected navigation", step, data.Results)
		}
	}
	if h.Find("nav-page-2") != nil || h.Find("nav-page-1") == nil || h.Find("nav-page-11").Style.Bg == h.Find("nav-page-10").Style.Bg {
		t.Fatal("wrong page window or selection")
	}
	p.SetTotal(1)
	data.Results = p.View()
	data.Results.Compact = true
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if h.Find("nav-jump") != nil || len(h.Find("nav").Children) != 3 {
		t.Fatal("single-page strip should only show the range and two arrows")
	}
	p.SetTotal(0)
	data.Results = p.View()
	data.Results.Compact = true
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if h.Find("nav-empty") == nil || h.Find("nav-empty").Text != "没有结果" || h.Find("nav-jump") != nil || h.Find("nav-next") != nil || h.Find("nav-prev") != nil || h.Find("nav-page-1") != nil {
		t.Fatal("empty view still navigable")
	}
}

func TestPaginationWidthAndCompactActions(t *testing.T) {
	for _, tc := range []struct {
		pages, width  int
		jump, compact bool
	}{
		{7, 320, false, false}, {999, 320, false, false}, {99999, 540, true, false},
		{99999, 320, true, true}, {math.MaxInt, 320, true, false},
	} {
		p, err := pagination.New(tc.pages, 1)
		if err != nil {
			t.Fatal(err)
		}
		p.GoTo(tc.pages - 1)
		data := struct{ Pagination pagination.View }{p.View()}
		if tc.compact {
			data.Pagination.Compact = true
		}
		app := tn.New("Pages", float64(tc.width), 80).TemplateCompiler(component.Library{widgets.Pagination()}.Compile)
		app.On("page", func(e tn.Event) {
			if !p.Action(e.Value) {
				t.Fatal("invalid jump", e.Value)
			}
			data.Pagination = p.View()
			if tc.compact {
				data.Pagination.Compact = true
			}
		})
		attrs := ""
		if tc.jump {
			attrs = ` jump="true"`
		}
		h, err := app.Headless(`<div><ui-pagination id="p" on:action="page"`+attrs+`/></div>`, &data, false)
		if err != nil {
			t.Fatal(err)
		}
		if (h.Find("p-jump") != nil) != tc.jump || tc.jump && !h.Find("p-jump").Style.Bg.Set {
			t.Fatal("jump visibility")
		}
		for _, n := range h.Find("p").Children {
			if n.X < 0 || n.X+n.W > float64(tc.width) {
				t.Fatalf("%+v control %s extends to %v", tc, n.ID, n.X+n.W)
			}
		}
		for _, target := range []int{tc.pages, 1} {
			if err := h.Send("p-page-"+strconv.Itoa(target), "click", tn.Event{}); err != nil || target != p.Page() {
				t.Fatalf("target %d, page %d, err %v", target, p.Page(), err)
			}
		}
	}
}
