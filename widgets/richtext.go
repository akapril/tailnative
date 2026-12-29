package widgets

import "github.com/akapril/tailnative/component"

// RichText displays a richtext.View prepared from application-owned blocks.
func RichText() component.Definition { return document("ui-rich-text", ".Rich") }

// Markdown displays the richtext.View returned by markdown.Layout.
// All document strings are bound as escaped data at render time.
func Markdown() component.Definition { return document("ui-markdown", ".Markdown") }

func document(name, data string) component.Definition {
	const part = `w-[{{.Width}}px] h-[{{.Height}}px] {{.Size}} {{if .Code}}font-mono {{end}}{{if .Bold}}font-bold{{else if .Emphasis}}font-semibold{{else if .Link}}font-semibold{{else}}font-normal{{end}}`
	return component.Definition{
		Name: name,
		Template: `<div id="{{@id}}" key="doc-{{@id}}" class="{{@class}} flex-col w-[{{ {{@data}}.Width}}px] h-[{{ {{@data}}.Height}}px]">
{{range {{@data}}.Lines}}
 {{if .Before}}<div key="gap-{{.Index}}" class="h-[{{.Before}}px]"></div>{{end}}
 {{if .Src}}
  <img id="{{@id}}-image-{{.Index}}" key="img-{{.Index}}" src="{{.Src}}" class="w-full h-[{{.Height}}px]"/>
 {{else if .Rule}}
  <div key="rule-{{.Index}}" class="h-px {{@rule-class}}"></div>
 {{else}}
  <div id="{{@id}}-line-{{.Index}}" key="line-{{.Index}}" class="flex-row items-center h-[{{.Height}}px] {{if .Quote}}{{@quote-class}}{{else if .Pre}}{{@pre-class}}{{end}}">
   {{if .Marker}}<span class="w-[{{.Inset}}px] text-base font-semibold {{@marker-class}}">{{.Marker}}</span>
   {{else if .Inset}}<div class="w-[{{.Inset}}px]"></div>{{end}}
   {{range .Parts}}
    {{if .Indent}}<div key="space-{{.Index}}" class="w-[{{.Indent}}px]"></div>{{end}}
    {{if .Link}}
     <button type="rich-link" disabled='{{if eq "{{@on:link}}" ""}}true{{else}}false{{end}}' key="link-{{.LinkIndex}}" id="{{@id}}-link-{{.LinkIndex}}" value="{{.Link}}" on:click="{{@on:link}}" class="` + part + ` {{@link-class}}">{{.Text}}</button>
    {{else}}
     <span key="text-{{.Index}}" id="{{@id}}-text-{{.Index}}" class="` + part + ` {{if .Pre}}{{@pre-text-class}}{{else if .Code}}{{@code-class}}{{else if .Emphasis}}{{@emphasis-class}}{{else if .Bold}}{{@bold-class}}{{else}}{{@text-class}}{{end}}">{{.Text}}</span>
    {{end}}
   {{end}}
  </div>
 {{end}}
{{end}}
</div>`,
		Defaults: map[string]string{
			"data": data, "class": "", "on:link": "",
			"text-class":     "text-slate-700 dark:text-slate-200",
			"bold-class":     "text-slate-900 dark:text-white",
			"emphasis-class": "text-emerald-700 dark:text-emerald-400",
			"code-class":     "rounded bg-slate-100 text-rose-700 dark:bg-slate-700 dark:text-rose-100",
			"link-class":     "rounded-md bg-indigo-50 text-indigo-700 dark:bg-indigo-900 dark:text-indigo-100",
			"quote-class":    "bg-indigo-50 dark:bg-slate-800",
			"pre-class":      "bg-slate-900 dark:bg-slate-950",
			"pre-text-class": "text-slate-100",
			"marker-class":   "text-indigo-600 dark:text-indigo-400",
			"rule-class":     "bg-slate-200 dark:bg-slate-700",
		},
	}
}
