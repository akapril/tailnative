package widgets

import "github.com/akapril/tailnative/component"

// CommandPalette renders a commandpalette.View as a modal search panel.
// Place it under the root or in the AppShell overlays slot.
func CommandPalette() component.Definition {
	return component.Definition{
		Name: "ui-command-palette",
		Template: `{{if {{@data}}.Open}}
<div id="{{@id}}" key="palette-{{@id}}" overlay="dialog" class="{{@class}}">
 <div class="flex-row h-8 items-center gap-2">
  <span id="{{@id}}-title" class="{{@title-class}}">{{@title}}</span>
  <button id="{{@id}}-close" value="close" on:click="{{@on:action}}" class="w-16 {{@action-class}}">{{@close-label}}</button>
 </div>
 <input id="{{@id}}-query" type="search-command" placeholder="{{@placeholder}}" class="{{@input-class}}"` + choiceInput + `/>
 <div class="flex-col gap-1 h-[{{ {{@data}}.ResultsHeight}}px]">
 {{if {{@data}}.Rows}}
 {{range {{@data}}.Rows}}
  <div key="cmd-{{.ID}}" class="flex-row items-center h-10 gap-2">
   <button id="{{@id}}-opt-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:select}}" class="flex-1 h-10 text-sm font-medium rounded-lg truncate {{if .Disabled}}{{@disabled-class}}{{else if .Active}}{{@active-class}}{{else}}{{@item-class}}{{end}}">{{.Label}}</button>
   {{if .Shortcut}}<span class="w-28 text-xs truncate text-right text-slate-500 dark:text-slate-300">{{.Shortcut}}</span>{{end}}
  </div>
 {{end}}
 {{else}}
  <span id="{{@id}}-empty" class="h-10 text-center text-sm text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
 {{end}}
 </div>
 <div class="flex-row h-8 items-center gap-1">
  <span class="flex-1 truncate text-xs text-slate-500 dark:text-slate-300">{{@hint-label}}</span>
  {{if ne {{@data}}.Pages 1}}
   <button id="{{@id}}-prev" value="prev" disabled="{{if {{@data}}.HasPrev}}false{{else}}true{{end}}" on:click="{{@on:action}}" class="w-8 {{@action-class}}">‹</button>
   <span class="w-14 text-center text-xs text-slate-500 dark:text-slate-300">{{ {{@data}}.Page}} / {{ {{@data}}.Pages}}</span>
   <button id="{{@id}}-next" value="next" disabled="{{if {{@data}}.HasNext}}false{{else}}true{{end}}" on:click="{{@on:action}}" class="w-8 {{@action-class}}">›</button>
  {{end}}
 </div>
</div>
{{end}}`,
		Defaults: map[string]string{
			"data": ".Palette", "title": "Commands", "placeholder": "Search commands",
			"close-label": "Close", "empty-label": "No matches", "hint-label": "↑ ↓    Enter    Esc",
			"class":          "w-120 p-4 gap-3" + panelStyle,
			"title-class":    titleStyle + " truncate",
			"input-class":    "h-10 rounded-lg text-sm text-slate-900 bg-slate-100 dark:bg-slate-700 dark:text-white",
			"item-class":     "bg-slate-50 text-slate-800 dark:bg-slate-700 dark:text-slate-100",
			"active-class":   "bg-indigo-600 text-white dark:bg-indigo-500",
			"disabled-class": "bg-slate-50 text-slate-400 dark:bg-slate-800 dark:text-slate-500",
			"action-class":   "h-8" + quietStyle,
		},
	}
}
