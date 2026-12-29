package widgets

import "github.com/akapril/tailnative/component"

// Pagination binds a pagination.View. All buttons and the optional jump
// editor use on:action. Forward the event value to Pager.Action.
func Pagination() component.Definition {
	return component.Definition{
		Name: "ui-pagination",
		Template: `<div id="{{@id}}" class="{{@class}}">
  {{if {{@data}}.Compact}}{{if ne {{@data}}.Pages 1}}
    <button key="first" id="{{@id}}-page-1" value="1" on:click="{{@on:action}}" disabled="{{if not {{@data}}.HasPrev}}true{{else}}false{{end}}" class="w-8 h-8 text-lg {{@button-class}}">«</button>
  {{end}}{{end}}
  <button key="prev" id="{{@id}}-prev" value="prev" on:click="{{@on:action}}" disabled="{{if not {{@data}}.HasPrev}}true{{else}}false{{end}}" class="w-8 h-8 text-lg {{@button-class}}">‹</button>
  {{if not {{@data}}.Items}}
    <span id="{{@id}}-empty" class="w-32 h-8 text-sm text-center {{@label-class}}">{{@empty-label}}</span>
  {{else if {{@data}}.Compact}}
    <span class="flex-1 h-8 text-xs text-center truncate {{@label-class}}">{{ {{@data}}.Page}} / {{ {{@data}}.Pages}}</span>
  {{else}}
    {{range {{@data}}.Items}}
      {{if .Number}}
        <button key="page-{{.Number}}" id="{{@id}}-page-{{.Number}}" value="{{.Number}}" on:click="{{@on:action}}" class="h-8 text-xs font-medium {{if .Wide}}w-13{{else}}w-8{{end}} {{if .Current}}{{@active-class}}{{else}}{{@button-class}}{{end}}">{{.Number}}</button>
      {{else}}
        <span class="w-8 h-8 text-center text-sm {{@label-class}}">…</span>
      {{end}}
    {{end}}
  {{end}}
  <button key="next" id="{{@id}}-next" value="next" on:click="{{@on:action}}" disabled="{{if not {{@data}}.HasNext}}true{{else}}false{{end}}" class="w-8 h-8 text-lg {{@button-class}}">›</button>
  {{if {{@data}}.Compact}}{{if ne {{@data}}.Pages 1}}
    <button key="last" id="{{@id}}-page-{{ {{@data}}.Pages}}" value="{{ {{@data}}.Pages}}" on:click="{{@on:action}}" disabled="{{if not {{@data}}.HasNext}}true{{else}}false{{end}}" class="w-8 h-8 text-lg {{@button-class}}">»</button>
  {{end}}{{end}}
  {{if {{@jump}}}}
    {{if ne {{@data}}.Pages 1}}
      <input key="jump-{{ {{@data}}.Page}}" id="{{@id}}-jump" on:submit="{{@on:action}}" class="{{@input-class}}" placeholder="{{@jump-label}}"/>
    {{end}}
  {{end}}
</div>`,
		Defaults: map[string]string{
			"data": ".Pagination", "jump": "false", "jump-label": "Go to", "empty-label": "No results",
			"class":        "flex-row h-9 items-center gap-1",
			"button-class": "rounded-md bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
			"active-class": "rounded-md bg-indigo-600 text-white dark:bg-indigo-500",
			"label-class":  "text-slate-500 dark:text-slate-300",
			"input-class":  "w-20 h-8 text-sm bg-slate-50 text-slate-800 dark:bg-slate-800 dark:text-slate-100",
		},
	}
}
