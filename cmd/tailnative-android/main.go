// Command tailnative-android builds a Go package plus TailNativeView.java into
// a signed, zero-WebView arm64-v8a Android APK using the local Android SDK/NDK.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/akapril/tailnative/internal/mobilebuild"
)

type androidConfig struct {
	pkg         string
	id          string
	name        string
	version     string
	versionCode int
	minSDK      int
	targetSDK   int
	apiLevel    int
	ndkVersion  string
	btVersion   string
	sdkDir      string
	javaView    string
	srcDir      string
	manifest    string
	keystore    string
	out         string
	libName     string
}

func main() {
	var cfg androidConfig
	flag.StringVar(&cfg.pkg, "pkg", ".", "Go package path to compile as c-shared library")
	flag.StringVar(&cfg.id, "id", "dev.tailnative.hello", "Android applicationId / package name")
	flag.StringVar(&cfg.name, "name", "TailNative", "Android app display name")
	flag.StringVar(&cfg.version, "version", "0.3.0", "android:versionName")
	flag.IntVar(&cfg.versionCode, "version-code", 1, "android:versionCode")
	flag.IntVar(&cfg.minSDK, "min-sdk", 26, "android:minSdkVersion")
	flag.IntVar(&cfg.targetSDK, "target-sdk", 35, "android:targetSdkVersion")
	flag.IntVar(&cfg.apiLevel, "api", 35, "Android SDK platform API level")
	flag.StringVar(&cfg.ndkVersion, "ndk-version", "27.0.12077973", "Android NDK version under $ANDROID_HOME/ndk")
	flag.StringVar(&cfg.btVersion, "bt-version", "35.0.0", "Android build-tools version under $ANDROID_HOME/build-tools")
	flag.StringVar(&cfg.sdkDir, "sdk", "", "Android SDK path (defaults to ANDROID_HOME or ANDROID_SDK_ROOT)")
	flag.StringVar(&cfg.javaView, "view-java", "", "path to TailNativeView.java (auto-detected if omitted)")
	flag.StringVar(&cfg.srcDir, "src", "", "custom Java Activity directory or file (defaults to <pkg>/src, then built-in Go main host)")
	flag.StringVar(&cfg.manifest, "manifest", "", "path to AndroidManifest.xml (defaults to <pkg>/AndroidManifest.xml or generated)")
	flag.StringVar(&cfg.keystore, "keystore", "", "path to signing keystore (defaults to <out-dir>/debug.keystore)")
	flag.StringVar(&cfg.out, "out", filepath.Join("dist", "android", "tailnative.apk"), "output APK path")
	flag.StringVar(&cfg.libName, "lib", "tailnative", "native shared library base name (produces lib<name>.so)")
	flag.Parse()

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "tailnative-android: %v\n", err)
		os.Exit(1)
	}
}

func hostNDKTag(goos string) (string, error) {
	switch goos {
	case "darwin":
		return "darwin-x86_64", nil
	case "linux":
		return "linux-x86_64", nil
	default:
		return "", fmt.Errorf("unsupported host OS %q for NDK cross-compile", goos)
	}
}

func resolveSDK(explicit string) (string, error) {
	for _, cand := range []string{explicit, os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT")} {
		if cand != "" {
			if st, err := os.Stat(cand); err == nil && st.IsDir() {
				return filepath.Abs(cand)
			}
		}
	}
	return "", fmt.Errorf("Android SDK not found; set -sdk or ANDROID_HOME")
}

func buildDefaultManifest(cfg androidConfig, activity string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    package="%s"
    android:versionCode="%d"
    android:versionName="%s">
    <uses-sdk android:minSdkVersion="%d" android:targetSdkVersion="%d" />
    <application
        android:label="%s"
        android:theme="@android:style/Theme.DeviceDefault.NoActionBar">
        <activity
            android:name="%s"
            android:exported="true"
            android:windowSoftInputMode="adjustResize"
            android:configChanges="orientation|screenSize|smallestScreenSize|keyboardHidden|uiMode|density|fontScale">
            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>
        </activity>
    </application>
</manifest>
`, html.EscapeString(cfg.id), cfg.versionCode, html.EscapeString(cfg.version), cfg.minSDK, cfg.targetSDK, html.EscapeString(cfg.name), activity)
}

func collectFiles(root, ext string) ([]string, error) {
	st, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return []string{root}, nil
	}
	var out []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ext) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func appendAPKEntries(srcZip, dstZip string, entries []apkEntry) error {
	in, err := zip.OpenReader(srcZip)
	if err != nil {
		return err
	}
	defer in.Close()

	outFile, err := os.Create(dstZip)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(outFile)

	for _, f := range in.File {
		rc, err := f.Open()
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		hdr := f.FileHeader
		w, err := zw.CreateHeader(&hdr)
		if err != nil {
			_ = rc.Close()
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		_, err = io.Copy(w, rc)
		_ = rc.Close()
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
	}

	for _, e := range entries {
		data, err := os.ReadFile(e.diskPath)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		hdr := &zip.FileHeader{
			Name:   e.zipName,
			Method: e.method,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		if _, err := w.Write(data); err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
	}

	if err := zw.Close(); err != nil {
		_ = outFile.Close()
		return err
	}
	return outFile.Close()
}

type apkEntry struct {
	zipName  string
	diskPath string
	method   uint16
}

func execCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v failed: %w\n%s", name, args, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Resolve SDK sources using the target application's module (including replace
// directives), so an installed CLI works outside the TailNative checkout.
func packageDir(dir, pkg string, env []string) (string, error) {
	if dir == "" {
		if st, err := os.Stat(pkg); err == nil && st.IsDir() {
			return filepath.Abs(pkg)
		}
	}
	cmd := exec.Command("go", "list", "-find", "-f", "{{.Dir}}", "--", pkg)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("go list %s: %s", pkg, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	path := strings.TrimSpace(string(out))
	if path == "" || strings.Contains(path, "\n") {
		return "", fmt.Errorf("expected one package for %q", pkg)
	}
	return path, nil
}

type androidSources struct {
	javaFiles []string
	manifest  string
	overlay   string
}

var validLibraryName = regexp.MustCompile(`^[a-zA-Z0-9_+.-]+$`)

func prepareSources(cfg androidConfig, pkgDir, workDir string, env []string) (androidSources, error) {
	var src androidSources
	if !validLibraryName.MatchString(cfg.libName) {
		return src, fmt.Errorf("invalid -lib name %q", cfg.libName)
	}
	srcDir := cfg.srcDir
	if srcDir == "" {
		srcDir = filepath.Join(pkgDir, "src")
	}
	files, err := collectFiles(srcDir, ".java")
	if err != nil && !(cfg.srcDir == "" && os.IsNotExist(err)) {
		return src, err
	}
	if len(files) == 0 && cfg.srcDir != "" {
		return src, fmt.Errorf("no Java Activity sources found in %q", srcDir)
	}
	var sdkDir string
	if cfg.javaView == "" || len(files) == 0 {
		sdkDir, err = packageDir(pkgDir, "github.com/akapril/tailnative/mobile/android", env)
		if err != nil {
			return src, err
		}
	}
	if cfg.javaView == "" {
		cfg.javaView = filepath.Join(sdkDir, "TailNativeView.java")
	}
	activity := ".TailNativeActivity"
	if len(files) == 0 {
		activity = "dev.tailnative.runtime.TailNativeActivity"
		host, err := os.ReadFile(filepath.Join(sdkDir, "apphost", "TailNativeActivity.java"))
		if err != nil {
			return src, err
		}
		const load = `System.loadLibrary("tailnative")`
		if !strings.Contains(string(host), load) {
			return src, fmt.Errorf("built-in TailNativeActivity.java missing %s", load)
		}
		java := strings.Replace(string(host), load, `System.loadLibrary("`+cfg.libName+`")`, 1)
		hostPath := filepath.Join(workDir, "TailNativeActivity.java")
		if err := os.WriteFile(hostPath, []byte(java), 0o644); err != nil {
			return src, err
		}
		files = []string{hostPath}
		src.overlay, err = mobilebuild.Overlay(pkgDir, workDir, env)
		if err != nil {
			return src, err
		}
	}
	src.javaFiles = append([]string{cfg.javaView}, files...)
	src.manifest = cfg.manifest
	if src.manifest == "" {
		src.manifest = filepath.Join(pkgDir, "AndroidManifest.xml")
		if _, err := os.Stat(src.manifest); os.IsNotExist(err) {
			src.manifest = filepath.Join(workDir, "AndroidManifest.xml")
			if err := os.WriteFile(src.manifest, []byte(buildDefaultManifest(cfg, activity)), 0o644); err != nil {
				return src, err
			}
		} else if err != nil {
			return src, err
		}
	}
	return src, nil
}

func run(cfg androidConfig) error {
	sdk, err := resolveSDK(cfg.sdkDir)
	if err != nil {
		return err
	}
	hostTag, err := hostNDKTag(runtime.GOOS)
	if err != nil {
		return err
	}
	ndkCC := os.Getenv("ANDROID_CC")
	if ndkCC == "" {
		ndkRoot := os.Getenv("ANDROID_NDK_HOME")
		if ndkRoot == "" {
			ndkRoot = filepath.Join(sdk, "ndk", cfg.ndkVersion)
		}
		ndkCC = filepath.Join(ndkRoot, "toolchains", "llvm", "prebuilt", hostTag, "bin",
			fmt.Sprintf("aarch64-linux-android%d-clang", cfg.apiLevel))
	}
	bt := filepath.Join(sdk, "build-tools", cfg.btVersion)
	platform := filepath.Join(sdk, "platforms", fmt.Sprintf("android-%d", cfg.apiLevel), "android.jar")

	absOut, err := filepath.Abs(cfg.out)
	if err != nil {
		return err
	}
	outDir := filepath.Dir(absOut)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	workDir, err := os.MkdirTemp(outDir, ".tailnative-android-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workDir)
	libDir := filepath.Join(workDir, "lib", "arm64-v8a")
	classesDir := filepath.Join(workDir, "classes")
	dexDir := filepath.Join(workDir, "dex")
	for _, d := range []string{libDir, classesDir, dexDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	env := append(os.Environ(),
		"GOWORK=off",
		"GOOS=android",
		"GOARCH=arm64",
		"CGO_ENABLED=1",
		"CC="+ndkCC,
	)
	pkgDir, err := packageDir("", cfg.pkg, env)
	if err != nil {
		return err
	}
	src, err := prepareSources(cfg, pkgDir, workDir, env)
	if err != nil {
		return err
	}

	// [1/5] Build Go c-shared library
	soPath := filepath.Join(libDir, "lib"+cfg.libName+".so")
	fmt.Printf("[1/5] Building %s (android/arm64)...\n", filepath.Base(soPath))
	args := []string{"build", "-trimpath", "-ldflags=-s -w", "-buildmode=c-shared", "-o", soPath}
	if src.overlay != "" {
		args = append(args, "-overlay", src.overlay)
	}
	goBuild := mobilebuild.Command(pkgDir, args...)
	goBuild.Env = env
	if out, err := goBuild.CombinedOutput(); err != nil {
		return fmt.Errorf("go build failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	_ = os.Remove(filepath.Join(libDir, "lib"+cfg.libName+".h"))

	// [2/5] Compile Java sources
	fmt.Println("[2/5] Compiling Java sources...")
	javacArgs := append([]string{"--release", "11", "-cp", platform, "-d", classesDir}, src.javaFiles...)
	if err := execCmd("javac", javacArgs...); err != nil {
		return err
	}

	// [3/5] Convert bytecode with d8
	fmt.Println("[3/5] Converting bytecode with d8...")
	classFiles, err := collectFiles(classesDir, ".class")
	if err != nil || len(classFiles) == 0 {
		return fmt.Errorf("no compiled .class files found in %s", classesDir)
	}
	d8Args := append([]string{"--min-api", fmt.Sprintf("%d", cfg.minSDK), "--lib", platform, "--output", dexDir}, classFiles...)
	if err := execCmd(filepath.Join(bt, "d8"), d8Args...); err != nil {
		return err
	}

	// [4/5] Link resources, embed classes.dex & lib*.so (STORE), and zipalign
	fmt.Println("[4/5] Packaging APK with aapt2 + zipalign...")
	baseAPK := filepath.Join(workDir, "base.apk")
	mergedAPK := filepath.Join(workDir, "merged.apk")
	alignedAPK := filepath.Join(workDir, "aligned.apk")
	if err := execCmd(filepath.Join(bt, "aapt2"), "link", "-I", platform, "--manifest", src.manifest, "-o", baseAPK); err != nil {
		return err
	}
	if err := appendAPKEntries(baseAPK, mergedAPK, []apkEntry{
		{zipName: "classes.dex", diskPath: filepath.Join(dexDir, "classes.dex"), method: zip.Deflate},
		{zipName: "lib/arm64-v8a/lib" + cfg.libName + ".so", diskPath: soPath, method: zip.Store},
	}); err != nil {
		return err
	}
	if err := execCmd(filepath.Join(bt, "zipalign"), "-f", "4", mergedAPK, alignedAPK); err != nil {
		return err
	}

	// [5/5] Sign APK
	fmt.Println("[5/5] Signing APK...")
	keystore := cfg.keystore
	if keystore == "" {
		keystore = filepath.Join(outDir, "debug.keystore")
	}
	if _, err := os.Stat(keystore); os.IsNotExist(err) {
		if err := execCmd("keytool", "-genkeypair", "-v", "-keystore", keystore,
			"-storepass", "android", "-alias", "androiddebugkey", "-keypass", "android",
			"-keyalg", "RSA", "-keysize", "2048", "-validity", "10000",
			"-dname", "CN=TailNative,O=TailNative,C=US"); err != nil {
			return err
		}
	}
	if err := execCmd(filepath.Join(bt, "apksigner"), "sign",
		"--ks", keystore, "--ks-pass", "pass:android", "--key-pass", "pass:android",
		"--out", absOut, alignedAPK); err != nil {
		return err
	}

	fi, err := os.Stat(absOut)
	if err != nil {
		return err
	}
	fmt.Printf("APK_OK: %s (%.1f MB)\n", absOut, float64(fi.Size())/1_000_000)
	return nil
}
