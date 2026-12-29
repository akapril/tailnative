// Package codeeditor models a small UTF-8 source document. The host owns the
// file and dispatches edits on the same thread as the native text control.
package codeeditor

import (
	"strings"
	"unicode/utf8"
)

const (
	historyLimit = 48
	pageSize     = 12
	// Prevent a short, common query and a long replacement from expanding
	// the result without bound. Input and shrinking edits have no such limit.
	maxExpanded = 8 << 20
)

type snapshot struct {
	text string
	at   int // byte offset in text, always a rune boundary
}

// Editor holds one document. Use New to initialize it.
type Editor struct {
	snapshot
	undo, redo                   []snapshot
	language, query, replacement string
	preview, searching           bool
	revision                     uint64
}

// View is ready to bind to ui-code-editor. Line and Column are one-based
// and describe the last edit or navigation point, independent of OS selection.
type View struct {
	Text, Language, Query, Replacement          string
	Lines, Characters, Line, Column             int
	Match, Matches                              int
	Revision                                    uint64
	CanUndo, CanRedo, CanReplace, CanReplaceAll bool
	Preview, Searching, HasPrev, HasNext        bool
	Rows                                        []Row
}

// New starts an empty history with Go syntax coloring in the preview.
func New(text string) *Editor {
	return &Editor{snapshot: snapshot{text: clean(text)}, language: "go"}
}

// Normalize pasted input for a UTF-8 template value and a consistent line index.
func clean(text string) string {
	if strings.Contains(text, "\r") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	text = strings.ToValidUTF8(text, "\ufffd")
	return strings.Map(func(r rune) rune {
		if (r < ' ' && r != '\t' && r != '\n') || r == 0xfffe || r == 0xffff {
			return '\ufffd'
		}
		return r
	}, text)
}

func (e *Editor) Text() string { return e.text }

// SetLanguage chooses "go" or "text" without changing the document.
func (e *Editor) SetLanguage(language string) bool {
	if language == e.language || (language != "go" && language != "text") {
		return false
	}
	e.language = language
	return true
}

// Input takes the full value from a native change event. The changed range
// identifies the approximate end of the edit, even for a mid-line insertion.
func (e *Editor) Input(text string) bool {
	text = clean(text)
	if text == e.text {
		return false
	}
	start := 0
	for start < len(e.text) && start < len(text) && e.text[start] == text[start] {
		start++
	}
	for start > 0 && start < len(text) && !utf8.RuneStart(text[start]) {
		start--
	}
	at := len(text)
	for i := len(e.text); i > start && at > start && e.text[i-1] == text[at-1]; i-- {
		at--
	}
	for at < len(text) && !utf8.RuneStart(text[at]) {
		at++
	}
	return e.write(text, at, false)
}

func (e *Editor) write(text string, at int, programmatic bool) bool {
	if text == e.text {
		return false
	}
	e.undo = remember(e.undo, e.snapshot)
	e.redo = nil
	e.snapshot = snapshot{text, at}
	// External commands must replace a focused editor on drivers that keep
	// the IME buffer intact. Ordinary typing retains the exact native control.
	if programmatic {
		e.revision++
	}
	return true
}

// Keep at least the latest snapshot, even for an unusually large paste.
func remember(history []snapshot, latest snapshot) []snapshot {
	total := len(latest.text)
	for i := len(history) - 1; i >= 0; i-- {
		total += len(history[i].text)
		if total > maxExpanded || len(history)-i >= historyLimit {
			clear(history[:i+1])
			history = history[i+1:]
			break
		}
	}
	return append(history, latest)
}

func (e *Editor) restore(from, to *[]snapshot) bool {
	if len(*from) == 0 {
		return false
	}
	i := len(*from) - 1
	*to = remember(*to, e.snapshot)
	e.snapshot = (*from)[i]
	(*from)[i] = snapshot{}
	*from = (*from)[:i]
	e.revision++
	return true
}

func (e *Editor) SetQuery(query string) {
	query = clean(query)
	if query == e.query {
		return
	}
	e.query = query
	if query != "" {
		if i := strings.Index(e.text, query); i >= 0 {
			e.at = i
			if e.searching {
				e.preview = true
			}
		}
	}
}

func (e *Editor) SetReplacement(replacement string) { e.replacement = clean(replacement) }

// GoTo opens the page containing line and marks its first column.
func (e *Editor) GoTo(line int) bool {
	if line < 1 {
		return false
	}
	at := 0
	for ; line > 1; line-- {
		n := strings.IndexByte(e.text[at:], '\n')
		if n < 0 {
			return false
		}
		at += n + 1
	}
	e.at, e.preview = at, true
	return true
}

func (e *Editor) line() (start, end int) {
	start = strings.LastIndexByte(e.text[:e.at], '\n') + 1
	end = len(e.text)
	if i := strings.IndexByte(e.text[e.at:], '\n'); i >= 0 {
		end = e.at + i
	}
	return
}

func (e *Editor) editLine(cmd string) bool {
	start, end := e.line()
	line := e.text[start:end]
	switch cmd {
	case "indent":
		return e.write(e.text[:start]+"\t"+e.text[start:], e.at+1, true)
	case "outdent":
		n := min(4, len(line)-len(strings.TrimLeft(line, " ")))
		if strings.HasPrefix(line, "\t") {
			n = 1
		}
		return e.write(e.text[:start]+e.text[start+n:], max(start, e.at-n), true)
	case "duplicate":
		return e.write(e.text[:end]+"\n"+e.text[start:], e.at+len(line)+1, true)
	case "delete":
		if end < len(e.text) {
			end++
		} else if start > 0 {
			start--
		}
		return e.write(e.text[:start]+e.text[end:], start, true)
	}
	return false
}

// Search is literal and non-overlapping. Keep only neighboring offsets even
// for a one-character query in a large document.
type matches struct {
	count, current, prev, next int
}

func (e *Editor) find() matches {
	m := matches{prev: -1, next: -1}
	if e.query == "" {
		return m
	}
	first, last := -1, -1
	for i := 0; i < len(e.text); {
		n := strings.Index(e.text[i:], e.query)
		if n < 0 {
			break
		}
		i += n
		if first < 0 {
			first = i
		}
		last = i
		m.count++
		switch {
		case i < e.at:
			m.prev = i
		case i == e.at:
			m.current = m.count
		case m.next < 0:
			m.next = i
		}
		i += len(e.query)
	}
	if m.prev < 0 {
		m.prev = last
	}
	if m.next < 0 {
		m.next = first
	}
	return m
}

func (e *Editor) canReplace(n int) bool {
	if n <= 0 || e.replacement == e.query {
		return false
	}
	delta := len(e.replacement) - len(e.query)
	return delta <= 0 || delta <= (maxExpanded-len(e.text))/n
}

func (e *Editor) searchAction(cmd string) bool {
	m := e.find()
	if m.count == 0 {
		return false
	}
	switch cmd {
	case "next", "prev":
		e.at = m.next
		if cmd == "prev" {
			e.at = m.prev
		}
		e.preview = true
		return true
	case "replace":
		if m.current == 0 || !e.canReplace(1) {
			return false
		}
		at := e.at + len(e.replacement)
		e.write(e.text[:e.at]+e.replacement+e.text[e.at+len(e.query):], at, true)
		m = e.find()
		if m.current == 0 && m.next >= 0 {
			e.at = m.next
		}
		return true
	case "replace-all":
		if !e.canReplace(m.count) {
			return false
		}
		at := strings.Index(e.text, e.query) + len(e.replacement)
		return e.write(strings.ReplaceAll(e.text, e.query, e.replacement), at, true)
	}
	return false
}

// Action runs a toolbar command. It reports whether the command was accepted.
func (e *Editor) Action(cmd string) bool {
	switch cmd {
	case "undo":
		return e.restore(&e.undo, &e.redo)
	case "redo":
		return e.restore(&e.redo, &e.undo)
	case "indent", "outdent", "duplicate", "delete":
		return e.editLine(cmd)
	case "search":
		e.searching = !e.searching
	case "preview":
		e.preview = !e.preview
	case "next", "prev", "replace", "replace-all":
		return e.searchAction(cmd)
	case "page-prev", "page-next":
		line := strings.Count(e.text[:e.at], "\n")/pageSize*pageSize + 1
		if cmd == "page-prev" {
			return e.GoTo(line - pageSize)
		}
		return e.GoTo(line + pageSize)
	default:
		return false
	}
	return true
}

func (e *Editor) View() View {
	start, _ := e.line()
	m := e.find()
	v := View{
		Text: e.text, Language: e.language, Query: e.query, Replacement: e.replacement,
		Lines: strings.Count(e.text, "\n") + 1, Characters: utf8.RuneCountInString(e.text),
		Line: strings.Count(e.text[:e.at], "\n") + 1, Column: utf8.RuneCountInString(e.text[start:e.at]) + 1,
		Matches: m.count, Match: m.current, Revision: e.revision,
		CanUndo: len(e.undo) > 0, CanRedo: len(e.redo) > 0,
		CanReplace: m.current > 0 && e.canReplace(1), CanReplaceAll: e.canReplace(m.count),
		Preview: e.preview, Searching: e.searching,
	}
	if e.preview {
		first := (v.Line-1)/pageSize*pageSize + 1
		v.HasPrev, v.HasNext = first > 1, first+pageSize <= v.Lines
		v.Rows = e.rows(first, v.Line, m.current > 0 && e.searching)
	}
	return v
}
