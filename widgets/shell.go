package widgets

import "github.com/akapril/tailnative/component"

// AppShell arranges a header, sidebar, flexible main area and footer.
// Named slots are inserted directly, so omitted controls leave no gaps.
// The overlays slot puts in-window panels at the root level.
func AppShell() component.Definition {
	return component.Definition{
		Name: "ui-app-shell",
		Template: `<div id="{{@id}}" class="{{@class}} flex-col">
  {{@slot.header}}
  <div id="{{@id}}-body" key="{{@id}}-body" class="{{@body-class}} flex-1 flex-row">
    {{@slot.sidebar}}
    <div id="{{@id}}-main" key="{{@id}}-main" class="{{@main-class}} flex-1 h-full flex-col">
      {{@slot}}
    </div>
  </div>
  {{@slot.footer}}
  {{@slot.overlays}}
</div>`,
		Defaults: map[string]string{
			"id": "shell", "class": "bg-slate-50 dark:bg-slate-950",
			"body-class": "", "main-class": "",
		},
	}
}

// Toolbar renders a toolbar.View using native buttons. The optional left
// and right slots flank the actions. The default slot follows the left slot.
func Toolbar() component.Definition {
	return component.Definition{
		Name: "ui-toolbar",
		Template: `<div id="{{@id}}" key="toolbar-{{@id}}" class="{{@class}}">
  {{@slot.left}}
  {{@slot}}
  {{range {{@data}}.Actions}}
    <button key="action-{{.ID}}" id="{{@id}}-action-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:action}}" class="{{@action-class}} {{if .Disabled}}{{@disabled-class}}{{else if .Active}}{{@active-class}}{{else}}{{@item-class}}{{end}}">{{.Label}}</button>
  {{end}}
  {{@slot.right}}
</div>`,
		Defaults: map[string]string{
			"data":           ".Toolbar",
			"class":          "flex-row items-center h-14 gap-2 px-4 bg-white dark:bg-slate-900",
			"action-class":   "h-8 rounded-lg text-sm font-medium",
			"active-class":   "bg-indigo-600 text-white dark:bg-indigo-500",
			"item-class":     "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-100",
			"disabled-class": "bg-slate-50 text-slate-400 dark:bg-slate-800 dark:text-slate-500",
		},
	}
}
