//go:build darwin

package main

import (
	"bytes"
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/probe.m
var probe []byte

// TAILNATIVE_IOS_SIMULATOR=1 go test -count=1 -timeout=5m -run TestSimulator ./cmd/tailnative-ios
func TestSimulator(t *testing.T) {
	if os.Getenv("TAILNATIVE_IOS_SIMULATOR") != "1" {
		t.Skip("requires Xcode and an iPhone 13 simulator runtime")
	}
	simctl := func(t *testing.T, args ...string) string {
		t.Helper()
		cmd := exec.Command("xcrun", append([]string{"simctl"}, args...)...)
		cmd.Stderr = os.Stderr
		data, err := cmd.Output()
		if err != nil {
			t.Fatalf("simctl %v: %v\n%s", args, err, data)
		}
		return strings.TrimSpace(string(data))
	}
	device := simctl(t, "create", "TailNative-CLI", "com.apple.CoreSimulator.SimDeviceType.iPhone-13")
	defer simctl(t, "delete", device)
	defer exec.Command("xcrun", "simctl", "shutdown", device).Run()
	simctl(t, "bootstatus", device, "-b")
	for _, test := range []struct{ name, pkg, check string }{
		{"Hello", "../../examples/01-hello", "checkHello"},
		{"Dispatch", "./testdata/dispatch", "checkDispatch"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := iosConfig{
				pkg: test.pkg, id: "dev.tailnative.unified." + test.name, name: test.name,
				sdk: "iphonesimulator", out: filepath.Join(t.TempDir(), test.name+".app"),
			}
			// Only this test host observes controls. The app and its Go entry are unchanged.
			src := bytes.Replace(host, []byte("TailNativeStart();"), []byte("TailNativeStart(); runProbe(self.window, "+test.check+");"), 1)
			if err := run(cfg, append(probe, src...)); err != nil {
				t.Fatal(err)
			}
			simctl(t, "install", device, cfg.out)
			simctl(t, "launch", device, cfg.id)
			dir := simctl(t, "get_app_container", device, cfg.id, "data")
			waitForReport(t, filepath.Join(dir, "Documents", "result.txt"))
		})
	}
}

func waitForReport(t *testing.T, file string) {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); {
		result, err := os.ReadFile(file)
		if err == nil {
			if string(result) != "PASS" {
				t.Fatal(string(result))
			}
			return
		}
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
	}
	t.Fatal("UIKit did not produce a report")
}
