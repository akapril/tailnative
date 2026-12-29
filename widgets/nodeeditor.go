package widgets

import "github.com/akapril/tailnative/component"

// NodeEditor draws a grid of draggable cards over a directed network.
// Header actions such as connect and delete stay under application control.
func NodeEditor() component.Definition {
	return component.Definition{
		Name: "ui-node-editor",
		Template: `<div type="stage" id="{{@id}}" key="editor-{{@id}}" class="{{@class}} w-[{{ {{@data}}.Width}}px] h-[{{ {{@data}}.Height}}px]">
 <canvas key="wires" id="{{@id}}-edges" value="{{ {{@data}}.Scene}}"/>
 {{range {{@data}}.Empty}}
 <div id="{{@id}}-cell-{{.Slot}}" type="drop-target" key="empty-{{.Slot}}" x="{{.X}}" y="{{.Y}}" value="{{.Slot}}" on:drop="{{@on:drop}}" class="w-36 h-12 rounded-xl items-center justify-end {{if .Hover}}{{@hover-class}}{{end}}">
  <button id="{{@id}}-move-{{.Slot}}" value="{{.Slot}}" on:click="{{@on:move}}" class="w-16 h-6 text-xs rounded-lg {{@empty-class}}">{{@empty-label}}</button>
 </div>
 {{end}}
 {{range {{@data}}.Cards}}
 <div id="{{@id}}-cell-{{.Slot}}" type="drop-target" key="node-{{.ID}}" x="{{.X}}" y="{{.Y}}" value="{{.Slot}}" on:drop="{{@on:drop}}" class="w-36 h-12 flex-row items-center rounded-xl p-1 gap-1 {{if .Hover}}{{@hover-class}}{{else if .Selected}}{{@frame-active-class}}{{else}}{{@frame-class}}{{end}}">
  <div id="{{@id}}-drag-{{.ID}}" type="drag-source" value="{{.ID}}" on:drop="{{@on:drop}}" on:dragover="{{@on:dragover}}" class="w-7 h-10 items-center justify-center rounded-lg gap-1 {{@handle-class}}">` + gripBars + `</div>
  <button id="{{@id}}-node-{{.ID}}" value="{{.ID}}" on:click="{{@on:select}}" class="flex-1 h-10 text-sm font-semibold rounded-lg truncate {{if .Selected}}{{@selected-class}}{{else if .Adjacent}}{{@adjacent-class}}{{else}}{{@node-class}}{{end}}">{{.Caption}}</button>
 </div>
 {{end}}
</div>`,
		Defaults: map[string]string{
			"data": ".Editor", "class": "rounded-xl bg-slate-50 dark:bg-slate-900", "on:dragover": "",
			"empty-label": "···", "empty-class": "bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400",
			"node-class":         "bg-white text-slate-700 dark:bg-slate-700 dark:text-white",
			"selected-class":     "bg-indigo-600 text-white dark:bg-indigo-500",
			"adjacent-class":     "bg-[#ccf4ef] text-[#115e59] dark:bg-[#135c59] dark:text-[#bafaf0]",
			"frame-active-class": "bg-indigo-500", "frame-class": "bg-slate-200 dark:bg-slate-600",
			"hover-class": "bg-emerald-400", "handle-class": "bg-slate-100 dark:bg-slate-800", "bar-class": "bg-slate-400",
		},
	}
}
