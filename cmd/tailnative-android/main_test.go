package main

import (
	"archive/zip"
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
	})
	for _, want := range []string{
		`package="com.example.demo"`,
		`android:versionCode="7"`,
		`android:versionName="1.2.3"`,
		`android:minSdkVersion="26"`,
		`android:targetSdkVersion="35"`,
		`android:label="Demo"`,
		`Theme.DeviceDefault.NoActionBar`,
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
