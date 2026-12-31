package mobilebuild

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayExternalModule(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my app")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.org/app\ngo 1.25\n")
	write("main.go", "package main\nfunc main(){}")
	for target, symbol := range map[string]string{"android": "Java_dev_tailnative_runtime_TailNativeActivity_nativeStart", "ios": "TailNativeStart"} {
		env := append(os.Environ(), "GOOS="+target, "GOARCH=arm64", "CGO_ENABLED=1")
		file, err := Overlay(dir, t.TempDir(), env)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var desc struct{ Replace map[string]string }
		if err := json.Unmarshal(raw, &desc); err != nil {
			t.Fatal(err)
		}
		if len(desc.Replace) != 1 {
			t.Fatal(desc)
		}
		for path, src := range desc.Replace {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("overlay modified source", path)
			}
			body, err := os.ReadFile(src)
			if err != nil || !strings.Contains(string(body), "//export "+symbol) {
				t.Fatal(err, string(body))
			}
			name := "zz_tailnative_entry_" + target + ".go"
			write(name, "package main\n// user file")
			if _, err := Overlay(dir, t.TempDir(), env); err == nil {
				t.Fatal("accepted conflicting file")
			}
			if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != "package main\n// user file" {
				t.Fatal("changed user file")
			}
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	write("main.go", "package library")
	if _, err := Overlay(dir, t.TempDir(), append(os.Environ(), "GOOS=android", "GOARCH=arm64")); err == nil || !strings.Contains(err.Error(), "package main") {
		t.Fatal(err)
	}
}
