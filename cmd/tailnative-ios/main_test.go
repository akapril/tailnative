package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargets(t *testing.T) {
	cfg := iosConfig{id: "dev.tailnative.unified", name: "Hello", out: "Hello.app"}
	for sdk, want := range map[string]string{
		"iphoneos":        "arm64-apple-ios15.0",
		"iphonesimulator": "arm64-apple-ios15.0-simulator",
	} {
		cfg.sdk = sdk
		if got, err := cfg.target(); err != nil || got != want {
			t.Errorf("%s target = %q, %v; want %q", sdk, got, err, want)
		}
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, change := range []func(*iosConfig){
		func(cfg *iosConfig) { cfg.sdk = "macosx" },
		func(cfg *iosConfig) { cfg.id = "dev..hello" },
		func(cfg *iosConfig) { cfg.id = "dev.tailnative.bad/id" },
		func(cfg *iosConfig) { cfg.name = "  " },
		func(cfg *iosConfig) { cfg.out = "." },
		func(cfg *iosConfig) { cfg.out = "Info.plist.app" },
	} {
		cfg := iosConfig{id: "dev.tailnative.unified", name: "Hello", out: "Hello.app", sdk: "iphoneos"}
		change(&cfg)
		if _, err := cfg.target(); err == nil {
			t.Errorf("accepted %+v", cfg)
		}
	}
}

func TestPlist(t *testing.T) {
	cfg := iosConfig{id: "dev.tailnative.unified", name: "问候 & <Hello>"}
	plist := cfg.plist("A&B")
	for _, want := range []string{
		"<key>CFBundleExecutable</key><string>A&amp;B</string>",
		"<key>CFBundleIdentifier</key><string>dev.tailnative.unified</string>",
		"<key>CFBundleName</key><string>问候 &amp; &lt;Hello&gt;</string>",
		"<key>CFBundleDisplayName</key><string>问候 &amp; &lt;Hello&gt;</string>",
		"<key>MinimumOSVersion</key><string>15.0</string>",
	} {
		if !strings.Contains(plist, want) {
			t.Errorf("missing %q in %s", want, plist)
		}
	}
}

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "Hello.app")
	stage := filepath.Join(dir, "work", "Hello.app")
	create := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "Info.plist"), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		if data, err := os.ReadFile(filepath.Join(out, "Info.plist")); err != nil || string(data) != want {
			t.Fatalf("published plist = %q, %v; want %q", data, err, want)
		}
	}
	create(stage, plistMarker+"new")
	create(out, "user-owned")
	if err := publish(stage, out); err == nil {
		t.Fatal("replaced an unrelated bundle")
	}
	check("user-owned")
	create(out, plistMarker+"old")
	if err := publish(stage, out); err != nil {
		t.Fatal(err)
	}
	check(plistMarker + "new")
	if err := publish(stage, out); err == nil {
		t.Fatal("published missing staging directory")
	}
	check(plistMarker + "new")
}
