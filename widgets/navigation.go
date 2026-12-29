package widgets

import "github.com/akapril/tailnative/component"

// TreeView renders one page of treeview.View. The disclosure button toggles
// a branch independently from the label's selection action.
func TreeView() component.Definition {
	return component.Definition{
		Name: "ui-tree-view",
		Template: `<div id="{{@id}}" class="{{@class}}">
   {{if {{@data}}.Rows}}
   <div class="flex-1 flex-col gap-1">
    {{range {{@data}}.Rows}}
    <div key="node-{{.ID}}" id="{{@id}}-row-{{.ID}}" class="flex-row h-9 items-center gap-1 pr-1 rounded-lg {{.Indent}} {{if .Selected}}{{@selected-class}}{{end}}">
     {{if .Branch}}
     <button id="{{@id}}-toggle-{{.ID}}" value="{{.ID}}" disabled="{{.Filtering}}" on:click="{{@on:toggle}}" class="w-7 h-7 rounded-md font-semibold text-lg {{@toggle-class}}">{{if .Expanded}}−{{else}}+{{end}}</button>
     {{else}}
     <span class="w-7 text-sm text-center text-slate-400">·</span>
     {{end}}
     <button id="{{@id}}-select-{{.ID}}" value="{{.ID}}" on:click="{{@on:select}}" disabled="{{.Disabled}}" class="{{@label-width}} h-8 rounded-md text-sm {{if .Branch}}font-semibold{{end}} {{if .Selected}}{{@selected-class}}{{else}}{{@item-class}}{{end}}">{{.Label}}</button>
    </div>
    {{end}}
   </div>
   {{else}}
   <div class="flex-1 items-center justify-center">
    <span id="{{@id}}-empty" class="text-sm text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
   </div>
   {{end}}
   <div class="h-8 items-center flex-row gap-2">
    {{@slot}}
    <div class="flex-1"></div>
    {{if {{@data}}.Rows}}{{if ne {{@data}}.Pages 1}}
     <span class="text-xs text-slate-500 dark:text-slate-300">{{ {{@data}}.Page}} / {{ {{@data}}.Pages}}</span>
     <button id="{{@id}}-prev" disabled="{{if eq {{@data}}.Page 1}}true{{else}}false{{end}}" on:click="{{@on:prev}}" class="{{@page-class}}">‹</button>
     <button id="{{@id}}-next" disabled="{{if eq {{@data}}.Page {{@data}}.Pages}}true{{else}}false{{end}}" on:click="{{@on:next}}" class="{{@page-class}}">›</button>
    {{end}}{{end}}
   </div>
  </div>`,
		Defaults: map[string]string{
			"data":           ".Tree",
			"label-width":    "flex-1",
			"class":          "flex-1 flex-col gap-2",
			"item-class":     "bg-white text-slate-700 dark:bg-slate-900 dark:text-slate-200",
			"selected-class": "bg-violet-100 text-violet-700 dark:bg-violet-950 dark:text-violet-100",
			"toggle-class":   "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
			"page-class":     "w-8 h-7 rounded-md text-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
			"empty-label":    "No matches",
		},
	}
}

// Tabs renders tabs.View as a single strip. The caller chooses how to render
// the active panel and handles close requests, including dirty documents.
func Tabs() component.Definition {
	return component.Definition{
		Name: "ui-tabs",
		Template: `<div id="{{@id}}" class="{{@class}}">
   {{if {{@data}}.Overflow}}
   <button id="{{@id}}-prev" disabled="{{if {{@data}}.HasPrev}}false{{else}}true{{end}}" on:click="{{@on:prev}}" class="{{@arrow-class}}">‹</button>
   {{end}}
   {{if {{@data}}.Items}}
    {{range {{@data}}.Items}}
    <div key="tab-{{.ID}}" id="{{@id}}-tab-{{.ID}}" class="flex-1 h-9 px-1 items-center flex-row rounded-lg {{if .Active}}{{@active-class}}{{else}}{{@item-class}}{{end}}">
      <button id="{{@id}}-activate-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:change}}" class="flex-1 h-8 text-sm font-medium {{if .Active}}{{@active-class}}{{else}}{{@item-class}}{{end}}">{{if .Dirty}}●  {{end}}{{.Label}}</button>
      {{if .Closable}}
      <button id="{{@id}}-close-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:close}}" class="w-6 h-6 rounded-md text-base {{if .Active}}{{@active-class}}{{else}}{{@item-class}}{{end}}">×</button>
      {{end}}
    </div>
    {{end}}
   {{else}}
   <span id="{{@id}}-empty" class="flex-1 text-sm text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
   {{end}}
   {{if {{@data}}.Overflow}}
   <button id="{{@id}}-next" disabled="{{if {{@data}}.HasNext}}false{{else}}true{{end}}" on:click="{{@on:next}}" class="{{@arrow-class}}">›</button>
   {{end}}
   {{@slot}}
  </div>`,
		Defaults: map[string]string{
			"class":        "flex-row items-center h-11 gap-1 p-1 rounded-xl bg-slate-100 dark:bg-slate-800",
			"data":         ".Tabs",
			"empty-label":  "No open tabs",
			"active-class": "bg-white text-violet-700 dark:bg-slate-700 dark:text-white",
			"item-class":   "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
			"arrow-class":  "w-7 h-7 rounded-md text-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
		},
	}
}
