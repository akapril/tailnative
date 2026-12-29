package widgets

import "github.com/akapril/tailnative/component"

// Sidebar binds a sidebar.View to a scrollable list of native buttons.
// The width toggle and optional footer remain outside the scrolling area.
func Sidebar() component.Definition {
	return component.Definition{
		Name: "ui-sidebar",
		Template: `<div id="{{@id}}" key="sidebar-{{@id}}" class="flex-col {{if {{@data}}.Collapsed}}{{@collapsed-class}}{{else}}{{@class}}{{end}}">
 <div class="h-10 flex-row items-center gap-1 {{if {{@data}}.Collapsed}}justify-center{{end}}">
  {{if not {{@data}}.Collapsed}}<span id="{{@id}}-title" class="flex-1 truncate {{@title-class}}">{{@title}}</span>{{end}}
  <button id="{{@id}}-toggle" key="toggle" value="toggle" on:click="{{@on:toggle}}" class="{{@toggle-class}}">{{if {{@data}}.Collapsed}}{{@expand-label}}{{else}}{{@collapse-label}}{{end}}</button>
 </div>
 <div id="{{@id}}-list" key="list" class="flex-1 overflow-y-auto gap-1 {{if {{@data}}.Collapsed}}pl-3{{end}}">
  {{if {{@data}}.Rows}}
   {{range {{@data}}.Rows}}
    <div key="row-{{.ID}}" class="h-10 flex-row items-center {{if not .Collapsed}}{{.Indent}}{{end}}">
     <button id="{{@id}}-item-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:select}}" class="flex-1 {{@button-class}} {{if .Disabled}}{{@disabled-class}}{{else if .Selected}}{{@active-class}}{{else}}{{@item-class}}{{end}}">{{if .Collapsed}}{{.Short}}{{else}}{{.Display}}{{end}}</button>
    </div>
   {{end}}
  {{else}}
   <span id="{{@id}}-empty" class="h-8 truncate text-xs text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
  {{end}}
 </div>
 {{@slot}}
</div>`,
		Defaults: map[string]string{
			"data": ".Nav", "title": "Navigation", "empty-label": "No pages", "collapse-label": "‹", "expand-label": "›",
			"class":           "w-56 h-full px-3 py-4 gap-3 bg-slate-100 dark:bg-slate-900",
			"collapsed-class": "w-20 h-full px-2 py-4 gap-3 bg-slate-100 dark:bg-slate-900",
			"title-class":     "text-sm font-bold text-slate-600 dark:text-slate-200",
			"toggle-class":    "w-10 h-8 rounded-lg text-lg font-semibold bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
			"button-class":    "h-9 rounded-lg text-sm font-medium",
			"active-class":    "bg-indigo-600 text-white dark:bg-indigo-500",
			"item-class":      "bg-slate-100 text-slate-700 dark:bg-slate-900 dark:text-slate-200",
			"disabled-class":  "bg-slate-100 text-slate-400 dark:bg-slate-900 dark:text-slate-500",
		},
	}
}

// Breadcrumb renders the active path from a sidebar.View. Only enabled
// ancestors dispatch on:select. The current page is a read-only label.
func Breadcrumb() component.Definition {
	return component.Definition{
		Name: "ui-breadcrumb",
		Template: `<div id="{{@id}}" key="breadcrumb-{{@id}}" class="{{@class}}">
 {{if {{@data}}.Crumbs}}
  {{range {{@data}}.Crumbs}}
   {{if .Current}}
    <span id="{{@id}}-current" key="current" class="flex-1 truncate {{@current-class}}">{{.Label}}</span>
   {{else if .Ellipsis}}
    <span id="{{@id}}-gap" key="gap" class="w-8 text-center {{@separator-class}}">…  {{@separator}}</span>
   {{else}}
    <button id="{{@id}}-item-{{.ID}}" key="crumb-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:select}}" class="{{@item-class}}">{{.Display}}</button>
    <span key="sep-{{.ID}}" class="w-3 text-center {{@separator-class}}">{{@separator}}</span>
   {{end}}
  {{end}}
 {{else}}
  <span id="{{@id}}-empty" class="flex-1 truncate {{@current-class}}">{{@empty-label}}</span>
 {{end}}
</div>`,
		Defaults: map[string]string{
			"data": ".Nav", "separator": "›", "empty-label": "No selection",
			"class":           "flex-row items-center h-9 gap-1",
			"item-class":      "w-18 h-8 rounded-lg text-sm font-medium bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
			"separator-class": "text-sm text-slate-400 dark:text-slate-500",
			"current-class":   "text-sm font-semibold text-slate-900 dark:text-white",
		},
	}
}
