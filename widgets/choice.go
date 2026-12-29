package widgets

import "github.com/akapril/tailnative/component"

// ComboBox searches a list while keeping the committed single choice visible.
func ComboBox() component.Definition {
	return choices("ui-combo-box", ".Combo", "Choose an option")
}

// AutoComplete keeps a native editor in the form even when suggestions close.
func AutoComplete() component.Definition {
	return choices("ui-auto-complete", ".Auto", "Type a value")
}

// MultiSelect keeps the panel open while the user toggles several stable IDs.
func MultiSelect() component.Definition {
	return choices("ui-multi-select", ".Multi", "Choose options")
}

const choiceField = "h-10 border rounded-lg border-slate-200 text-sm font-medium bg-white text-slate-800 dark:bg-slate-800 dark:text-slate-100 dark:border-slate-600"

const choiceInput = ` value="{{ {{@data}}.Query}}" on:change="{{@on:query}}" on:submit="{{@on:submit}}" on:up="{{@on:up}}" on:down="{{@on:down}}" on:escape="{{@on:escape}}"`

const choiceTrigger = `<button id="{{@id}}" disabled="{{@disabled}}" value="toggle" on:click="{{@on:action}}" class="{{@class}}">{{if {{@data}}.Label}}{{ {{@data}}.Label}}{{else}}{{@placeholder}}{{end}}   ▾</button>`
const choiceSearch = `<input id="{{@id}}-query" placeholder="{{@search-label}}" class="{{@input-class}}"` + choiceInput + `/>`
const choiceSearchClass = "h-9 rounded-md text-sm text-slate-800 bg-slate-50 dark:bg-slate-700 dark:text-white"
const choiceRowClass = `h-9 text-sm rounded-md font-medium {{if .Disabled}}{{@disabled-class}}{{else if .Active}}{{@active-class}}{{else if .Selected}}{{@selected-class}}{{else}}{{@item-class}}{{end}}`

func choiceDefaults(data, placeholder string) map[string]string {
	return map[string]string{
		"data": data, "placeholder": placeholder, "disabled": "false",
		"class":          choiceField,
		"panel-class":    "w-76 p-3 gap-2" + panelStyle,
		"active-class":   "bg-indigo-100 text-indigo-700 dark:bg-indigo-900 dark:text-indigo-100",
		"selected-class": "bg-emerald-50 text-emerald-700 dark:bg-emerald-900 dark:text-emerald-100",
		"item-class":     "bg-white text-slate-800 dark:bg-slate-800 dark:text-slate-100",
		"disabled-class": "text-slate-400 bg-slate-50 dark:bg-slate-800 dark:text-slate-500",
		"action-class":   "h-8" + quietStyle,
		"clear-label":    "Clear", "close-label": "Done", "empty-label": "No matches",
	}
}

// Keep the search editor and footer outside the results loop. No-match and
// page changes must not replace a focused editor or interrupt composition.
func choices(name, data, placeholder string) component.Definition {
	field := choiceTrigger
	search := choiceSearch
	summary := ``
	defaults := choiceDefaults(data, placeholder)
	if name == "ui-auto-complete" {
		field = `<div id="{{@id}}-field" class="{{@class}}">
   <input id="{{@id}}" disabled="{{@disabled}}" placeholder="{{@placeholder}}" class="{{@input-class}}"` + choiceInput + `/>
   <button id="{{@id}}-toggle" disabled="{{@disabled}}" value="toggle" on:click="{{@on:action}}" class="w-9 {{@action-class}}">▾</button>
  </div>`
		search = ""
		defaults["class"] = "h-10 flex-row items-center gap-1"
		defaults["input-class"] = "flex-1 h-10 rounded-md text-sm text-slate-800 bg-slate-50 dark:bg-slate-700 dark:text-white"
	} else {
		defaults["search-label"] = "Search"
		defaults["input-class"] = choiceSearchClass
	}
	if name == "ui-multi-select" {
		summary = `{{if {{@data}}.AtLimit}}<span id="{{@id}}-limit" class="h-5 text-xs text-amber-700 dark:text-amber-400">{{@limit-label}}</span>{{end}}`
		defaults["limit-label"] = "Selection limit reached"
	}
	row := `<button id="{{@id}}-opt-{{.ID}}" key="opt-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:select}}" class="` + choiceRowClass + `">{{if .Selected}}✓   {{end}}{{.Label}}</button>`
	return component.Definition{Name: name, Defaults: defaults, Template: choiceTemplate(field, search, row, summary)}
}

func choiceTemplate(field, search, row, summary string) string {
	return field + `
{{if {{@data}}.Open}}
<div id="{{@id}}-panel" key="choices-{{@id}}" overlay="popover" portal="root" anchor="{{@id}}" disabled="{{@disabled}}" class="{{@panel-class}}">
 ` + search + `
 <div class="flex-col gap-1">
 {{if {{@data}}.Rows}}
 {{range {{@data}}.Rows}}
  ` + row + `
 {{end}}
 {{else}}
  <span id="{{@id}}-empty" class="h-9 text-center text-sm text-slate-500 dark:text-slate-300">{{@empty-label}}</span>
 {{end}}
 </div>
 ` + summary + `
 <div class="flex-row items-center h-8 gap-1">
  <button id="{{@id}}-clear" value="clear" on:click="{{@on:action}}" class="w-15 {{@action-class}}">{{@clear-label}}</button>
  <div class="flex-1"></div>
  {{if ne {{@data}}.Pages 1}}
   <button id="{{@id}}-prev" value="prev" disabled="{{if {{@data}}.HasPrev}}false{{else}}true{{end}}" on:click="{{@on:action}}" class="w-8 {{@action-class}}">‹</button>
   <span class="w-14 text-center text-xs text-slate-500 dark:text-slate-300">{{ {{@data}}.Page}} / {{ {{@data}}.Pages}}</span>
   <button id="{{@id}}-next" value="next" disabled="{{if {{@data}}.HasNext}}false{{else}}true{{end}}" on:click="{{@on:action}}" class="w-8 {{@action-class}}">›</button>
  {{end}}
  <div class="flex-1"></div>
  <button id="{{@id}}-close" value="close" on:click="{{@on:action}}" class="w-15 {{@action-class}}">{{@close-label}}</button>
 </div>
</div>
{{end}}`
}
