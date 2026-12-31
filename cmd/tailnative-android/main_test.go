package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostNDKTag(t *testing.T) {
	if got, err := hostNDKTag("darwin"); err != nil || got != "darwin-x86_64" {
		t.Fatalf("darwin: got %q, %v", got, err)
	}
	if got, err := hostNDKTag("linux"); err != nil || got != "linux-x86_64" {
		t.Fatalf("linux: got %q, %v", got, err)
	}
	if _, err := hostNDKTag("plan9"); err == nil {
		t.Fatal("expected error for unsupported OS")
	}
}

func TestBuildDefaultManifest(t *testing.T) {
	xml := buildDefaultManifest(androidConfig{
		id:          "com.example.demo",
		name:        "Demo",
		version:     "1.2.3",
		versionCode: 7,
		minSDK:      26,
		targetSDK:   35,
	}, ".TailNativeActivity")
	for _, want := range []string{
		`package="com.example.demo"`,
		`android:versionCode="7"`,
		`android:versionName="1.2.3"`,
		`android:minSdkVersion="26"`,
		`android:targetSdkVersion="35"`,
		`android:label="Demo"`,
		`android:name=".TailNativeActivity"`,
		`Theme.DeviceDefault.NoActionBar`,
		`android:windowSoftInputMode="adjustResize"`,
		`android:configChanges="orientation|screenSize|smallestScreenSize|keyboardHidden|uiMode|density|fontScale"`,
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("manifest missing %q:\n%s", want, xml)
		}
	}
}

func TestAppendAPKEntries(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.apk")
	dex := filepath.Join(dir, "classes.dex")
	so := filepath.Join(dir, "libtailnative.so")
	out := filepath.Join(dir, "merged.apk")

	bf, err := os.Create(base)
	if err != nil {
		t.Fatal(err)
	}
	bw := zip.NewWriter(bf)
	w, _ := bw.Create("AndroidManifest.xml")
	_, _ = w.Write([]byte("manifest"))
	_ = bw.Close()
	_ = bf.Close()

	_ = os.WriteFile(dex, []byte("dexdata"), 0o644)
	_ = os.WriteFile(so, []byte("elfdata"), 0o644)

	if err := appendAPKEntries(base, out, []apkEntry{
		{zipName: "classes.dex", diskPath: dex, method: zip.Deflate},
		{zipName: "lib/arm64-v8a/libtailnative.so", diskPath: so, method: zip.Store},
	}); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := map[string]uint16{}
	for _, f := range zr.File {
		found[f.Name] = f.Method
	}
	if found["AndroidManifest.xml"] != zip.Deflate && found["AndroidManifest.xml"] != zip.Store {
		t.Fatalf("missing AndroidManifest.xml: %v", found)
	}
	if found["classes.dex"] != zip.Deflate {
		t.Fatalf("expected classes.dex deflated, got %v", found)
	}
	if found["lib/arm64-v8a/libtailnative.so"] != zip.Store {
		t.Fatalf("expected .so stored uncompressed, got %v", found)
	}
}

func TestGoMainHostExternalModule(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir, work := t.TempDir(), t.TempDir()
	mod := fmt.Sprintf("module example.com/demo\n\ngo 1.25.0\nrequire github.com/akapril/tailnative v0.0.0\nreplace github.com/akapril/tailnative => %q\n", filepath.ToSlash(root))
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GOWORK=off", "GOOS=android", "GOARCH=arm64", "CGO_ENABLED=1")
	cfg := androidConfig{id: "net.example.demo", name: "Tea & Coffee", libName: "demo-native"}
	src, err := prepareSources(cfg, dir, work, env)
	if err != nil {
		t.Fatal(err)
	}
	if src.overlay == "" || len(src.javaFiles) != 2 || src.javaFiles[0] != filepath.Join(root, "mobile/android/TailNativeView.java") {
		t.Fatalf("unexpected sources: %+v", src)
	}
	checkFileContains(t, src.javaFiles[1], `System.loadLibrary("demo-native")`, "package dev.tailnative.runtime;")
	checkFileContains(t, src.manifest, `android:name="dev.tailnative.runtime.TailNativeActivity"`, `package="net.example.demo"`, `android:label="Tea &amp; Coffee"`)
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("unexpected application directory changes: %v, %v", entries, err)
	}
}

func checkFileContains(t *testing.T, file string, wants ...string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range wants {
		if !strings.Contains(string(b), want) {
			t.Errorf("%s missing %q", file, want)
		}
	}
}

func TestCustomActivitySources(t *testing.T) {
	dir, work := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	java := filepath.Join(dir, "src", "Custom.java")
	if err := os.WriteFile(java, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := androidConfig{javaView: "view.java", libName: "tailnative"}
	src, err := prepareSources(cfg, dir, work, nil)
	if err != nil || src.overlay != "" || len(src.javaFiles) != 2 || src.javaFiles[1] != java {
		t.Fatalf("unexpected sources: %+v, %v", src, err)
	}
	checkFileContains(t, src.manifest, `android:name=".TailNativeActivity"`)
	manifest := filepath.Join(dir, "AndroidManifest.xml")
	if err := os.WriteFile(manifest, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	src, err = prepareSources(cfg, dir, work, nil)
	if err != nil || src.manifest != manifest {
		t.Fatalf("package manifest: %+v, %v", src, err)
	}
	cfg.srcDir, cfg.manifest = java, "other.xml"
	src, err = prepareSources(cfg, dir, work, nil)
	if err != nil || src.overlay != "" || src.manifest != cfg.manifest || len(src.javaFiles) != 2 || src.javaFiles[0] != cfg.javaView || src.javaFiles[1] != java {
		t.Fatalf("explicit overrides: %+v, %v", src, err)
	}
	cfg.srcDir = t.TempDir()
	if _, err := prepareSources(cfg, dir, work, nil); err == nil {
		t.Error("empty explicit -src should fail")
	}
	cfg.srcDir, cfg.libName = java, "../../escape"
	if _, err := prepareSources(cfg, dir, work, nil); err == nil {
		t.Error("unsafe -lib should fail")
	}
}
