// Triage is an offline task board. GUI, batch review and CLI share one session model.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "triage:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	mode, review := "gui", ""
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help":
			mode = "help"
		case "--bench", "--dark", "--light", "--screenshot", "--screenshot-delay-ms", "--watch":
			// App.Run consumes native driver flags from os.Args.
			for i := 0; i < len(args); i++ {
				switch args[i] {
				case "--bench", "--dark", "--light":
				case "--screenshot", "--screenshot-delay-ms", "--watch":
					i++
					if i == len(args) || args[i] == "" {
						return fmt.Errorf("missing value for %s", args[i-1])
					}
				default:
					return fmt.Errorf("unexpected argument %q", args[i])
				}
			}
		default:
			mode = args[0]
			if len(args) == 3 && mode == "apply" && args[1] == "--review" && args[2] != "" {
				review = args[2]
			} else if len(args) > 1 {
				return fmt.Errorf("unexpected argument %q", args[1])
			}
		}
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	switch mode {
	case "help":
		_, err := fmt.Fprintln(out, "triage [--dark|--light] | demo | list | sample | preview < plan.json | apply [--review review.json] < plan.json\nTRIAGE_FILE overrides the local board path. Only apply writes a CLI plan.")
		return err
	case "sample":
		return enc.Encode(sample())
	case "demo":
		return launch("", true)
	case "gui", "list", "preview", "apply":
	default:
		return fmt.Errorf("unknown command %q, try triage help", mode)
	}
	if mode == "apply" && os.Getenv("TRIAGE_DEMO") == "1" {
		return fmt.Errorf("cannot apply changes with TRIAGE_DEMO=1")
	}
	path := os.Getenv("TRIAGE_FILE")
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, "TailNative", "Triage", "board.json")
	}
	if mode == "gui" {
		return launch(path, os.Getenv("TRIAGE_DEMO") == "1")
	}
	b, save, err := openBoard(path)
	if err != nil {
		return err
	}
	if mode == "list" {
		return enc.Encode(b)
	}
	calls, err := readPlan(in)
	if err != nil {
		return err
	}
	s := newSession(b, save)
	next, err := s.Preview(calls...)
	if err != nil {
		return err
	}
	result := struct {
		Applied bool  `json:"applied"`
		Before  Board `json:"before"`
		After   Board `json:"after"`
	}{false, b, next}
	if review != "" {
		expected, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		f, err := os.Open(review)
		if err != nil {
			return err
		}
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, 2*int64(len(expected))+4))
		if err != nil {
			return err
		}
		// Compare both states including assigned IDs and order. Save also
		// checks for a concurrent write after this process opened the file.
		if !bytes.Equal(bytes.ReplaceAll(bytes.TrimSpace(raw), []byte("\r\n"), []byte("\n")), expected) {
			return fmt.Errorf("review mismatch: regenerate and inspect the preview before applying")
		}
	}
	if mode == "apply" {
		if err := s.Execute(calls...); err != nil {
			return err
		}
		result.Applied = true
	}
	return enc.Encode(result)
}

func readPlan(in io.Reader) ([]command, error) {
	const maxSize = 1 << 20
	data, err := io.ReadAll(io.LimitReader(in, maxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSize || !utf8.Valid(data) {
		return nil, fmt.Errorf("需要不超过 1 MiB 的 UTF-8 操作文件")
	}
	var rows []json.RawMessage
	if err = json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 || len(rows) > 500 {
		return nil, fmt.Errorf("每批需要 1–500 个操作")
	}
	calls := make([]command, len(rows))
	for k, row := range rows {
		c := &calls[k]
		var a json.RawMessage
		if err := decodeFields(row, map[string]any{"name": &c.Name, "args": &a}); err != nil {
			return nil, fmt.Errorf("operation %d: %w", k+1, err)
		}
		i := &c.Args
		f := map[string]any{"id": &i.ID}
		var optional []string
		switch c.Name {
		case "add", "edit":
			f["title"], f["notes"], f["priority"], f["status"] = &i.Title, &i.Notes, &i.Priority, &i.Status
			if c.Name == "add" {
				optional = []string{"id", "notes", "priority", "status"}
			}
		case "move":
			f["status"] = &i.Status
		case "remove":
		default:
			return nil, fmt.Errorf("operation %d: unknown name %q", k+1, c.Name)
		}
		if err := decodeFields(a, f, optional...); err != nil {
			return nil, fmt.Errorf("operation %d: %w", k+1, err)
		}
	}
	return calls, nil
}
