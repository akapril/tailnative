package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBundleLayoutAndPlist(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "demo")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	icon := filepath.Join(tmp, "app.icns")
	if err := os.WriteFile(icon, []byte("icns"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "MyApp.app")
	err := run(bundleConfig{
		bin:     bin,
		name:    "MyApp & Co",
		version: "1.2.3",
		out:     out,
		icon:    icon,
		menubar: true,
		sign:    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(out, "Contents", "MacOS", "MyApp & Co")
	if fi, err := os.Stat(exe); err != nil || (runtime.GOOS != "windows" && fi.Mode()&0o111 == 0) {
		t.Fatalf("expected executable at %s, err=%v", exe, err)
	}
	if _, err := os.Stat(filepath.Join(out, "Contents", "Resources", "AppIcon.icns")); err != nil {
		t.Fatalf("expected icon in Resources: %v", err)
	}
	plistBytes, err := os.ReadFile(filepath.Join(out, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	plist := string(plistBytes)
	for _, want := range []string{
		"<string>MyApp &amp; Co</string>",
		"<string>dev.tailnative.myapp-co</string>",
		"<string>1.2.3</string>",
		"<string>AppIcon.icns</string>",
		"<key>LSUIElement</key>",
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("Info.plist missing %q:\n%s", want, plist)
		}
	}
}
