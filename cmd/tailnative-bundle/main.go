// Command tailnative-bundle packages a compiled darwin/arm64 TailNative binary
// into a double-clickable macOS .app bundle with Info.plist, optional icon,
// and ad-hoc codesign.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type bundleConfig struct {
	bin     string
	name    string
	id      string
	version string
	out     string
	icon    string
	menubar bool
	sign    bool
}

func main() {
	var cfg bundleConfig
	flag.StringVar(&cfg.bin, "bin", "", "path to compiled TailNative executable (required)")
	flag.StringVar(&cfg.name, "name", "", "application display/bundle name (defaults to binary basename)")
	flag.StringVar(&cfg.id, "id", "", "CFBundleIdentifier (defaults to dev.tailnative.<slug>)")
	flag.StringVar(&cfg.version, "version", "0.1.0", "CFBundleShortVersionString")
	flag.StringVar(&cfg.out, "out", "", "output .app path (defaults to dist/<name>.app)")
	flag.StringVar(&cfg.icon, "icon", "", "optional .icns or .png icon file")
	flag.BoolVar(&cfg.menubar, "menubar", false, "set LSUIElement=true to hide Dock icon")
	flag.BoolVar(&cfg.sign, "sign", runtime.GOOS == "darwin", "ad-hoc codesign the bundle (macOS)")
	flag.Parse()

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "tailnative-bundle: %v\n", err)
		os.Exit(1)
	}
}

func run(cfg bundleConfig) error {
	if cfg.bin == "" {
		return fmt.Errorf("-bin is required")
	}
	info, err := os.Stat(cfg.bin)
	if err != nil {
		return fmt.Errorf("stat -bin: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("-bin must be a file, not a directory")
	}
	if cfg.name == "" {
		cfg.name = filepath.Base(cfg.bin)
	}
	if cfg.id == "" {
		cfg.id = "dev.tailnative." + slugify(cfg.name)
	}
	if cfg.out == "" {
		cfg.out = filepath.Join("dist", cfg.name+".app")
	}

	contentsDir := filepath.Join(cfg.out, "Contents")
	macosDir := filepath.Join(contentsDir, "MacOS")
	resDir := filepath.Join(contentsDir, "Resources")
	if err := os.RemoveAll(cfg.out); err != nil {
		return err
	}
	for _, dir := range []string{macosDir, resDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	dstBin := filepath.Join(macosDir, cfg.name)
	if err := copyFile(cfg.bin, dstBin, 0o755); err != nil {
		return fmt.Errorf("copy binary: %w", err)
	}

	iconName := ""
	if cfg.icon != "" {
		iconName = "AppIcon.icns"
		dstIcon := filepath.Join(resDir, iconName)
		if strings.EqualFold(filepath.Ext(cfg.icon), ".png") {
			if err := pngToICNS(cfg.icon, dstIcon); err != nil {
				return fmt.Errorf("convert icon: %w", err)
			}
		} else if err := copyFile(cfg.icon, dstIcon, 0o644); err != nil {
			return fmt.Errorf("copy icon: %w", err)
		}
	}

	plist := buildInfoPlist(cfg, iconName)
	if err := os.WriteFile(filepath.Join(contentsDir, "Info.plist"), []byte(plist), 0o644); err != nil {
		return err
	}

	if cfg.sign {
		cmd := exec.Command("codesign", "--force", "--deep", "--sign", "-", cfg.out)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("codesign failed: %w: %s", err, strings.TrimSpace(string(out)))
		}
	}
	fmt.Printf("bundled %s\n", cfg.out)
	return nil
}

func buildInfoPlist(cfg bundleConfig, iconName string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key>
  <string>` + xmlEscape(cfg.name) + `</string>
  <key>CFBundleIdentifier</key>
  <string>` + xmlEscape(cfg.id) + `</string>
  <key>CFBundleName</key>
  <string>` + xmlEscape(cfg.name) + `</string>
  <key>CFBundleDisplayName</key>
  <string>` + xmlEscape(cfg.name) + `</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>` + xmlEscape(cfg.version) + `</string>
  <key>CFBundleVersion</key>
  <string>` + xmlEscape(cfg.version) + `</string>
  <key>NSHighResolutionCapable</key>
  <true/>
`)
	if iconName != "" {
		b.WriteString("  <key>CFBundleIconFile</key>\n  <string>" + xmlEscape(iconName) + "</string>\n")
	}
	if cfg.menubar {
		b.WriteString("  <key>LSUIElement</key>\n  <true/>\n")
	}
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func pngToICNS(srcPNG, dstICNS string) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf(".png to .icns conversion requires macOS (sips + iconutil)")
	}
	tmp, err := os.MkdirTemp("", "tailnative-icon-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	iconset := filepath.Join(tmp, "AppIcon.iconset")
	if err := os.MkdirAll(iconset, 0o755); err != nil {
		return err
	}
	for _, size := range []int{16, 32, 128, 256, 512} {
		for _, scale := range []int{1, 2} {
			px := size * scale
			suffix := ""
			if scale == 2 {
				suffix = "@2x"
			}
			out := filepath.Join(iconset, fmt.Sprintf("icon_%dx%d%s.png", size, size, suffix))
			cmd := exec.Command("sips", "-z", strconv.Itoa(px), strconv.Itoa(px), srcPNG, "--out", out)
			if resp, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("sips %dpx: %w: %s", px, err, strings.TrimSpace(string(resp)))
			}
		}
	}
	cmd := exec.Command("iconutil", "-c", "icns", iconset, "-o", dstICNS)
	if resp, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iconutil: %w: %s", err, strings.TrimSpace(string(resp)))
	}
	return nil
}

func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "app"
	}
	return out
}

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
