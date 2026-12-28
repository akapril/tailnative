package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckDirValidAndInvalid(t *testing.T) {
	okDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(okDir, "ui.html"), []byte(`<div class="p-4"><span>{{if .Ready}}OK{{else}}NO{{end}}</span><button on:click="go">Go</button></div>`), 0o644)
	_ = os.WriteFile(filepath.Join(okDir, "main.go"), []byte(`package main
func main() {
	var app struct{ On func(string, func()) }
	app.On("go", func() {})
}
`), 0o644)
	fs, err := checkDir(okDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("expected no findings, got %+v", fs)
	}

	badDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(badDir, "ui.html"), []byte(`<div>{{if .X}}<blink>hi</blink><button on:click="typo">Go</button></div>`), 0o644)
	_ = os.WriteFile(filepath.Join(badDir, "main.go"), []byte(`package main
func main() {
	var app struct{ On func(string, func()) }
	app.On("go", func() {})
}
`), 0o644)
	fs2, err := checkDir(badDir)
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, f := range fs2 {
		joined += f.msg + "\n"
	}
	for _, want := range []string{"unclosed template block", "unsupported tag <blink>", `unregistered handler "typo"`} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected finding containing %q, got:\n%s", want, joined)
		}
	}
}
