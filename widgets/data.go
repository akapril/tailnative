package widgets

import "github.com/akapril/tailnative/component"

// FormField reserves one line for a validation message. Keeping the same
// children when an error appears avoids moving or remounting the input.
func FormField() component.Definition {
	return component.Definition{
		Name: "ui-form-field",
		Template: `<div class="{{@class}}">
  <span class="{{@label-class}}">{{@label}}</span>
  {{@slot}}
  <span id="{{@error-id}}" class="{{@error-class}}">{{@error}}</span>
 </div>`,
		Defaults: map[string]string{
			"class":       "flex-col gap-1 h-20",
			"label-class": "h-5 text-sm font-medium text-slate-600 dark:text-slate-300",
			"error-class": "h-4 truncate text-xs text-rose-600 dark:text-rose-400",
			"error-id":    "",
		},
	}
}

// DataTable binds a datatable.View at the path given in data. Event names
// belong to the caller. The default slot supplies actions beside the pager.
func DataTable() component.Definition {
	return component.Definition{
		Name: "ui-data-table",
		Template: `<div id="{{@id}}" class="{{@class}}">
  <div class="flex-row h-10 items-center px-3 gap-2 bg-slate-100 rounded-lg dark:bg-slate-800">
    <button id="{{@id}}-all" disabled="{{if {{@data}}.Rows}}false{{else}}true{{end}}" on:click="{{@on:all}}" class="w-5 h-5 rounded-md border font-bold text-sm {{if {{@data}}.AllSelected}}{{@checked-class}}{{else}}{{@unchecked-class}}{{end}}">{{if {{@data}}.AllSelected}}✓{{end}}</button>
    {{range {{@data}}.Headers}}
      {{if .Sortable}}
      <button id="{{@id}}-sort-{{.Key}}" value="{{.Key}}" on:click="{{@on:sort}}" class="{{.Width}} h-7 rounded-md text-sm font-semibold {{if .Sorted}}{{@sort-class}}{{else}}bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-200{{end}}">{{.Title}}</button>
      {{else}}
      <span class="{{.Width}} text-center text-sm font-semibold text-slate-600 dark:text-slate-200">{{.Title}}</span>
      {{end}}
    {{end}}
    <div class="w-14"></div>
  </div>
  {{if {{@data}}.Rows}}
  <div class="flex-1 flex-col gap-1">
    {{range {{@data}}.Rows}}
    <div id="{{@id}}-row-{{.ID}}" key="{{.ID}}" class="flex-row items-center px-3 gap-2 h-11 rounded-lg {{if .Active}}{{@active-class}}{{else if .Selected}}{{@selected-class}}{{else}}{{@row-class}}{{end}}">
      <button id="{{@id}}-toggle-{{.ID}}" value="{{.ID}}" on:click="{{@on:toggle}}" class="w-5 h-5 rounded-md border font-bold text-sm {{if .Selected}}{{@checked-class}}{{else}}{{@unchecked-class}}{{end}}">{{if .Selected}}✓{{end}}</button>
      {{range .Cells}}
      <span class="{{.Width}} text-center text-sm truncate text-slate-800 dark:text-slate-100 {{.Class}}">{{.Text}}</span>
      {{end}}
      <button id="{{@id}}-open-{{.ID}}" value="{{.ID}}" on:click="{{@on:open}}" class="w-14 h-7 rounded-md font-medium text-sm {{@open-class}}">{{@open-label}}</button>
    </div>
    {{end}}
  </div>
  {{else}}
  <div class="flex-1 flex-col items-center justify-center">
    <span id="{{@id}}-empty" class="text-base text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
  </div>
  {{end}}
  <div class="h-9 flex-row items-center gap-2">
    {{@slot}}
    <div class="flex-1"></div>
    {{@slot.navigation}}
    <span class="text-sm text-slate-500 dark:text-slate-300">{{ {{@data}}.Page}} / {{ {{@data}}.Pages}}</span>
    <button id="{{@id}}-prev" on:click="{{@on:prev}}" disabled="{{if eq {{@data}}.Page 1}}true{{else}}false{{end}}" class="{{@page-class}}">‹</button>
    <button id="{{@id}}-next" on:click="{{@on:next}}" disabled="{{if eq {{@data}}.Page {{@data}}.Pages}}true{{else}}false{{end}}" class="{{@page-class}}">›</button>
  </div>
 </div>`,
		Defaults: map[string]string{
			"data":            ".Table",
			"class":           "flex-1 flex-col gap-2",
			"open-label":      "Open",
			"empty-label":     "No results",
			"row-class":       "bg-slate-50 dark:bg-slate-900",
			"active-class":    "bg-emerald-50 border border-emerald-400 dark:bg-emerald-950",
			"selected-class":  "bg-emerald-50 dark:bg-emerald-950",
			"checked-class":   "bg-emerald-700 border-emerald-700 text-white",
			"unchecked-class": "bg-white border-slate-300 dark:bg-slate-800 dark:border-slate-500",
			"sort-class":      "bg-white text-emerald-700 dark:bg-slate-700 dark:text-emerald-400",
			"open-class":      "bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-100",
			"page-class":      "w-9 h-8 text-lg font-semibold rounded-md bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100",
		},
	}
}
