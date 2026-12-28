package localfile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func read(t *testing.T, path string) (*File, []byte) {
	t.Helper()
	f, b, err := Read(path)
	if err != nil || f == nil {
		t.Fatalf("Read(%q): file=%v, err=%v", path, f, err)
	}
	return f, b
}

func write(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkDisk(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("disk contains %q, %v; want %q", got, err, want)
	}
}

func TestMissingEmptyAndRepeatedSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "子目录", "triage.json")
	f, b := read(t, path)
	if b != nil {
		t.Fatalf("missing document returned %q", b)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Read created parent: %v", err)
	}
	if err := f.Save(nil); err != nil {
		t.Fatal(err)
	}
	_, empty := read(t, path)
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty document returned %#v", empty)
	}

	const doc = "{\n  \"note\": \"中文\"\n}\n"
	payload := []byte(doc)
	if err := f.Save(payload); err != nil {
		t.Fatal(err)
	}
	checkDisk(t, path, doc)
	payload[0] = '!'
	if err := f.Save([]byte("[]")); err != nil {
		t.Fatalf("caller mutation after Save: %v", err)
	}
	f, b = read(t, path)
	b[0] = '!'
	if err := f.Save([]byte(doc)); err != nil {
		t.Fatalf("caller mutation after Read: %v", err)
	}
	checkDisk(t, path, doc)
}

func TestExternalChangesConflict(t *testing.T) {
	for _, action := range []string{"add-empty", "delete-empty", "edit-same-time", "replace-identical"} {
		t.Run(action, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "triage.json")
			if action == "delete-empty" {
				write(t, path, "")
			} else if action != "add-empty" {
				write(t, path, "[]")
			}
			f, _ := read(t, path)
			want := ""
			switch action {
			case "add-empty":
				write(t, path, "")
			case "delete-empty":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "edit-same-time":
				want = "{}"
				write(t, path, want)
				stamp := f.info.ModTime()
				if err := os.Chtimes(path, stamp, stamp); err != nil {
					t.Fatal(err)
				}
			case "replace-identical":
				want = "[]"
				next := path + ".other"
				write(t, next, want)
				stamp := f.info.ModTime()
				if err := os.Chtimes(next, stamp, stamp); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(next, path); err != nil {
					t.Fatal(err)
				}
			}
			if err := f.Save([]byte("null")); !errors.Is(err, ErrConflict) {
				t.Fatalf("stale Save: %v", err)
			}
			if action == "delete-empty" {
				if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("deleted document recreated: %v", err)
				}
			} else {
				checkDisk(t, path, want)
			}
		})
	}
}

func TestNonRegularAndSymlinkTargets(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := Read(dir); err == nil {
		t.Fatal("directory accepted")
	}
	path := filepath.Join(dir, "doc")
	target := filepath.Join(dir, "other")
	f, _ := read(t, path)
	if err := os.Symlink(target, path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("creating a symlink requires permission: %v", err)
		}
		t.Fatal(err)
	}
	if _, _, err := Read(path); err == nil {
		t.Fatal("dangling link treated as missing")
	}
	write(t, target, "[]")
	if _, _, err := Read(path); err == nil {
		t.Fatal("read followed symlink")
	}
	if err := f.Save([]byte("{}")); !errors.Is(err, ErrConflict) {
		t.Fatalf("target changed to symlink: %v", err)
	}
	if got, err := os.Readlink(path); err != nil || got != target {
		t.Fatalf("symlink replaced: %q, %v", got, err)
	}
	checkDisk(t, target, "[]")

	if err := os.Symlink(target, filepath.Join(dir, ".another.lock")); err != nil {
		t.Fatal(err)
	}
	other, _ := read(t, filepath.Join(dir, "another"))
	if err := other.Save([]byte("{}")); err == nil {
		t.Fatal("writer followed a lock symlink")
	}
	checkDisk(t, target, "[]")
}

func TestFailurePreservesOriginalAndCleansTemp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	write(t, path, "[]")
	f, _ := read(t, path)
	lock := filepath.Join(dir, ".data.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		t.Fatal(err)
	}
	if err := f.Save([]byte("{}")); err == nil {
		t.Fatal("saved despite invalid lock file")
	}
	checkDisk(t, path, "[]")
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("temporary file leaked: %v, %v", entries, err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := f.Save([]byte("{}")); err != nil {
		t.Fatalf("retry: %v", err)
	}
	checkDisk(t, path, "{}")
}

func TestConcurrentWriters(t *testing.T) {
	for _, initial := range []string{"", "[]"} {
		path := filepath.Join(t.TempDir(), "data")
		if initial != "" {
			write(t, path, initial)
		}
		start := make(chan struct{})
		type result struct {
			text string
			err  error
		}
		results := make(chan result, 2)
		for _, text := range []string{"[1]", "[2]"} {
			f, _ := read(t, path)
			go func() {
				<-start
				results <- result{text, f.Save([]byte(text))}
			}()
		}
		close(start)
		first, second := <-results, <-results
		if first.err != nil {
			first, second = second, first
		}
		if first.err != nil || !errors.Is(second.err, ErrConflict) {
			t.Fatalf("expected one winner: %v, %v", first.err, second.err)
		}
		checkDisk(t, path, first.text)
	}
}

func TestProcessLockReleasedOnExit(t *testing.T) {
	const key = "TAILNATIVE_TEST_TRIAGE_LOCK"
	if path := os.Getenv(key); path != "" {
		lock, err := openNoFollow(path, true)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("locked")
		_, _ = io.Copy(io.Discard, os.Stdin)
		runtime.KeepAlive(lock) // Deliberately exit without closing the descriptor.
		return
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	write(t, path, "[]")
	f, _ := read(t, path)
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestProcessLockReleasedOnExit$")
	cmd.Env = append(os.Environ(), key+"="+filepath.Join(dir, ".data.lock"))
	cmd.WaitDelay = 5 * time.Second
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, readErr := bufio.NewReader(out).ReadString('\n')
	saveErr := f.Save([]byte("[1]"))
	in.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if line != "locked\n" || readErr != nil || !errors.Is(saveErr, ErrConflict) {
		t.Fatalf("child lock: %q %v, save: %v", line, readErr, saveErr)
	}
	checkDisk(t, path, "[]")
	if err := f.Save([]byte("[2]")); err != nil {
		t.Fatalf("lock survived process exit: %v", err)
	}
	checkDisk(t, path, "[2]")
}
