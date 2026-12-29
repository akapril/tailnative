package widgets

import "github.com/akapril/tailnative/component"

// TreeSelect renders an expandable, searchable treeselect.View.
func TreeSelect() component.Definition {
	d := hierarchy("ui-tree-select", ".TreeSelect", "Choose a node",
		choiceSearch,
		`<div key="node-{{.ID}}" class="h-9 flex-row items-center gap-1 {{.Indent}}">
		{{if .Branch}}
		  <button id="{{@id}}-toggle-{{.ID}}" value="{{.ID}}" disabled="{{.Filtering}}" on:click="{{@on:toggle}}" class="w-8 {{@action-class}}">{{if .Expanded}}−{{else}}+{{end}}</button>
		{{else}}<span class="w-8 text-center text-slate-400">·</span>{{end}}
		<button id="{{@id}}-opt-{{.ID}}" value="{{.ID}}" on:click="{{@on:select}}" disabled="{{.Disabled}}" class="flex-1 `+choiceRowClass+`">{{if .Selected}}✓   {{end}}{{.Label}}</button>
	</div>`)
	d.Defaults["input-class"] = choiceSearchClass
	d.Defaults["search-label"] = "Search"
	return d
}

// Cascader renders one level of a cascader.View, with a return button
// and a breadcrumb for unfinished navigation.
func Cascader() component.Definition {
	d := hierarchy("ui-cascader", ".Cascader", "Choose a leaf",
		`<div class="flex-row items-center h-9 gap-2">
		 {{if {{@data}}.HasBack}}
		  <button id="{{@id}}-back" value="back" on:click="{{@on:action}}" class="w-18 {{@action-class}}">{{@back-label}}</button>
		 {{end}}
		 <span id="{{@id}}-trail" class="flex-1 text-sm font-medium truncate text-slate-700 dark:text-slate-200">{{if {{@data}}.HasBack}}{{ {{@data}}.Trail}}{{else}}{{@root-label}}{{end}}</span>
		</div>`,
		`<button id="{{@id}}-opt-{{.ID}}" key="node-{{.ID}}" value="{{.ID}}" on:click="{{@on:select}}" disabled="{{.Disabled}}" class="`+choiceRowClass+`">{{if .Selected}}✓   {{end}}{{.Label}}{{if .Branch}}   ›{{end}}</button>`)
	d.Defaults["back-label"] = "‹ Back"
	d.Defaults["root-label"] = "All"
	return d
}

func hierarchy(name, data, placeholder, header, row string) component.Definition {
	defaults := choiceDefaults(data, placeholder)
	defaults["panel-class"] = "w-80 p-3 gap-2" + panelStyle
	return component.Definition{Name: name, Defaults: defaults, Template: choiceTemplate(choiceTrigger, header, row, "")}
}
