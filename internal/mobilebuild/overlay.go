// Package mobilebuild supplies the Go entry point for the native app builders.
package mobilebuild

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const androidEntry = `package main

// #include <jni.h>
import "C"

import _ "github.com/akapril/tailnative/mobile/android/apphost"

//export Java_dev_tailnative_runtime_TailNativeActivity_nativeStart
func Java_dev_tailnative_runtime_TailNativeActivity_nativeStart(env *C.JNIEnv, cls C.jclass) { main() }
`

const iosEntry = `package main

import "C"

//export TailNativeStart
func TailNativeStart() { main() }
`

// Overlay adds one cgo file without changing the application's source tree.
// env is the same target environment used for the following go build.
func Overlay(pkg, workDir string, env []string) (string, error) {
	var target string
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "GOOS="); ok {
			target = v
		}
	}
	var src string
	switch target {
	case "ios":
		src = iosEntry
	case "android":
		src = androidEntry
	default:
		return "", fmt.Errorf("unsupported mobile GOOS %q", target)
	}
	dir, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	cmd := Command(pkg, "list", "-json=Dir,Name")
	cmd.Env = env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list %s: %w: %s", pkg, err, stderr.String())
	}
	var info struct{ Dir, Name string }
	if err := json.Unmarshal(data, &info); err != nil || info.Name != "main" || info.Dir == "" {
		return "", fmt.Errorf("expected one Go package main for %s", pkg)
	}
	path := filepath.Join(info.Dir, "zz_tailnative_entry_"+target+".go")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return "", fmt.Errorf("cannot overlay existing or inaccessible %s", path)
	}
	source := filepath.Join(dir, "entry.go")
	if err := os.WriteFile(source, []byte(src), 0600); err != nil {
		return "", err
	}
	b, err := json.Marshal(struct{ Replace map[string]string }{map[string]string{path: source}})
	if err != nil {
		return "", err
	}
	file := filepath.Join(dir, "overlay.json")
	return file, os.WriteFile(file, b, 0600)
}

// Command runs the Go tool from the selected package's module when given
// a directory. All paths in args must be absolute in that case.
func Command(pkg string, args ...string) *exec.Cmd {
	var cwd string
	if info, err := os.Stat(pkg); err == nil && info.IsDir() {
		cwd = pkg
		pkg = "."
	}
	cmd := exec.Command("go", append(args, "--", pkg)...)
	cmd.Dir = cwd
	return cmd
}
