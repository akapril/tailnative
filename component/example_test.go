package component_test

import (
	"fmt"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

// A library can export this definition from an ordinary Go package.
var ticket = component.Definition{
	Name: "ui-ticket",
	Template: `<div key="{{@id}}" class="p-3 gap-2">
		<ui-badge tone="{{@tone}}">{{@status}}</ui-badge>
		<h2>{{@title}}</h2>
		{{@slot}}
		<div class="flex-row">{{@slot.actions}}</div>
	</div>`,
	Defaults: map[string]string{"tone": "bg-indigo-50 text-indigo-700"},
}

func ExampleLibrary() {
	lib := component.Library{widgets.Badge, ticket}
	app := tn.New("Inbox", 420, 300).TemplateCompiler(lib.Compile)
	model := struct{ Title, Status string }{"Check the invoice", "Open"}
	app.On("close", func(e tn.Event) { model.Status = "Closed " + e.Value })

	const ui = `<ui-ticket id="42" status="{{.Status}}" title="{{.Title}}">
		<span>Due Friday</span>
		<slot name="actions">
			<button id="close" value="42" on:click="close">Close</button>
		</slot>
	</ui-ticket>`
	h, err := app.Headless(ui, &model, false)
	if err != nil {
		panic(err)
	}
	if err := h.Send("close", "click", tn.Event{}); err != nil {
		panic(err)
	}
	fmt.Println(h.Root().Children[0].Text)
	// Output: Closed 42
}
