// Flow presents four synchronized views of a local publishing workflow.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/chart"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/diagram"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/graph"
	"github.com/akapril/tailnative/nodeeditor"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

const width, height = 760, 400

func starter() nodeeditor.Document {
	return nodeeditor.Document{Network: graph.Network{
		Nodes: []graph.Node{
			{ID: "brief", Label: "选题策划"}, {ID: "copy", Label: "文稿编辑"}, {ID: "proof", Label: "内容校对"},
			{ID: "publish", Label: "发布归档"}, {ID: "design", Label: "版面设计"}, {ID: "art", Label: "插画绘制"},
		},
		Edges: []graph.Edge{
			{From: "brief", To: "copy"}, {From: "brief", To: "art"}, {From: "copy", To: "proof"}, {From: "copy", To: "design"},
			{From: "art", To: "design"}, {From: "proof", To: "publish"}, {From: "design", To: "publish"},
		}}, Slots: map[string]int{"brief": 4, "copy": 1, "proof": 2, "publish": 7, "design": 10, "art": 9}}
}

type screen struct {
	Editor                                                     nodeeditor.View
	Graph, Diagram                                             graph.View
	Chart                                                      chart.View
	Mode, Title, Hint, Status, Draft, Name, Selected, Problem  string
	Nodes, Edges, In, Out                                      int
	Previous, Next                                             []graph.Node
	Clean, NoUndo, NoRedo, Full, Linking, Line, Pending, Alert bool
}

type flow struct {
	app    *tn.App
	file   *localfile.File
	editor *nodeeditor.Editor
	saved  nodeeditor.Document
	dark   bool
	v      screen
}

func main() {
	path := os.Getenv("FLOW_FILE")
	if path == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(config, "TailNative", "Flow", "network.json")
	}
	f, err := openFlow(path)
	if err != nil {
		log.Fatal(err)
	}
	if err = f.app.Run(ui, &f.v); err != nil {
		log.Fatal(err)
	}
}

func openFlow(path string) (*flow, error) {
	file, raw, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	doc := starter()
	if raw != nil {
		var loaded nodeeditor.Document
		if err = json.Unmarshal(raw, &loaded); err != nil || loaded.Slots == nil {
			return nil, errors.New("flow: invalid network file")
		}
		doc = loaded
	}
	e, err := nodeeditor.New(doc, 4, 3)
	if err != nil {
		return nil, err
	}
	for _, edge := range doc.Network.Edges {
		if doc.Network.Path(edge.To, edge.From) != nil {
			return nil, diagram.ErrCycle
		}
	}
	e.Select("copy")
	lib := component.Library{widgets.Chart(), widgets.Graph(), widgets.Diagram(), widgets.NodeEditor()}
	f := &flow{file: file, editor: e, saved: e.Snapshot(), dark: slices.Contains(os.Args, "--dark")}
	f.app = tn.New("Flow", 1160, 724).MinSize(1152, 700).TemplateCompiler(lib.Compile)
	f.v.Mode = "edit"
	f.bind()
	f.refresh()
	return f, nil
}

func (f *flow) refresh() {
	e, v := f.editor, &f.v
	d := e.Snapshot()
	n := d.Network
	v.Nodes, v.Edges = len(n.Nodes), len(n.Edges)
	v.Clean = slices.Equal(n.Nodes, f.saved.Network.Nodes) && slices.Equal(n.Edges, f.saved.Network.Edges) && maps.Equal(d.Slots, f.saved.Slots)
	v.Full = v.Nodes >= 12
	v.NoUndo, v.NoRedo = !e.CanUndo(), !e.CanRedo()
	v.Selected, v.Name = e.Selected(), ""
	v.Previous, v.Next = nil, nil
	for _, node := range n.Nodes {
		if node.ID == v.Selected {
			v.Name = node.Label
		}
		for _, edge := range n.Edges {
			if edge.From == v.Selected && edge.To == node.ID {
				v.Next = append(v.Next, node)
			}
			if edge.To == v.Selected && edge.From == node.ID {
				v.Previous = append(v.Previous, node)
			}
		}
	}
	v.In, v.Out = len(v.Previous), len(v.Next)
	if !v.Pending {
		v.Draft = v.Name
	}
	v.Problem = ""
	var err error
	switch v.Mode {
	case "edit":
		v.Title, v.Hint = "节点编排", "拖动双横线移动节点，拖到其他节点可交换位置。点击空位可移动当前节点。"
		v.Editor, err = e.View(width, height)
	case "graph":
		v.Title, v.Hint = "关系网络", "点击节点查看相邻关系。靛蓝箭头来自上游，青绿箭头指向下游。"
		v.Graph, err = graph.Layout(n, width, height, v.Selected)
	case "diagram":
		v.Title, v.Hint = "依赖流程", "按依赖深度自动排列。切回编排视图可继续调整手动位置。"
		v.Diagram, err = diagram.Layout(n, width, height, v.Selected)
	case "chart":
		v.Title, v.Hint = "节点连接统计", "点击横轴节点名称联动右侧详情。连线变化后按当前流程重新统计。"
		if len(n.Nodes) > 0 {
			v.Chart, err = counts(n, v.Selected, v.Line, f.dark)
		}
	}
	if err != nil {
		v.Problem = "当前布局过于密集，请切回编排视图简化流程。"
	}
	if v.Linking {
		v.Hint = "从「" + v.Name + "」出发，点击目标节点添加连线。再次点选已有下游可断开。"
	}
	if v.Nodes == 0 {
		v.Problem = "还没有节点。点击右上角的「新增节点」开始编排。"
	}
}

func counts(n graph.Network, sel string, line, dark bool) (chart.View, error) {
	s := chart.Spec{Kind: chart.Bar, Width: width, Height: height, Selected: -1, Dark: dark,
		Series: []chart.Series{{Name: "上游连接"}, {Name: "下游连接"}}}
	if line {
		s.Kind = chart.Line
	}
	for i, v := range n.Nodes {
		if sel == v.ID {
			s.Selected = i
		}
		s.Labels = append(s.Labels, v.Label)
		var in, out float64
		for _, edge := range n.Edges {
			if edge.From == v.ID {
				out++
			}
			if edge.To == v.ID {
				in++
			}
		}
		s.Series[0].Values = append(s.Series[0].Values, in)
		s.Series[1].Values = append(s.Series[1].Values, out)
	}
	return chart.Layout(s)
}

func (f *flow) save() {
	d := f.editor.Snapshot()
	raw, err := json.Marshal(d)
	if err == nil {
		err = f.file.Save(raw)
	}
	if err != nil {
		f.v.Alert, f.v.Status = true, "保存失败，请检查文件位置。"
		if errors.Is(err, localfile.ErrConflict) {
			f.v.Status = "文件已在别处修改，未覆盖。请保留草稿后重新打开。"
		}
		return
	}
	f.saved = d
	f.v.Status = "流程已保存到本机"
}

func (f *flow) choose(id string) {
	e, v := f.editor, &f.v
	if !v.Linking {
		e.Select(id)
		return
	}
	v.Linking = false
	from := e.Selected()
	if id == from {
		return
	}
	if e.Disconnect(from, id) {
		v.Status = "已移除连接"
		return
	}
	if e.Snapshot().Network.Path(id, from) != nil {
		v.Alert, v.Status = true, "这条连线会形成循环，已保留原流程。"
	} else if e.Connect(from, id) {
		v.Status = "已添加连接"
	} else {
		v.Alert, v.Status = true, "无法添加连接，请检查节点和连接数量。"
	}
}

func (f *flow) handle(action, value string) {
	e, v := f.editor, &f.v
	v.Alert, v.Status = false, ""
	if v.Pending && action != "rename" && action != "cancel" {
		v.Alert, v.Status = true, "请先确认或取消名称修改。"
		return
	}
	defer f.refresh()
	if action != "select" && action != "link" {
		v.Linking = false
	}
	switch action {
	case "view":
		switch value {
		case "edit", "graph", "diagram", "chart":
			v.Mode = value
		}
	case "kind":
		v.Line = !v.Line
	case "select":
		f.choose(value)
	case "link":
		v.Linking = !v.Linking
		if v.Mode == "chart" {
			v.Mode = "edit"
		}
	case "point":
		i, err := strconv.Atoi(value)
		n := e.Snapshot().Network.Nodes
		if err == nil && i >= 0 && i < len(n) {
			e.Select(n[i].ID)
		}
	case "drop":
		e.Drop(value)
	case "move":
		if k, err := strconv.Atoi(value); err == nil {
			e.Move(e.Selected(), k)
		}
	case "add":
		d := e.Snapshot()
		for i := len(d.Network.Nodes) + 1; ; i++ {
			id := "step-" + strconv.Itoa(i)
			label := fmt.Sprintf("新步骤 %d", i)
			if _, exists := d.Slots[id]; !exists && !slices.ContainsFunc(d.Network.Nodes, func(n graph.Node) bool { return n.Label == label }) {
				if e.Add(graph.Node{ID: id, Label: label}) {
					v.Mode = "edit"
					v.Status = "已添加节点，可在右侧修改名称。"
				}
				break
			}
		}
	case "remove":
		e.Remove(e.Selected())
	case "rename":
		label := strings.TrimSpace(v.Draft)
		if label != v.Name && !e.Rename(e.Selected(), label) {
			v.Alert, v.Status = true, "名称不能为空或超过 128 字节。"
			return
		}
		v.Pending = false
	case "cancel":
		v.Pending = false
	case "undo":
		e.Undo()
	case "redo":
		e.Redo()
	case "save":
		f.save()
	}
}

func (f *flow) bind() {
	a := f.app
	a.OnThemeChange(func(dark bool) { f.dark = dark; f.refresh() })
	a.On("draft", func(ev tn.Event) {
		f.v.Pending = ev.Value != f.v.Name
		f.v.Draft = ev.Value
		f.v.Alert, f.v.Status = false, ""
		a.Update()
	})
	a.On("hover", func(ev tn.Event) {
		if !f.v.Pending && f.editor.Hover(ev.Value) {
			f.refresh()
		}
	})
	a.On("view", func(ev tn.Event) { f.handle("view", ev.Value) })
	a.On("pick", func(ev tn.Event) { f.handle("select", ev.Value) })
	a.On("point", func(ev tn.Event) { f.handle("point", ev.Value) })
	a.On("drop", func(ev tn.Event) { f.handle("drop", ev.Value) })
	a.On("move", func(ev tn.Event) { f.handle("move", ev.Value) })
	a.On("rename", func(tn.Event) { f.handle("rename", "") })
	a.On("action", func(ev tn.Event) { f.handle(ev.Value, "") })
}
