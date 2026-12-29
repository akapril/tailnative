package widgets

import "github.com/akapril/tailnative/component"

// Chart binds a chart.View. The native category buttons send the zero-based
// index as a decimal string to on:select. Refresh the layout after selection.
func Chart() component.Definition {
	return component.Definition{
		Name: "ui-chart",
		Template: `<div id="{{@id}}" class="w-[{{ {{@data}}.Width}}px] h-[{{ {{@data}}.Height}}px] px-4 flex-col rounded-xl {{@class}}">
  <div id="{{@id}}-legend" class="flex-row h-11 gap-2 items-center">
    {{range {{@data}}.Legend}}
      <div class="flex-1 flex-row items-center gap-2 h-7">
        <div class="w-3 h-3 rounded bg-[#{{.Color}}]"></div>
        <span class="flex-1 truncate text-sm font-medium {{@text-class}}">{{.Name}}</span>
      </div>
    {{end}}
  </div>
  <div class="flex-row h-[{{ {{@data}}.PlotHeight}}px]">
    <div id="{{@id}}-axis" class="w-18 h-full pr-2">
      {{range {{@data}}.Ticks}}
        <div class="h-[{{.Height}}px]">
          <span class="h-5 text-xs text-right {{@axis-class}}">{{.Label}}</span>
        </div>
      {{end}}
    </div>
    <canvas id="{{@id}}-plot" class="w-[{{ {{@data}}.PlotWidth}}px] h-full" value="{{ {{@data}}.Plot}}"/>
  </div>
  <div class="h-10 flex-row items-center">
    <div class="w-18"></div>
    {{range {{@data}}.Points}}
      <div key="point-{{.Index}}" class="h-8 px-[2px] w-[{{.Width}}px]">
        <button id="{{@id}}-point-{{.Index}}" value="{{.Index}}" on:click="{{@on:select}}" class="h-8 rounded-md text-xs font-medium {{if .Active}}{{@selected-class}}{{else}}{{@button-class}}{{end}}">{{.Label}}</button>
      </div>
    {{end}}
  </div>
  <div id="{{@id}}-detail" class="h-11 flex-row items-center gap-2 px-3 rounded-lg {{@detail-class}}">
    {{if {{@data}}.Chosen}}
      <span id="{{@id}}-label" class="w-24 text-sm font-semibold truncate {{@text-class}}">{{ {{@data}}.Label}}</span>
      {{range {{@data}}.Legend}}
        <div class="flex-1 h-10 flex-row gap-1 items-center">
          <div class="w-2 h-2 rounded bg-[#{{.Color}}]"></div>
          <div class="flex-1 h-10">
            <span class="h-4 truncate text-xs {{@axis-class}}">{{.Name}}</span>
            <span class="h-5 truncate text-sm font-semibold {{@text-class}}">{{.Value}}</span>
          </div>
        </div>
      {{end}}
    {{else}}
      <span class="flex-1 text-sm truncate {{@axis-class}}">{{@empty-label}}</span>
    {{end}}
  </div>
</div>`,
		Defaults: map[string]string{
			"data": ".Chart", "class": "bg-white dark:bg-slate-900",
			"text-class":     "text-slate-800 dark:text-slate-100",
			"axis-class":     "text-slate-500 dark:text-slate-400",
			"selected-class": "bg-indigo-600 text-white dark:bg-indigo-500",
			"button-class":   "bg-white text-slate-600 dark:bg-slate-900 dark:text-slate-300",
			"detail-class":   "bg-slate-100 dark:bg-slate-800",
			"empty-label":    "Select a label to inspect values",
		},
	}
}
