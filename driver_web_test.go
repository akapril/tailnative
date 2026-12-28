//go:build tailnative_web

package tailnative

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWebDriverRenderAndEvents(t *testing.T) {
	type st struct {
		Name    string
		Checked bool
		Count   int
		Choice  string
	}
	s := &st{Name: "Ada", Choice: "SM-2"}
	tpl := `<div class="flex flex-col gap-2 p-4 bg-white dark:bg-slate-900">
		<h1>Hello {{.Name}} ({{.Count}})</h1>
		<input value="{{.Name}}" on:change="setName" on:submit="go" />
		<select options="FSRS-5|SM-2" value="{{.Choice}}" on:change="setChoice" />
		<toggle checked="{{if .Checked}}true{{end}}" on:toggle="tog">Auto</toggle>
		<textarea value="{{.Name}}" on:change="setName"></textarea>
		<button value="inc" on:click="go">Go</button>
	</div>`

	app := New("Web Demo", 480, 320)
	app.tpl = tpl
	app.data = s
	app.darkMode = "light"
	app.On("setName", func(e Event) { s.Name = e.Value })
	app.On("setChoice", func(e Event) { s.Choice = e.Value })
	app.On("tog", func(e Event) { s.Checked = e.Checked })
	app.On("go", func(e Event) { s.Count++ })
	app.OnKey("space", func(e Event) { s.Count += 10 })
	menuHit := false
	app.Menu("File", MenuItem{Title: "Reset", Shortcut: "r", OnClick: func() {
		menuHit = true
		s.Count = 0
	}})

	wh := newWebHost(app)
	srv := httptest.NewServer(wh.handler())
	defer srv.Close()

	// Index renders offline page with title and initial content.
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	body := string(bodyBytes)
	for _, want := range []string{"<title>Web Demo</title>", "Hello Ada (0)", `data-tn-click="go"`, `data-tn-menu="0"`, "EventSource('/_tn/events')"} {
		if !strings.Contains(body, want) {
			t.Fatalf("index missing %q", want)
		}
	}
	if strings.Contains(body, "https://") || strings.Contains(body, "http://") {
		t.Fatal("expected offline HTML with zero external URLs")
	}

	// Button click event updates state and returns refreshed fragment.
	res, err := http.PostForm(srv.URL+"/_tn/event", url.Values{"name": {"go"}, "value": {"inc"}})
	if err != nil {
		t.Fatal(err)
	}
	frag, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(frag), "Hello Ada (1)") {
		t.Fatalf("expected updated count after click, got %s", frag)
	}

	// Text change escapes XSS properly.
	res, err = http.PostForm(srv.URL+"/_tn/event", url.Values{"name": {"setName"}, "value": {"<script>x</script>"}})
	if err != nil {
		t.Fatal(err)
	}
	frag, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(frag), "<script>") || !strings.Contains(string(frag), "&lt;script&gt;") {
		t.Fatalf("expected escaped script tag, got %s", frag)
	}

	// Key event triggers OnKey handler.
	res, err = http.PostForm(srv.URL+"/_tn/key", url.Values{"key": {"space"}})
	if err != nil {
		t.Fatal(err)
	}
	frag, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(frag), "(11)") {
		t.Fatalf("expected count 11 after space key, got %s", frag)
	}

	// Menu action runs and resets count.
	res, err = http.PostForm(srv.URL+"/_tn/menu", url.Values{"index": {"0"}})
	if err != nil {
		t.Fatal(err)
	}
	frag, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !menuHit || !strings.Contains(string(frag), "(0)") {
		t.Fatalf("expected menu reset, hit=%v frag=%s", menuHit, frag)
	}
}
