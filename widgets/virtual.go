package widgets

import "github.com/akapril/tailnative/component"

// VirtualList renders the default slot once per row of a virtuallist.View.
// The list owns height, vertical spacing and scroll identity. Give each row
// the same height and keep editable state outside the mounted controls.
func VirtualList() component.Definition {
	return component.Definition{
		Name: "ui-virtual-list",
		Template: `<div id="{{@id}}" key="list-{{@id}}-{{ {{@data}}.Generation}}" class="{{@class}} overflow-y-auto h-[{{ {{@data}}.Height}}px]" on:scroll="{{@on:scroll}}">
 {{if {{@data}}.Top}}<div key="top" class="h-[{{ {{@data}}.Top}}px]"></div>{{end}}
 {{if {{@data}}.Rows}}
 {{range {{@data}}.Rows}}
  <div key="row-{{.Index}}" class="h-[{{.Height}}px]">{{@slot}}</div>
 {{end}}
 {{else}}
 <span id="{{@id}}-empty" class="{{@empty-class}}">{{@empty-label}}</span>
 {{end}}
 {{if {{@data}}.Bottom}}<div key="bottom" class="h-[{{ {{@data}}.Bottom}}px]"></div>{{end}}
</div>`,
		Defaults: map[string]string{"data": ".List", "class": "", "empty-label": "No results", "empty-class": "h-10 text-sm text-center text-slate-500 dark:text-slate-300"},
	}
}
