package widgets

import "github.com/akapril/tailnative/component"

// Graph renders a graph.View with native buttons over the routed scene.
func Graph() component.Definition { return network("ui-graph", ".Graph") }

// Diagram renders the graph.View produced by diagram.Layout.
func Diagram() component.Definition { return network("ui-diagram", ".Diagram") }

func network(name, data string) component.Definition {
	return component.Definition{Name: name, Template: `<div id="{{@id}}" key="network-{{@id}}" type="stage" class="{{@class}} w-[{{ {{@data}}.Width}}px] h-[{{ {{@data}}.Height}}px]">
 <canvas id="{{@id}}-edges" key="edges" value="{{ {{@data}}.Scene}}"/>
 {{range {{@data}}.Nodes}}
  <button id="{{@id}}-node-{{.ID}}" key="node-{{.ID}}" x="{{.X}}" y="{{.Y}}" value="{{.ID}}" on:click="{{@on:select}}" class="w-[{{.W}}px] h-[{{.H}}px] rounded-lg text-sm font-semibold truncate {{if .Selected}}{{@selected-class}}{{else if .Adjacent}}{{@adjacent-class}}{{else}}{{@node-class}}{{end}}">{{.Caption}}</button>
 {{end}}
</div>`, Defaults: map[string]string{
		"data": data, "class": "rounded-xl bg-slate-50 dark:bg-slate-900",
		"node-class":     "bg-indigo-100 text-indigo-900 dark:bg-slate-700 dark:text-slate-100",
		"selected-class": "bg-indigo-600 text-white dark:bg-indigo-500",
		"adjacent-class": "bg-[#ccf4ef] text-[#115e59] dark:bg-[#135c59] dark:text-[#bafaf0]",
	}}
}
