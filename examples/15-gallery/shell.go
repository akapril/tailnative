package main

import (
	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/dragdrop"
	"github.com/akapril/tailnative/sidebar"
	"github.com/akapril/tailnative/sortablelist"
	"github.com/akapril/tailnative/splitpane"
	"github.com/akapril/tailnative/toolbar"
	"github.com/akapril/tailnative/treeview"
)

type shell struct {
	Nav                sidebar.View
	Toolbar            toolbar.View
	Split              splitpane.View
	List               sortablelist.View
	Greeting, Caption  string
	Destination, Hover string
	Selected           string
	Night, Labels      bool
	nav                *sidebar.Model
	bar                *toolbar.Bar
	split              *splitpane.Pane
	list               *sortablelist.List
	drop               dragdrop.State
}

func shellDemo[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func (s *shell) reset() {
	*s = shell{
		nav: shellDemo(sidebar.New([]treeview.Node{
			{ID: "home", Label: "旅行手册"},
			{ID: "north", Parent: "home", Label: "北岸路线"},
			{ID: "pier", Parent: "north", Label: "渡轮码头"},
			{ID: "tower", Parent: "north", Label: "白色灯塔"},
			{ID: "south", Parent: "home", Label: "南岸路线"},
			{ID: "market", Parent: "south", Label: "周末市集"},
		}, "pier")),
		bar: shellDemo(toolbar.New([]toolbar.Action{
			{ID: "day", Label: "日间", Group: "mode", Active: true},
			{ID: "night", Label: "夜间", Group: "mode"},
			{ID: "legend", Label: "显示图例", Toggle: true, Active: true},
		})),
		split: shellDemo(splitpane.New(splitpane.Config{Initial: 280, Min: 168, Max: 488, MinSecond: 186})),
		list: shellDemo(sortablelist.New([]sortablelist.Item{
			{ID: "pier", Label: "渡轮码头"}, {ID: "tower", Label: "白色灯塔"}, {ID: "market", Label: "周末市集"}, {ID: "cafe", Label: "海边咖啡馆"},
		})),
		drop: dragdrop.State{Accept: func(p dragdrop.Pair) bool { return p.Source == "photo" && (p.Target == "cover" || p.Target == "index") }},
	}
	if err := s.nav.SetShortcuts(map[string]string{
		"home": "手册", "north": "北岸", "pier": "码头", "tower": "灯塔", "south": "南岸", "market": "市集",
	}); err != nil {
		panic(err)
	}
	s.refresh()
}

func (s *shell) refresh() {
	s.Nav, s.Toolbar, s.Split, s.List = s.nav.View(), s.bar.View(), s.split.View(), s.list.View()
	s.Night, s.Labels = s.bar.Active("night"), s.bar.Active("legend")
	s.Hover = s.drop.Over().Target
	for _, row := range s.List.Rows {
		if row.Selected {
			s.Selected = row.Label
		}
	}
	s.Greeting, s.Caption = "海岸漫游", "两条步行路线，三个沿岸停靠点。"
	switch s.Nav.Selected {
	case "north":
		s.Greeting, s.Caption = "沿堤向北", "从海港步道出发，走过码头和白色灯塔。"
	case "pier":
		s.Greeting, s.Caption = "第一班渡轮", "清晨七点半，船从北岸码头准时出发。"
	case "tower":
		s.Greeting, s.Caption = "灯塔上的风", "沿螺旋楼梯登顶，俯瞰整座海湾。"
	case "south":
		s.Greeting, s.Caption = "南岸散步", "午后出发，沿河穿过小巷与露天市集。"
	case "market":
		s.Greeting, s.Caption = "周末的摊位", "旧仓库前的广场，每周六早晨开市。"
	}
}

func (s *shell) bind(a *tn.App) {
	a.On("sh-nav", func(e tn.Event) { s.nav.Select(e.Value); s.refresh() })
	a.On("sh-toggle", func(tn.Event) { s.nav.Toggle(); s.refresh() })
	a.On("sh-action", func(e tn.Event) { s.bar.Invoke(e.Value); s.refresh() })
	a.On("sh-resize", func(e tn.Event) { s.split.Action(e.Value); s.refresh() })
	a.On("sh-hover", func(e tn.Event) { s.drop.Hover(e.Value); s.refresh() })
	a.On("sh-drop", func(e tn.Event) {
		if p, ok := s.drop.Drop(e.Value); ok {
			s.Destination = p.Target
		}
		s.refresh()
	})
	a.On("sh-place", func(e tn.Event) {
		s.drop.Clear()
		switch e.Value {
		case "cover", "index", "":
			s.Destination = e.Value
		}
		s.refresh()
	})
	a.On("sh-select", func(e tn.Event) { s.list.Select(e.Value); s.refresh() })
	a.On("sh-up", func(e tn.Event) { s.list.Step(e.Value, -1); s.refresh() })
	a.On("sh-down", func(e tn.Event) { s.list.Step(e.Value, 1); s.refresh() })
	a.On("sh-preview", func(e tn.Event) { s.list.Hover(e.Value); s.refresh() })
	a.On("sh-sort", func(e tn.Event) { s.list.Drop(e.Value); s.refresh() })
}
