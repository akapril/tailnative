package tailnative

import (
	"strings"
	"testing"
)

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

func TestDispatchQueue(t *testing.T) {
	a := New("test", 100, 100)
	var order []int
	a.Dispatch(func() { order = append(order, 1) })
	a.Dispatch(func() { order = append(order, 2) })
	if !a.drainQueue() {
		t.Fatal("expected pending update")
	}
	if len(order) != 2 || order[0] != 1 || order[1] != 2 {
		t.Fatalf("unexpected order: %v", order)
	}
	if a.drainQueue() {
		t.Fatal("expected queue to be empty after drain")
	}
}

func TestStyleArbitraryAndOpacity(t *testing.T) {
	s := ParseStyle("w-[120px] bg-[#ff5500]/50 text-center opacity-75 shadow-md", false)
	if !s.HasWidth || s.Width != 120 {
		t.Fatalf("expected width 120, got %v (%v)", s.Width, s.HasWidth)
	}
	if !s.Bg.Set || s.Bg.R < 0.99 || s.Bg.A != 0.5 {
		t.Fatalf("unexpected bg color: %+v", s.Bg)
	}
	if s.Align != 1 {
		t.Fatalf("expected NSTextAlignmentCenter (1), got %d", s.Align)
	}
	if !s.HasOpacity || s.Opacity != 0.75 {
		t.Fatalf("unexpected opacity: %v", s.Opacity)
	}
	if s.Shadow != 2 {
		t.Fatalf("expected shadow-md (2), got %d", s.Shadow)
	}
}

func TestNestedIfAndRange(t *testing.T) {
	type item struct {
		Name string
		OK   bool
	}
	data := struct{ Items []item }{
		Items: []item{{Name: "a", OK: true}, {Name: "b", OK: false}},
	}
	tpl := `{{range .Items}}<span>{{.Name}}:{{if .OK}}ok{{else}}err{{end}}</span>{{end}}`
	got, err := renderTemplate(tpl, data)
	if err != nil {
		t.Fatal(err)
	}
	want := `<span>a:ok</span><span>b:err</span>`
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestCJKWidthAndColIntrinsic(t *testing.T) {
	src := `<div class="flex flex-row justify-between"><div class="flex flex-col"><h1>中文标题测试</h1><p>subtitle</p></div><span class="px-3">OK</span></div>`
	root, err := ParseHTML(src, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 400, 100)
	left := root.Children[0]
	if left.W < 90 {
		t.Fatalf("expected CJK heading column width >= 90, got %v", left.W)
	}
}

func TestGridColsLayout(t *testing.T) {
	src := `<div class="grid grid-cols-2 gap-2 p-2 backdrop-blur">
		<div class="h-10">A</div>
		<div class="h-10">B</div>
		<div class="h-12">C</div>
		<div class="h-10">D</div>
	</div>`
	root, err := ParseHTML(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if !root.Style.IsGrid || root.Style.GridCols != 2 || !root.Style.BackdropBlur {
		t.Fatalf("unexpected grid/blur style: %+v", root.Style)
	}
	Layout(root, 224, 200)
	// innerW = 224 - 16 = 208; gap = 8; colW = (208 - 8) / 2 = 100
	a, b, c, d := root.Children[0], root.Children[1], root.Children[2], root.Children[3]
	if a.W != 100 || b.X != 116 {
		t.Fatalf("row 1 geometry wrong: a=%+v b=%+v", a, b)
	}
	// Row 1 height = 40, gap = 8 -> row 2 y = 8 + 40 + 8 = 56; row 2 max height = 48
	if c.Y != 56 || c.H != 48 || d.H != 48 {
		t.Fatalf("row 2 geometry wrong: c=%+v d=%+v", c, d)
	}
}

func TestWrapTextHeight(t *testing.T) {
	src := `<div class="flex flex-col p-2">
		<p class="text-sm whitespace-pre-wrap">第一行内容比较长用于测试自动换行是否生效
第二行
第三行</p>
	</div>`
	root, err := ParseHTML(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if !root.Children[0].Style.WrapText {
		t.Fatalf("expected WrapText=true, got %+v", root.Children[0].Style)
	}
	Layout(root, 200, 400)
	p := root.Children[0]
	singleLine := p.Style.FontSize * 1.42
	if p.H <= 2*singleLine {
		t.Fatalf("expected wrapped height > %v, got %v", 2*singleLine, p.H)
	}
}

func TestSplitSelectOptions(t *testing.T) {
	gotPipe := splitSelectOptions("a|b|c")
	if len(gotPipe) != 3 || gotPipe[0] != "a" || gotPipe[2] != "c" {
		t.Fatalf("unexpected pipe split: %v", gotPipe)
	}
	gotNL := splitSelectOptions("Deck | 1\nDeck | 2\n")
	if len(gotNL) != 2 || gotNL[0] != "Deck | 1" || gotNL[1] != "Deck | 2" {
		t.Fatalf("unexpected newline split: %v", gotNL)
	}
}

func TestOnKeyDispatchAndButtonValue(t *testing.T) {
	a := New("test", 100, 100)
	var gotKey string
	a.OnKey("Space", func(ev Event) {
		gotKey = ev.Name
	})
	if !a.dispatchKey("space") {
		t.Fatal("expected space key to be handled")
	}
	if gotKey != "space" {
		t.Fatalf("expected event name space, got %q", gotKey)
	}
	if a.dispatchKey("x") {
		t.Fatal("expected unregistered key to return false")
	}

	// Conditional key handler must not consume when inactive.
	active := false
	called := 0
	a.OnKeyWhen("1", func() bool { return active }, func(Event) { called++ })
	if a.dispatchKey("1") || called != 0 {
		t.Fatalf("expected inactive OnKeyWhen not to consume or invoke, called=%d", called)
	}
	active = true
	if !a.dispatchKey("1") || called != 1 {
		t.Fatalf("expected active OnKeyWhen to consume and invoke, called=%d", called)
	}

	// Float ceil boundary: w=200.9, availW=200 -> 2 lines (not 1).
	if got := wrappedLineCount(strings.Repeat("a", 28), 200, 13, false); got < 2 {
		t.Fatalf("expected >= 2 lines for 203.84px text in 200px, got %d", got)
	}
}

func TestTextAdvanceWeightedAndBadgeWidth(t *testing.T) {
	lower := textAdvanceWeighted("fsrs-5", 12, false, 400)
	upperBold := textAdvanceWeighted("FSRS-5", 12, false, 700)
	if upperBold <= lower {
		t.Fatalf("expected uppercase bold advance (%v) > lowercase regular (%v)", upperBold, lower)
	}
	if mono := textAdvanceWeighted("FSRS-5", 12, true, 400); mono <= textAdvance("fsrs-5", 12, false) {
		t.Fatalf("expected mono uppercase (%v) > regular lowercase", mono)
	}

	badge := `<div class="flex flex-row"><span class="px-2 py-0.5 text-xs font-semibold rounded-full bg-indigo-100 text-indigo-700">FSRS-5</span></div>`
	root, err := ParseHTML(badge, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 400, 60)
	pill := root.Children[0]
	// Styled pill gets +18 cushion plus px-2 (16px) and bold uppercase advance.
	if pill.W < 76 {
		t.Fatalf("expected FSRS-5 badge width >= 76 to avoid clipping, got %v", pill.W)
	}
}

func TestHostControllerContract(t *testing.T) {
	a := New("Demo", 640, 480)
	a.darkMode = "dark"
	a.Vibrancy(true)
	a.Watch("/tmp/ui.html")

	var host hostController = a
	cfg := host.windowConfig()
	if cfg.title != "Demo" || cfg.width != 640 || cfg.height != 480 || cfg.darkMode != "dark" || !cfg.vibrancy {
		t.Fatalf("unexpected windowConfig: %+v", cfg)
	}
	if host.watchFilePath() != "/tmp/ui.html" {
		t.Fatalf("unexpected watchFilePath: %q", host.watchFilePath())
	}
	if host.hasKeyHandlers() {
		t.Fatal("expected no key handlers initially")
	}

	var gotVal string
	a.On("save", func(ev Event) { gotVal = ev.Value })
	if !host.emitEvent("save", Event{Name: "save", Value: "ok"}) || gotVal != "ok" {
		t.Fatalf("emitEvent failed: gotVal=%q", gotVal)
	}
	if host.emitEvent("missing", Event{}) {
		t.Fatal("expected missing handler to return false")
	}

	var gotKey string
	a.OnKey("cmd+s", func(ev Event) { gotKey = ev.Name })
	if !host.hasKeyHandlers() || !host.emitKey("cmd+s") || gotKey != "cmd+s" {
		t.Fatalf("emitKey failed: has=%v gotKey=%q", host.hasKeyHandlers(), gotKey)
	}

	woke := false
	host.attachCallbacks(hostCallbacks{wake: func() { woke = true }})
	a.Dispatch(func() {})
	if !woke {
		t.Fatal("expected attachCallbacks wake callback to fire on Dispatch")
	}
}

func TestTemplateEqNeElseIfAndRangeDot(t *testing.T) {
	data := struct {
		Tab   string
		Count int
		Tags  []string
		Note  string
	}{
		Tab:   "study",
		Count: 3,
		Tags:  []string{"go", "appkit"},
		Note:  `a "b"`,
	}
	tpl := `{{if eq .Tab "decks"}}D{{else if eq .Tab "study"}}S{{else}}O{{end}}` +
		`{{if ne .Count 0}}!{{end}}` +
		`{{if eq .Count 3}}3{{end}}` +
		`{{if not eq .Tab "decks"}}N{{end}}` +
		`{{if eq .Note "a \"b\""}}Q{{end}}` +
		`{{range .Tags}}[{{.}}]{{end}}`
	got, err := renderTemplate(tpl, data)
	if err != nil {
		t.Fatal(err)
	}
	want := `S!3NQ[go][appkit]`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := renderTemplate(`{{if eq .Tab}}x{{end}}`, data); err == nil {
		t.Fatal("expected error for wrong arity in eq")
	}
	// Nested if inside else-if must not confuse outer branch splitting.
	nested := `{{if eq .Tab "decks"}}{{if .Count}}A{{else}}B{{end}}{{else if eq .Tab "study"}}{{if eq .Count 3}}OK{{else}}NO{{end}}{{else}}X{{end}}`
	got, err = renderTemplate(nested, data)
	if err != nil || got != "OK" {
		t.Fatalf("nested else-if got %q err=%v", got, err)
	}
	// Extended palette colors.
	s := ParseStyle("bg-indigo-100 text-indigo-700 dark:bg-indigo-950 dark:text-sky-100", false)
	if !s.Bg.Set || !s.TextColor.Set {
		t.Fatalf("expected indigo colors to resolve: %+v", s)
	}
	sd := ParseStyle("bg-indigo-100 dark:bg-indigo-950 dark:text-sky-100", true)
	if sd.Bg.R > 0.2 || !sd.TextColor.Set {
		t.Fatalf("expected dark indigo/sky colors to resolve: %+v", sd)
	}
}

func TestDropAndMenuHostContract(t *testing.T) {
	a := New("Demo", 400, 300)
	if a.hasDropHandler() || a.emitDrop([]string{"/tmp/a.png"}) {
		t.Fatal("expected no drop handler initially")
	}
	var gotPaths []string
	a.OnDrop(func(paths []string) { gotPaths = paths })
	if !a.hasDropHandler() {
		t.Fatal("expected hasDropHandler=true after OnDrop")
	}
	if a.emitDrop(nil) {
		t.Fatal("expected empty drop slice not to trigger callback")
	}
	if !a.emitDrop([]string{"/tmp/a.png", "/tmp/b.png"}) || len(gotPaths) != 2 || gotPaths[1] != "/tmp/b.png" {
		t.Fatalf("emitDrop failed: %v", gotPaths)
	}

	called := false
	a.Menu("File",
		MenuItem{Title: "Open...", Shortcut: "o", OnClick: func() { called = true }},
		MenuItem{}, // separator
	)
	cfg := a.windowConfig()
	if len(cfg.menus) != 1 || cfg.menus[0].Title != "File" || len(cfg.menus[0].Items) != 2 {
		t.Fatalf("unexpected menus in windowConfig: %+v", cfg.menus)
	}
	cfg.menus[0].Items[0].OnClick()
	if !called {
		t.Fatal("expected menu item callback to run")
	}
}

func TestParseStyleCacheReturnsEquivalentValue(t *testing.T) {
	cls := "flex flex-row items-center gap-2 px-3 py-2 bg-white dark:bg-slate-800 border border-slate-200 rounded-xl shadow-sm"
	first := ParseStyle(cls, false)
	second := ParseStyle(cls, false)
	if first != second {
		t.Fatalf("cache mismatch: %+v vs %+v", first, second)
	}
	dark := ParseStyle(cls, true)
	if dark.Bg == first.Bg {
		t.Fatal("cache must key on dark mode")
	}
}

func BenchmarkParseStyle(b *testing.B) {
	cls := "flex flex-row items-center justify-between gap-2 px-3 py-2 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl shadow-sm"
	for i := 0; i < b.N; i++ {
		_ = ParseStyle(cls, i&1 == 0)
	}
}

func TestVisibleRange(t *testing.T) {
	if f, l := visibleRange(nil, 0, 200, 100); f != 0 || l != 0 {
		t.Fatalf("empty got [%d,%d)", f, l)
	}
	kids := make([]*Node, 100)
	for i := range kids {
		kids[i] = &Node{Y: float64(i * 40), H: 36}
	}
	f, l := visibleRange(kids, 0, 200, 100) // [ -100, 300 ] -> rows 0..7
	if f != 0 || l != 8 {
		t.Fatalf("top got [%d,%d), want [0,8)", f, l)
	}
	f, l = visibleRange(kids, 2000, 2200, 100) // [ 1900, 2300 ] -> rows 47..57
	if f != 47 || l != 58 {
		t.Fatalf("mid got [%d,%d), want [47,58)", f, l)
	}
	f, l = visibleRange(kids, 3800, 4200, 100) // [ 3700, 4300 ] -> rows 92..100
	if f != 92 || l != 100 {
		t.Fatalf("bottom got [%d,%d), want [92,100)", f, l)
	}
	if f, l := visibleRange(kids, 9000, 9200, 50); f != 0 || l != 0 {
		t.Fatalf("past end got [%d,%d), want [0,0)", f, l)
	}
}

func TestWindowClipboardDialogCallbacks(t *testing.T) {
	a := New("Init", 400, 300).MinSize(320, 200)
	cfg := a.windowConfig()
	if cfg.minWidth != 320 || cfg.minHeight != 200 {
		t.Fatalf("unexpected min size: %+v", cfg)
	}
	var gotTitle, gotCopied, gotAlert string
	var gotW, gotH float64
	clip := "hello"
	a.attachCallbacks(hostCallbacks{
		winTitle: func(s string) { gotTitle = s },
		resize:   func(w, h float64) { gotW, gotH = w, h },
		copyText: func(s string) { gotCopied = s; clip = s },
		paste:    func() string { return clip },
		alert:    func(title, msg string) { gotAlert = title + ":" + msg },
		confirm:  func(title, msg string) bool { return title == "Delete?" },
	})
	a.SetTitle("Updated")
	a.Resize(640, 480)
	a.CopyText("copied")
	if gotTitle != "Updated" || gotW != 640 || gotH != 480 || gotCopied != "copied" || a.PasteText() != "copied" {
		t.Fatalf("callback mismatch: title=%q size=%vx%v copied=%q paste=%q", gotTitle, gotW, gotH, gotCopied, a.PasteText())
	}
	a.Alert("Info", "Saved")
	if gotAlert != "Info:Saved" || !a.Confirm("Delete?", "sure") || a.Confirm("Other?", "no") {
		t.Fatalf("dialog mismatch: alert=%q", gotAlert)
	}
}

func TestOpenWindowQueueAndLifecycle(t *testing.T) {
	a := New("Main", 400, 300)
	w := a.OpenWindow("Inspector", 320, 200, `<div><span>{{.Title}}</span></div>`, struct{ Title string }{"Hi"})
	pending := a.takePendingWins()
	if len(pending) != 1 || pending[0].title != "Inspector" || pending[0].handle != w {
		t.Fatalf("unexpected pending windows: %+v", pending)
	}
	if len(a.takePendingWins()) != 0 {
		t.Fatal("expected pending windows queue to be drained")
	}

	var closed *Window
	var renamed string
	var opened bool
	a.attachCallbacks(hostCallbacks{
		openWin:  func(spec *subWindowSpec) { opened = spec.title == "Prefs" },
		closeWin: func(win *Window) { closed = win },
		subTitle: func(win *Window, title string) { renamed = title },
	})
	w2 := a.OpenWindow("Prefs", 300, 200, `<div/>`, nil)
	w2.SetTitle("Preferences")
	w2.Close()
	a.drainQueue()
	if !opened || renamed != "Preferences" || closed != w2 {
		t.Fatalf("subwindow lifecycle mismatch: opened=%v renamed=%q closed=%v", opened, renamed, closed)
	}
}

func BenchmarkParseAndLayout100Rows(b *testing.B) {
	var sb strings.Builder
	sb.WriteString(`<div class="flex flex-col p-3 gap-2 overflow-y-auto">`)
	for i := 0; i < 100; i++ {
		sb.WriteString(`
		<div class="flex flex-row items-center justify-between px-3 py-2 bg-slate-100 dark:bg-slate-700 rounded-lg">
			<span class="text-sm font-medium text-slate-900 dark:text-white">Row item</span>
			<span class="text-xs text-slate-500">ok</span>
		</div>`)
	}
	sb.WriteString(`</div>`)
	src := sb.String()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root, err := ParseHTML(src, false)
		if err != nil {
			b.Fatal(err)
		}
		Layout(root, 460, 320)
	}
}
