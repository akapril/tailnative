package tailnative

import "testing"

func TestHeadlessEventsAndLayout(t *testing.T) {
	app := New("Test", 360, 300)
	model := struct {
		Name, Result string
		Enabled      bool
	}{}
	const tpl = `<div id="page" class="flex flex-col p-4 bg-white dark:bg-slate-900">
	<input id="name" value="{{.Name}}" on:change="edit" on:submit="submit"/>
	<button id="accept" class="w-20" value="42" on:click="accept">Save</button>
	<toggle id="flag" checked="{{.Enabled}}" on:toggle="enable"/>
	<span id="result">{{.Result}}</span></div>`
	var got Event
	app.On("edit", func(ev Event) { got = ev; model.Name = ev.Value }).
		On("submit", func(ev Event) { got = ev; model.Result = ev.Value }).
		On("accept", func(ev Event) { got = ev; app.Dispatch(func() { model.Result = model.Name + ":" + ev.Value }) }).
		On("enable", func(ev Event) { got = ev; model.Enabled = ev.Checked })
	app.Dispatch(func() { model.Name = "start" })
	h, err := app.Headless(tpl, &model, true)
	if err != nil {
		t.Fatal(err)
	}
	if root := h.Root(); root != h.Find("page") || root.W != 360 || root.H != 300 || root.Style.Bg != tailwindColors["slate-900"] {
		t.Fatalf("unexpected root %+v", root)
	}
	if h.Find("accept").W != 80 || h.Find("name").Value != "start" {
		t.Fatal("missing initial layout or dispatch")
	}
	for _, step := range []struct {
		id, event string
		in, want  Event
	}{
		{"name", "change", Event{Name: "forged", Value: "A & B"}, Event{Name: "edit", Value: "A & B"}},
		{"name", "submit", Event{Value: "sent"}, Event{Name: "submit", Value: "sent"}},
		{"flag", "toggle", Event{Checked: true}, Event{Name: "enable", Checked: true}},
		{"accept", "click", Event{Name: "forged", Value: "wrong", Checked: true}, Event{Name: "accept", Value: "42"}},
	} {
		if err := h.Send(step.id, step.event, step.in); err != nil {
			t.Fatal(err)
		}
		if got != step.want {
			t.Fatalf("event=%+v want=%+v", got, step.want)
		}
	}
	if h.Find("result").Text != "A & B:42" || !h.Find("flag").Checked || h.Find("name").Value != "A & B" {
		t.Fatal("event updates not rendered")
	}
	app.Dispatch(func() { app.Resize(450, 240); model.Result = "queued" })
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if h.Root().W != 450 || h.Find("result").Text != "queued" {
		t.Fatal("queued changes missing")
	}
	if app.tpl != "" || app.data != nil || app.wakeFn != nil || app.openWinFn != nil {
		t.Fatal("headless changed app host configuration")
	}
}

func TestHeadlessRejectsInvalidTargetsAndEvents(t *testing.T) {
	count := 0
	app := New("Test", 360, 600).On("run", func(Event) { count++ }).On("nil", nil)
	h, err := app.Headless(`<div>
	<button id="dup" on:click="run"/><button id="dup" on:click="run"/>
	<button id="disabled" disabled="true" on:click="run"/>
	<div disabled="true"><button id="blocked" on:click="run"/></div>
	<div class="dark:hidden"><button id="hidden" on:click="run"/><button id="one" on:click="run"/></div>
	<button id="transparent" class="opacity-0" on:click="run"/>
	<button id="one" on:click="run" on:hover="run"/>
	<button id="unbound" on:click="missing"/>
	<button id="nil" on:click="nil"/>
	<button id="blank" on:click=""/>
	<button on:click="run"/>
	</div>`, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	before := h.Root()
	for _, id := range []string{"", "  ", "missing", "dup", "disabled", "blocked", "hidden", "transparent"} {
		if h.Find(id) != nil || h.Send(id, "click", Event{}) == nil {
			t.Errorf("accepted id %q", id)
		}
	}
	for _, id := range []string{"unbound", "nil", "blank"} {
		if h.Send(id, "click", Event{}) == nil {
			t.Errorf("accepted handler for %q", id)
		}
	}
	for _, event := range []string{"", "run", "submit", "hover"} {
		if h.Send("one", event, Event{Name: "run"}) == nil {
			t.Errorf("accepted event %q", event)
		}
	}
	if count != 0 || h.Root() != before {
		t.Fatal("invalid send changed app")
	}
	if err := h.Send("one", "click", Event{}); err != nil || count != 1 {
		t.Fatalf("valid visible match: count=%d err=%v", count, err)
	}
}

func TestHeadlessKeepsLastFrame(t *testing.T) {
	app := New("Test", 360, 300)
	for _, tpl := range []string{"", "{{if .Bad}}", "<div><"} {
		if h, err := app.Headless(tpl, nil, false); err == nil || h != nil {
			t.Errorf("accepted invalid template %q", tpl)
		}
	}
	model := struct{ Empty bool }{}
	app.On("break", func(Event) { model.Empty = true })
	h, err := app.Headless(`{{if not .Empty}}<button id="btn" on:click="break">Before</button>{{end}}`, &model, false)
	if err != nil {
		t.Fatal(err)
	}
	before := h.Root()
	if err := h.Send("btn", "click", Event{}); err == nil || !model.Empty || h.Root() != before {
		t.Fatal("failed render replaced last frame or undid the handler")
	}
	model.Empty = false
	if err := h.Render(); err != nil || h.Root() == before {
		t.Fatal("could not recover after failed render")
	}
}

func TestHeadlessRejectsAttachedApp(t *testing.T) {
	app := New("Test", 360, 300)
	h, err := app.Headless(`<button id="test" on:click="fail"/>`, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	app.On("fail", func(Event) { t.Fatal("dispatched to attached app") })
	app.attachCallbacks(hostCallbacks{wake: func() { t.Fatal("woke native app") }})
	if h.Send("test", "click", Event{}) == nil || h.Render() == nil {
		t.Fatal("stale headless handle accepted")
	}
	if h, err := app.Headless("<div/>", nil, false); err == nil || h != nil {
		t.Fatal("used an attached app")
	}
}

func TestHeadlessRefreshesBindings(t *testing.T) {
	app := New("Test", 240, 180)
	model := struct{ Enabled bool }{}
	app.On("enable", func(ev Event) { model.Enabled = ev.Checked })
	h, err := app.Headless(`<div>
	<checkbox id="arm" on:change="enable" checked="{{.Enabled}}" />
	{{if .Enabled}}<button id="apply" on:click="apply"/>{{end}}
	</div>`, &model, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("apply") != nil {
		t.Fatal("found an absent action")
	}
	if err := h.Send("arm", "change", Event{Checked: true}); err != nil {
		t.Fatal(err)
	}
	if h.Find("apply") == nil || !h.Find("arm").Checked {
		t.Fatal("conditional control missing")
	}
	app.On("apply", func(Event) { model.Enabled = false })
	if err := h.Send("apply", "click", Event{}); err != nil {
		t.Fatal(err)
	}
	if h.Find("apply") != nil || h.Send("apply", "click", Event{}) == nil {
		t.Fatal("dispatched stale binding")
	}
}
