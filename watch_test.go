package tailnative

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchFileReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ui.html")
	if err := os.WriteFile(path, []byte(`<div><span>v1</span></div>`), 0o644); err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	defer close(stop)
	got := make(chan string, 4)

	go watchFile(path, 20*time.Millisecond, stop, func(content string) {
		got <- content
	})

	// Initial empty/whitespace write should be ignored.
	time.Sleep(40 * time.Millisecond)
	if err := os.WriteFile(path, []byte("   \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	select {
	case v := <-got:
		t.Fatalf("expected whitespace write to be ignored, got %q", v)
	default:
	}

	// Real update triggers callback.
	want := `<div><span>v2</span></div>`
	if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case v := <-got:
		if v != want {
			t.Fatalf("got %q, want %q", v, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for reload callback")
	}

	// Rewriting identical bytes must not trigger duplicate reload.
	if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	select {
	case v := <-got:
		t.Fatalf("expected duplicate content to be ignored, got %q", v)
	default:
	}
}

func TestTryReloadTemplateKeepsValidFallback(t *testing.T) {
	a := New("test", 200, 100)
	a.tpl = `<div><span>{{.Name}}</span></div>`
	a.data = struct{ Name string }{Name: "Ada"}

	// Broken template syntax must error without replacing a.tpl.
	if _, err := a.tryReloadTemplate(`<div><span>{{if .Name}}</span></div>`, false); err == nil {
		t.Fatal("expected template syntax error")
	}
	if a.tpl != `<div><span>{{.Name}}</span></div>` {
		t.Fatalf("expected previous template preserved, got %q", a.tpl)
	}

	// Empty/comment-only HTML producing no root element must error without replacing a.tpl.
	if _, err := a.tryReloadTemplate(`<!-- wip -->`, false); err == nil {
		t.Fatal("expected empty root error")
	}
	if a.tpl != `<div><span>{{.Name}}</span></div>` {
		t.Fatalf("expected previous template preserved, got %q", a.tpl)
	}

	// Valid update parses and commits new template.
	next := `<div class="p-4"><h1>{{.Name}}</h1></div>`
	root, err := a.tryReloadTemplate(next, false)
	if err != nil {
		t.Fatalf("expected valid reload, got %v", err)
	}
	if a.tpl != next {
		t.Fatalf("expected template updated, got %q", a.tpl)
	}
	if root.Children[0].Tag != "h1" || root.Children[0].Text != "Ada" {
		t.Fatalf("unexpected reloaded tree: %+v", root.Children[0])
	}
}

func TestPendingReloadCoalesces(t *testing.T) {
	a := New("test", 200, 100)
	a.queueReload(`<div>v1</div>`)
	a.queueReload(`<div>v2</div>`)
	got, ok := a.takePendingTpl()
	if !ok || got != `<div>v2</div>` {
		t.Fatalf("expected coalesced v2, got %q (ok=%v)", got, ok)
	}
	if _, ok := a.takePendingTpl(); ok {
		t.Fatal("expected pending reload cleared")
	}
}
