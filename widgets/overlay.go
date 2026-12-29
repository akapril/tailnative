package widgets

import "github.com/akapril/tailnative/component"

const panelStyle = " flex-col rounded-xl shadow-md border bg-white border-slate-200 dark:bg-slate-800 dark:border-slate-600"
const titleStyle = "flex-1 text-base font-semibold text-slate-900 dark:text-white"
const quietStyle = " rounded-lg text-sm font-medium bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-100"
const closeStyle = "w-7 h-7" + quietStyle

// Dialog renders a centered panel and blocks underlying controls. Put body
// content in its default slot. The caller decides when to close on confirm.
func Dialog() component.Definition {
	return component.Definition{
		Name: "ui-dialog",
		Template: `<div overlay="dialog" key="dialog-{{@id}}" id="{{@id}}" class="{{@class}}">
 <h2 id="{{@id}}-title" class="{{@title-class}}">{{@title}}</h2>
 {{@slot}}
 <div class="flex-row h-9 gap-2 justify-end">
  <button id="{{@id}}-cancel" on:click="{{@on:cancel}}" class="{{@cancel-class}}">{{@cancel-label}}</button>
  <button id="{{@id}}-confirm" disabled="{{@disabled}}" on:click="{{@on:confirm}}" class="{{@confirm-class}}">{{@confirm-label}}</button>
 </div>
</div>`,
		Defaults: map[string]string{
			"class":        "w-104 p-6 gap-5" + panelStyle,
			"title-class":  "h-7 text-lg font-semibold text-slate-900 dark:text-white",
			"cancel-label": "Cancel", "confirm-label": "Confirm", "disabled": "false",
			"cancel-class":  "w-22 h-9" + quietStyle,
			"confirm-class": "w-26 h-9 rounded-lg font-semibold text-sm text-white bg-indigo-600 dark:bg-indigo-500",
		},
	}
}

// Toast presents a non-blocking message at the bottom of the window.
// The optional slot is for a short action such as Undo.
func Toast() component.Definition {
	return component.Definition{
		Name: "ui-toast",
		Template: `<div overlay="toast" key="toast-{{@id}}" id="{{@id}}" class="{{@class}}">
 <span id="{{@id}}-message" class="{{@message-class}}">{{@message}}</span>
 {{@slot}}
 <button id="{{@id}}-close" on:click="{{@on:close}}" class="{{@close-class}}">{{@close-label}}</button>
</div>`,
		Defaults: map[string]string{
			"class":         "w-96 h-14 px-4 gap-2 flex-row items-center rounded-xl shadow-md bg-slate-900 dark:bg-slate-100",
			"message-class": "flex-1 text-sm font-medium truncate text-white dark:text-slate-900",
			"close-class":   "w-7 h-7 rounded-md text-base text-slate-200 bg-slate-700 dark:text-slate-700 dark:bg-slate-200",
			"close-label":   "×",
		},
	}
}

const panelHeader = `<div class="flex-row h-7 gap-2 items-center">
 <span id="{{@id}}-title" class="{{@title-class}}">{{@title}}</span>
 <button id="{{@id}}-close" on:click="{{@on:close}}" class="{{@close-class}}">{{@close-label}}</button>
</div>`

// Popover displays arbitrary controls next to a trigger's ID.
func Popover() component.Definition {
	return component.Definition{
		Name: "ui-popover",
		Template: `<div overlay="popover" anchor="{{@anchor}}" key="popover-{{@id}}" id="{{@id}}" class="{{@class}}">` +
			panelHeader + `{{@slot}}</div>`,
		Defaults: map[string]string{
			"class":       "w-72 gap-3 p-4" + panelStyle,
			"title-class": titleStyle, "close-class": closeStyle, "close-label": "×",
		},
	}
}

// ContextMenu renders overlay.Item actions. The selection event carries an
// action ID. Use the trigger's stored value for the target of the action.
func ContextMenu() component.Definition {
	return component.Definition{
		Name: "ui-context-menu",
		Template: `<div overlay="menu" anchor="{{@anchor}}" key="menu-{{@id}}" id="{{@id}}" class="{{@class}}">` +
			panelHeader + `
 {{range {{@items}}}}
 <button key="item-{{.ID}}" id="{{@id}}-item-{{.ID}}" value="{{.ID}}" disabled="{{.Disabled}}" on:click="{{@on:select}}" class="h-9 rounded-md text-sm font-medium {{if .Disabled}}{{@disabled-class}}{{else if .Active}}{{@active-class}}{{else if .Danger}}{{@danger-class}}{{else}}{{@item-class}}{{end}}">{{.Label}}</button>
 {{end}}
</div>`,
		Defaults: map[string]string{
			"class":       "w-56 gap-1 p-3" + panelStyle,
			"title-class": "flex-1 text-xs font-semibold text-slate-500 dark:text-slate-300",
			"close-label": "×", "close-class": closeStyle, "items": ".Items",
			"active-class":   "bg-indigo-100 text-indigo-700 dark:bg-indigo-900 dark:text-indigo-100",
			"danger-class":   "bg-rose-50 text-rose-700 dark:bg-rose-950 dark:text-rose-100",
			"disabled-class": "bg-white text-slate-400 dark:bg-slate-800 dark:text-slate-500",
			"item-class":     "bg-white text-slate-700 dark:bg-slate-800 dark:text-slate-100",
		},
	}
}
