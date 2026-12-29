package widgets

import "github.com/akapril/tailnative/component"

// DatePicker binds a datepicker.View and anchors a month panel to its field.
// The two paging handlers receive "1" for a month or "12" for a year.
// The select handler receives the full ISO date, including adjacent months.
func DatePicker() component.Definition {
	return component.Definition{
		Name: "ui-date-picker",
		Template: `<button id="{{@id}}" disabled="{{@disabled}}" on:click="{{@on:toggle}}" class="{{@class}}">{{if {{@data}}.Value}}{{ {{@data}}.Value}}{{else}}{{@placeholder}}{{end}}   ▾</button>
{{if {{@data}}.Open}}
<div overlay="popover" portal="root" anchor="{{@id}}" key="calendar-{{@id}}" id="{{@id}}-panel" disabled="{{@disabled}}" class="{{@panel-class}}">
 <div class="flex-row h-8 gap-1 items-center">
  <button id="{{@id}}-prev-year" value="12" disabled="{{ {{@data}}.PrevYearDisabled}}" on:click="{{@on:prev}}" class="{{@arrow-class}}">«</button>
  <button id="{{@id}}-prev" value="1" disabled="{{ {{@data}}.PrevDisabled}}" on:click="{{@on:prev}}" class="{{@arrow-class}}">‹</button>
  <span id="{{@id}}-title" class="flex-1 truncate text-sm text-center font-semibold text-slate-900 dark:text-slate-100">{{ {{@data}}.Title}}</span>
  <button id="{{@id}}-next" value="1" disabled="{{ {{@data}}.NextDisabled}}" on:click="{{@on:next}}" class="{{@arrow-class}}">›</button>
  <button id="{{@id}}-next-year" value="12" disabled="{{ {{@data}}.NextYearDisabled}}" on:click="{{@on:next}}" class="{{@arrow-class}}">»</button>
 </div>
 <div class="grid grid-cols-7 gap-0.5">
  {{range {{@data}}.Weekdays}}<span class="h-5 text-xs font-medium text-center text-slate-500 dark:text-slate-300">{{.}}</span>{{end}}
 </div>
 <div class="grid grid-cols-7 gap-0.5">
  {{range {{@data}}.Days}}
   {{if .ISO}}
   <button id="{{@id}}-day-{{.ISO}}" key="day-{{.ISO}}" value="{{.ISO}}" on:click="{{@on:select}}" disabled="{{.Disabled}}" class="h-8 rounded-md text-sm {{if .Disabled}}{{@disabled-class}}{{else if .Selected}}{{@selected-class}}{{else if .Today}}{{@today-class}}{{else if .Outside}}{{@outside-class}}{{else}}{{@day-class}}{{end}}">{{.Label}}</button>
   {{else}}<span class="h-8"></span>{{end}}
  {{end}}
 </div>
 <div class="flex-row h-8 gap-2 items-center">
  <button id="{{@id}}-today" disabled="{{ {{@data}}.TodayDisabled}}" on:click="{{@on:today}}" class="flex-1 h-8 rounded-md text-sm {{@today-class}}">{{@today-label}}</button>
  <button id="{{@id}}-clear" on:click="{{@on:clear}}" class="flex-1 h-8 {{@action-class}}">{{@clear-label}}</button>
  <button id="{{@id}}-close" on:click="{{@on:toggle}}" class="w-8 h-8 {{@action-class}}">×</button>
 </div>
</div>
{{end}}`,
		Defaults: map[string]string{
			"data": ".Date", "disabled": "false", "placeholder": "Select date",
			"class":          "h-10 border border-slate-200 rounded-lg bg-white text-sm font-medium text-slate-800 dark:bg-slate-800 dark:border-slate-600 dark:text-slate-100",
			"panel-class":    "w-76 p-3 gap-2" + panelStyle,
			"arrow-class":    "w-7 h-8 text-lg font-medium rounded-md bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-100",
			"day-class":      "bg-white text-slate-800 dark:bg-slate-800 dark:text-slate-100",
			"outside-class":  "bg-white text-slate-400 dark:bg-slate-800 dark:text-slate-400",
			"selected-class": "font-semibold bg-indigo-600 text-white dark:bg-indigo-500",
			"today-class":    "font-semibold bg-indigo-50 text-indigo-700 dark:bg-indigo-900 dark:text-indigo-100",
			"disabled-class": "bg-slate-50 text-slate-400 dark:bg-slate-900 dark:text-slate-500",
			"action-class":   quietStyle,
			"today-label":    "Today", "clear-label": "Clear",
		},
	}
}
