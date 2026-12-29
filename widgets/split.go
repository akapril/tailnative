package widgets

import "github.com/akapril/tailnative/component"

// SplitPane lays out first and second slots along the configured axis.
// Forward the divider's absolute logical coordinate to splitpane.Pane.Action.
func SplitPane() component.Definition {
	return component.Definition{
		Name: "ui-split-pane",
		Template: `<div id="{{@id}}" type="split" class="{{@class}}">
 {{if not {{@data}}.FirstHidden}}
 <div id="{{@id}}-first" key="first" min="{{ {{@data}}.Min}}" class="flex-1 h-full {{@first-class}}">{{@slot.first}}</div>
 {{end}}
 {{if not {{@data}}.FirstHidden}}{{if not {{@data}}.SecondHidden}}
 <div id="{{@id}}-divider" key="divider" type="split-{{ {{@data}}.Axis}}" value="{{ {{@data}}.Size}}" disabled="{{@disabled}}" on:drag="{{@on:drag}}" class="items-center justify-center {{@divider-class}}">
   <div class='rounded-sm {{@grip-class}} {{if eq {{@data}}.Axis "y"}}w-10 h-1{{else}}w-1 h-10{{end}}'></div>
 </div>
 {{end}}{{end}}
 {{if not {{@data}}.SecondHidden}}
 <div id="{{@id}}-second" key="second" min="{{ {{@data}}.MinSecond}}" class="flex-1 h-full {{@second-class}}">{{@slot.second}}</div>
 {{end}}
</div>`,
		Defaults: map[string]string{"data": ".Split", "class": "flex-1 h-full", "first-class": "", "second-class": "", "divider-class": "", "grip-class": "bg-slate-300 dark:bg-slate-600", "disabled": "false"},
	}
}
