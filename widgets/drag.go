package widgets

import "github.com/akapril/tailnative/component"

const gripBars = `<div class="h-1 w-4 rounded-sm {{@bar-class}}"></div><div class="h-1 w-4 rounded-sm {{@bar-class}}"></div>`

// DragHandle is an in-window pointer source. Keep text and buttons outside it.
func DragHandle() component.Definition {
	return component.Definition{
		Name:     "ui-drag-handle",
		Template: `<div id="{{@id}}" type="drag-source" value="{{@value}}" disabled="{{@disabled}}" on:dragover="{{@on:dragover}}" on:drop="{{@on:drop}}" class="items-center justify-center gap-1 {{@class}}">` + gripBars + `</div>`,
		Defaults: map[string]string{"class": "w-10 h-10 rounded-lg bg-slate-100 dark:bg-slate-700", "bar-class": "bg-slate-400 dark:bg-slate-300", "disabled": "false", "on:dragover": ""},
	}
}

// DropTarget accepts handles bound to the same on:drop handler.
func DropTarget() component.Definition {
	return component.Definition{
		Name:     "ui-drop-target",
		Template: `<div id="{{@id}}" type="drop-target" value="{{@value}}" disabled="{{@disabled}}" on:drop="{{@on:drop}}" class="{{@class}}">{{@slot}}</div>`,
		Defaults: map[string]string{"class": "flex-1", "disabled": "false"},
	}
}

// SortableList expands a sortablelist.View. The optional default slot sees
// a sortablelist.Row and follows its label button.
func SortableList() component.Definition {
	return component.Definition{
		Name: "ui-sortable-list",
		Template: `<div id="{{@id}}" class="{{@class}}">
 {{if {{@data}}.Rows}}
 {{range {{@data}}.Rows}}
 <div id="{{@id}}-row-{{.ID}}" key="row-{{.ID}}" type="drop-target" value="{{.ID}}" on:drop="{{@on:drop}}" disabled="{{.Disabled}}" class="flex-row items-center {{@row-class}} {{if .Hover}}{{@hover-class}}{{else if .Selected}}{{@active-class}}{{else}}{{@item-class}}{{end}}">
  <div id="{{@id}}-drag-{{.ID}}" type="drag-source" value="{{.ID}}" on:drop="{{@on:drop}}" on:dragover="{{@on:dragover}}" disabled="{{.Disabled}}" class="items-center justify-center gap-1 {{@handle-class}}">` + gripBars + `</div>
  <button id="{{@id}}-select-{{.ID}}" value="{{.ID}}" on:click="{{@on:select}}" disabled="{{.Disabled}}" class="{{@label-class}}">{{.Label}}</button>
  {{@slot}}
  <button id="{{@id}}-up-{{.ID}}" value="{{.ID}}" on:click="{{@on:up}}" disabled="{{.First}}" class="{{@button-class}}">{{@up-label}}</button>
  <button id="{{@id}}-down-{{.ID}}" value="{{.ID}}" on:click="{{@on:down}}" disabled="{{.Last}}" class="{{@button-class}}">{{@down-label}}</button>
 </div>
 {{end}}
 {{else}}
 <span id="{{@id}}-empty" class="{{@empty-class}}">{{@empty-label}}</span>
 {{end}}
</div>`,
		Defaults: map[string]string{
			"data": ".List", "class": "gap-2", "row-class": "h-14 rounded-lg px-2 gap-2", "item-class": "bg-white dark:bg-slate-800", "active-class": "bg-indigo-100 dark:bg-indigo-900", "hover-class": "bg-emerald-100 dark:bg-emerald-900",
			"handle-class": "h-10 w-9", "bar-class": "bg-slate-400 dark:bg-slate-300",
			"label-class":  "h-9 flex-1 text-sm font-medium bg-slate-100 dark:bg-slate-700 text-slate-800 dark:text-white",
			"button-class": "h-8 w-8 rounded-lg bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-white", "up-label": "↑", "down-label": "↓", "empty-class": "h-12 text-center text-slate-500 dark:text-slate-300", "empty-label": "No items", "on:dragover": "",
		},
	}
}
