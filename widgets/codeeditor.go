package widgets

import "github.com/akapril/tailnative/component"

// CodeEditor binds a codeeditor.View. Keep the textarea key stable while
// typing and refresh it for undo, redo and programmatic line commands.
func CodeEditor() component.Definition {
	return component.Definition{
		Name: "ui-code-editor",
		Template: `<div id="{{@id}}" class="{{@class}}">
  <div key="tools" class="flex-row h-8 items-center gap-1">
    <button id="{{@id}}-undo" value="undo" on:click="{{@on:action}}" disabled="{{if {{@data}}.CanUndo}}false{{else}}true{{end}}" class="w-12 {{@button-class}}">{{@undo-label}}</button>
    <button id="{{@id}}-redo" value="redo" on:click="{{@on:action}}" disabled="{{if {{@data}}.CanRedo}}false{{else}}true{{end}}" class="w-12 {{@button-class}}">{{@redo-label}}</button>
    <button id="{{@id}}-indent" value="indent" on:click="{{@on:action}}" class="w-12 {{@button-class}}">{{@indent-label}}</button>
    <button id="{{@id}}-outdent" value="outdent" on:click="{{@on:action}}" class="w-12 {{@button-class}}">{{@outdent-label}}</button>
    <button id="{{@id}}-duplicate" value="duplicate" on:click="{{@on:action}}" class="w-14 {{@button-class}}">{{@duplicate-label}}</button>
    <button id="{{@id}}-delete" value="delete" on:click="{{@on:action}}" class="w-12 {{@button-class}}">{{@delete-label}}</button>
    <div class="flex-1"></div>
    <button id="{{@id}}-search" value="search" on:click="{{@on:action}}" class="w-12 {{if {{@data}}.Searching}}{{@active-class}}{{else}}{{@button-class}}{{end}}">{{@search-label}}</button>
    <button id="{{@id}}-preview" value="preview" on:click="{{@on:action}}" class="w-12 {{if {{@data}}.Preview}}{{@active-class}}{{else}}{{@button-class}}{{end}}">{{if {{@data}}.Preview}}{{@edit-label}}{{else}}{{@preview-label}}{{end}}</button>
  </div>
  {{if {{@data}}.Searching}}
    <div key="find" class="flex-row items-center gap-1 h-8">
      <input id="{{@id}}-query" value="{{ {{@data}}.Query}}" on:change="{{@on:query}}" class="flex-1 {{@field-class}}" placeholder="{{@query-label}}"/>
      <span class="text-center truncate w-16 h-8 {{@label-class}}">{{ {{@data}}.Match}} / {{ {{@data}}.Matches}}</span>
      <button id="{{@id}}-prev" value="prev" on:click="{{@on:action}}" disabled="{{if {{@data}}.Matches}}false{{else}}true{{end}}" class="w-8 {{@button-class}}">‹</button>
      <button id="{{@id}}-next" value="next" on:click="{{@on:action}}" disabled="{{if {{@data}}.Matches}}false{{else}}true{{end}}" class="w-8 {{@button-class}}">›</button>
      <input id="{{@id}}-replacement" value="{{ {{@data}}.Replacement}}" on:change="{{@on:replacement}}" class="flex-1 {{@field-class}}" placeholder="{{@replacement-label}}"/>
      <button id="{{@id}}-replace" value="replace" on:click="{{@on:action}}" disabled="{{if {{@data}}.CanReplace}}false{{else}}true{{end}}" class="w-12 {{@button-class}}">{{@replace-label}}</button>
      <button id="{{@id}}-replace-all" value="replace-all" on:click="{{@on:action}}" disabled="{{if {{@data}}.CanReplaceAll}}false{{else}}true{{end}}" class="w-18 {{@button-class}}">{{@replace-all-label}}</button>
    </div>
  {{end}}
  {{if {{@data}}.Preview}}
    <div key="rows" id="{{@id}}-rows" class="flex-1 flex-col rounded-md py-2 {{@preview-class}}">
      {{range {{@data}}.Rows}}
        <div key="row-{{.Number}}" id="{{@id}}-line-{{.Number}}" class="flex-row items-center h-6 {{if .Active}}{{@line-class}}{{end}}">
          <button id="{{@id}}-row-{{.Number}}" value="{{.Number}}" on:click="{{@on:line}}" class="w-12 h-6 text-center text-xs font-mono text-slate-500 dark:text-slate-400 {{if .Active}}{{@line-class}}{{else}}{{@preview-class}}{{end}}">{{.Number}}</button>
          {{range .Parts}}
            <span class='h-6 w-[{{.Width}}px] font-mono text-xs {{if eq .Kind "keyword"}}{{@keyword-class}}{{else if eq .Kind "literal"}}{{@literal-class}}{{else if eq .Kind "comment"}}{{@comment-class}}{{else if eq .Kind "match"}}{{@match-class}}{{else}}{{@plain-class}}{{end}}'>&#8288;{{.Text}}&#8288;</span>
          {{end}}
        </div>
      {{end}}
    </div>
  {{else}}
    <textarea key="editor-{{ {{@data}}.Revision}}" id="{{@id}}-input" value="{{ {{@data}}.Text}}" on:change="{{@on:change}}" class="flex-1 {{@editor-class}}"/>
  {{end}}
  <div key="status" class="flex-row items-center h-8 gap-1">
    <span id="{{@id}}-status" class="flex-1 h-8 truncate {{@label-class}}">{{ {{@data}}.Language}}   ·   {{ {{@data}}.Lines}} {{@lines-label}}   ·   {{ {{@data}}.Characters}} {{@chars-label}}   ·   {{ {{@data}}.Line}} / {{ {{@data}}.Column}}</span>
    {{if {{@data}}.Preview}}
      <button key="back" id="{{@id}}-page-prev" value="page-prev" on:click="{{@on:action}}" disabled="{{if {{@data}}.HasPrev}}false{{else}}true{{end}}" class="w-8 {{@button-class}}">‹</button>
      <button key="forward" id="{{@id}}-page-next" value="page-next" on:click="{{@on:action}}" disabled="{{if {{@data}}.HasNext}}false{{else}}true{{end}}" class="w-8 {{@button-class}}">›</button>
    {{end}}
    <input key="line" id="{{@id}}-line" on:submit="{{@on:line}}" class="w-19 {{@field-class}}" placeholder="{{@line-label}}"/>
  </div>
</div>`,
		Defaults: map[string]string{
			"data": ".Editor", "class": "flex-1 flex-col gap-2",
			"undo-label": "撤销", "redo-label": "重做", "indent-label": "缩进", "outdent-label": "左移",
			"duplicate-label": "复制行", "delete-label": "删行", "search-label": "查找", "preview-label": "预览", "edit-label": "编辑",
			"query-label": "查找内容", "replacement-label": "替换为", "replace-label": "替换", "replace-all-label": "全部替换",
			"line-label": "跳至行", "lines-label": "行", "chars-label": "字符",
			"button-class":  "h-8 rounded-md text-xs bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200",
			"active-class":  "h-8 rounded-md text-xs bg-indigo-600 text-white dark:bg-indigo-500",
			"field-class":   "h-8 rounded-md text-xs bg-slate-100 text-slate-800 dark:bg-slate-800 dark:text-slate-100",
			"label-class":   "text-xs text-slate-500 dark:text-slate-400",
			"editor-class":  "font-mono rounded-lg text-sm p-3 bg-slate-50 text-slate-800 dark:bg-slate-900 dark:text-slate-100",
			"preview-class": "bg-slate-50 dark:bg-slate-900", "line-class": "bg-indigo-100 dark:bg-slate-800",
			"plain-class": "text-slate-800 dark:text-slate-100", "keyword-class": "text-indigo-600 dark:text-indigo-400",
			"comment-class": "text-slate-500 dark:text-slate-400", "literal-class": "text-emerald-700 dark:text-emerald-400",
			"match-class": "bg-amber-400 text-slate-900",
		},
	}
}
