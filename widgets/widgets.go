// Package widgets supplies optional TailNative component definitions.
// Pass selected definitions to component.Compile, or register the full set
// with app.TemplateCompiler(widgets.All().Compile).
// Treat the exported definitions as read-only.
package widgets

import (
	"maps"

	"github.com/akapril/tailnative/component"
)

// Badge renders its text slot as a pill. Set tone to change just its colors.
var Badge = component.Definition{
	Name:     "ui-badge",
	Template: `<span id="{{@id}}" class="{{@class}} {{@tone}}">{{@slot}}</span>`,
	Defaults: map[string]string{
		"id":    "",
		"class": "w-16 h-6 rounded-full font-medium text-xs",
		"tone":  "bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-200",
	},
}

// Field places a label above the caller's control, preserving its bindings.
var Field = component.Definition{
	Name: "ui-field",
	Template: `<div class="{{@class}}">
		<span class="{{@label-class}}">{{@label}}</span>
		{{@slot}}
	</div>`,
	Defaults: map[string]string{
		"class":       "flex-1 flex-col gap-2",
		"label-class": "text-sm font-medium text-slate-600 dark:text-slate-300",
	},
}

// Search forwards changes to on:change, both Return and the search button
// to on:submit, and the clear button to on:clear. Its slot precedes the input.
var Search = component.Definition{
	Name: "ui-search",
	Template: `<div class="{{@class}}">
		{{@slot}}
		<input id="{{@id}}" class="{{@input-class}}" placeholder="{{@placeholder}}" value="{{@value}}" on:change="{{@on:change}}" on:submit="{{@on:submit}}" />
		<button id="{{@submit-id}}" on:click="{{@on:submit}}" class="{{@button-class}}">{{@submit-label}}</button>
		<button id="{{@clear-id}}" on:click="{{@on:clear}}" class="{{@button-class}}">{{@clear-label}}</button>
	</div>`,
	Defaults: map[string]string{
		"id":           "",
		"submit-id":    "",
		"clear-id":     "",
		"value":        "",
		"placeholder":  "Search",
		"submit-label": "Search",
		"clear-label":  "Clear",
		"class":        "flex-row h-9 items-center gap-2",
		"input-class":  "w-53 h-8 text-sm",
		"button-class": "w-15 h-8 text-sm rounded-md bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-slate-100",
	},
}

// Pager shows a label and two buttons bound to on:prev and on:next.
// Set prev-disabled and next-disabled at page boundaries. Any slot content
// appears before the label.
var Pager = component.Definition{
	Name: "ui-pager",
	Template: `<div class="{{@class}}">
		{{@slot}}
		<span class="{{@label-class}}">{{@label}}</span>
		<button id="{{@prev-id}}" on:click="{{@on:prev}}" disabled="{{@prev-disabled}}" class="{{@button-class}}">‹</button>
		<button id="{{@next-id}}" on:click="{{@on:next}}" disabled="{{@next-disabled}}" class="{{@button-class}}">›</button>
	</div>`,
	Defaults: map[string]string{
		"prev-id":       "",
		"next-id":       "",
		"prev-disabled": "false",
		"next-disabled": "false",
		"class":         "flex-row items-center gap-2 h-9",
		"label-class":   "text-sm text-slate-500 dark:text-slate-300",
		"button-class":  "w-9 h-8 text-lg font-semibold rounded-md bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100",
	},
}

// EmptyState shows a title and description with an optional actions slot.
var EmptyState = component.Definition{
	Name: "ui-empty-state",
	Template: `<div class="{{@class}}">
		<h2 class="{{@title-class}}">{{@title}}</h2>
		<p class="{{@description-class}}">{{@description}}</p>
		{{@slot.actions}}
	</div>`,
	Defaults: map[string]string{
		"class":             "flex-1 flex-col items-center justify-center gap-3 bg-slate-50 dark:bg-slate-800 rounded-lg",
		"title-class":       "font-semibold text-lg text-slate-800 dark:text-white",
		"description-class": "text-sm text-slate-500 dark:text-slate-300",
	},
}

// All returns independent definitions so callers can customize their defaults.
func All() component.Library {
	defs := component.Library{Badge, Field, Search, Pager, EmptyState}
	for i := range defs {
		defs[i].Defaults = maps.Clone(defs[i].Defaults)
	}
	return append(defs, FormField(), DataTable(), TreeView(), Tabs(), Dialog(), Toast(), Popover(), ContextMenu(), DatePicker(), ComboBox(), AutoComplete(), MultiSelect(), VirtualList(), TreeSelect(), Cascader(), Pagination(), AppShell(), Sidebar(), SplitPane(), Breadcrumb(), Toolbar(), CommandPalette(), DragHandle(), DropTarget(), SortableList(), Canvas(), RichText(), Markdown(), CodeEditor(), Chart(), Graph(), Diagram(), NodeEditor())
}
