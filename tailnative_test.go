package tailnative

import "testing"

func TestParseAndStyleDark(t *testing.T) {
	src := `<div class="flex flex-col gap-3 p-4 bg-white dark:bg-slate-900">
		<h1 class="text-lg font-bold text-slate-900 dark:text-white">Hi</h1>
		<input placeholder="Name" on:change="setName" value="Ada" />
		<button class="bg-blue-600 text-white rounded-md" on:click="go">Go</button>
	</div>`

	light, err := ParseHTML(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if light.Tag != "div" || len(light.Children) != 3 {
		t.Fatalf("unexpected tree: tag=%s kids=%d", light.Tag, len(light.Children))
	}
	if light.Style.Bg.R < 0.99 {
		t.Fatalf("expected white bg in light mode, got %+v", light.Style.Bg)
	}
	if light.Children[1].Events["change"] != "setName" {
		t.Fatalf("missing on:change event: %+v", light.Children[1].Events)
	}
	if light.Children[2].Events["click"] != "go" {
		t.Fatalf("missing on:click event: %+v", light.Children[2].Events)
	}

	dark, err := ParseHTML(src, true)
	if err != nil {
		t.Fatal(err)
	}
	if dark.Style.Bg.R > 0.1 {
		t.Fatalf("expected dark slate-900 bg in dark mode, got %+v", dark.Style.Bg)
	}
	if dark.Children[0].Style.TextColor.R < 0.99 {
		t.Fatalf("expected white heading in dark mode, got %+v", dark.Children[0].Style.TextColor)
	}
}

func TestFlexLayoutRowAndCol(t *testing.T) {
	src := `<div class="flex flex-col gap-2 p-4">
		<div class="flex flex-row gap-2">
			<input class="flex-1" />
			<button class="w-20">OK</button>
		</div>
		<div class="flex-1 overflow-y-auto">
			<div class="h-10">A</div>
			<div class="h-10">B</div>
		</div>
	</div>`
	root, err := ParseHTML(src, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 400, 300)
	row := root.Children[0]
	input := row.Children[0]
	btn := row.Children[1]
	if btn.W != 80 {
		t.Fatalf("expected button width 80, got %v", btn.W)
	}
	// innerW = 400 - 32 = 368; input = 368 - 80 - 8 = 280
	if input.W != 280 {
		t.Fatalf("expected input width 280, got %v", input.W)
	}
	list := root.Children[1]
	if list.H <= 100 {
		t.Fatalf("expected scroll area to flex-grow, got %v", list.H)
	}
	if list.Children[1].Y != 40 {
		t.Fatalf("expected second row at y=40 inside scroll doc, got %v", list.Children[1].Y)
	}
}

func TestRenderTemplate(t *testing.T) {
	type row struct{ Name string }
	data := struct {
		Title string
		Busy  bool
		Rows  []row
	}{
		Title: "A & <B>",
		Busy:  false,
		Rows:  []row{{Name: "one.png"}, {Name: "two.png"}},
	}
	tpl := `<div><span>{{.Title}}</span><span>{{if .Busy}}Yes{{else}}No{{end}}</span><span>{{if not .Busy}}Ready{{end}}</span>{{range .Rows}}<span>{{.Name}}</span>{{end}}</div>`
	got, err := renderTemplate(tpl, data)
	if err != nil {
		t.Fatal(err)
	}
	want := `<div><span>A &amp; &lt;B&gt;</span><span>No</span><span>Ready</span><span>one.png</span><span>two.png</span></div>`
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
