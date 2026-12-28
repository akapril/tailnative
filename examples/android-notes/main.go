//go:build android && cgo

package main

/*
#include <jni.h>
#include <stdlib.h>

static const char* jni_utf(JNIEnv* env, jstring s) {
    if (!s) return "";
    return (*env)->GetStringUTFChars(env, s, NULL);
}
static void jni_rel(JNIEnv* env, jstring s, const char* c) {
    if (s && c) (*env)->ReleaseStringUTFChars(env, s, c);
}
static jstring jni_str(JNIEnv* env, const char* s) {
    return (*env)->NewStringUTF(env, s ? s : "");
}
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/akapril/tailnative"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/mobile/android"
)

type note struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Body     string `json:"body"`
}

type appState struct {
	mu       sync.Mutex
	dataFile string
	notes    []note
	nextID   int
	query    string
	filter   string

	// Editor draft
	editID    int
	editTitle string
	editCat   string
	editBody  string
}

var (
	app = tailnative.New("TailNotes", 0, 0)
	st  = &appState{
		filter:  "All",
		editCat: "Work",
	}
	router = tailnative.NewRouter(tailnative.Route{Path: "/list", Title: "Notes"})
	sessMu sync.Mutex
	sess   mobile.Session
)

// Saved notes stay in notes.json. The instance Bundle holds only transient
// filters and the current editor draft, never the entire note list.
func init() {
	type screen struct {
		Query, Filter string
		Draft         *note
	}
	app.OnSaveState(func() string {
		st.mu.Lock()
		s := screen{Query: st.query, Filter: st.filter}
		if router.Current().Path == "/edit" {
			s.Draft = &note{ID: st.editID, Title: st.editTitle, Category: st.editCat, Body: st.editBody}
		}
		st.mu.Unlock()
		b, _ := json.Marshal(s)
		return string(b)
	}).OnRestoreState(func(state string) {
		var s screen
		if json.Unmarshal([]byte(state), &s) != nil || s.Filter == "" {
			return
		}
		st.mu.Lock()
		st.query, st.filter = s.Query, s.Filter
		if d := s.Draft; d != nil {
			st.editID, st.editTitle, st.editCat, st.editBody = d.ID, d.Title, d.Category, d.Body
		}
		st.mu.Unlock()
		router.Reset(tailnative.Route{Path: "/list", Title: "Notes"})
		if s.Draft != nil {
			title := "New Note"
			if s.Draft.ID > 0 {
				title = "Edit Note"
			}
			router.Push(tailnative.Route{Path: "/edit", Title: title})
		}
	})
	android.BindLifecycle(app)
}

func seedNotes() []note {
	cats := []string{"Work", "Personal", "Ideas"}
	out := make([]note, 0, 50)
	for i := 1; i <= 50; i++ {
		cat := cats[(i-1)%len(cats)]
		out = append(out, note{
			ID:       i,
			Title:    fmt.Sprintf("Note #%02d — %s item", i, cat),
			Category: cat,
			Body:     fmt.Sprintf("TailNative native Android View note #%d.\nCategory: %s\nScrollable virtualized list + Router + Reconciler.", i, cat),
		})
	}
	return out
}

func loadNotes(dir string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if dir != "" {
		st.dataFile = filepath.Join(dir, "notes.json")
	}
	if st.dataFile != "" {
		if raw, err := os.ReadFile(st.dataFile); err == nil {
			var loaded []note
			if json.Unmarshal(raw, &loaded) == nil && len(loaded) > 0 {
				st.notes = loaded
				maxID := 0
				for _, n := range loaded {
					if n.ID > maxID {
						maxID = n.ID
					}
				}
				st.nextID = maxID + 1
				return
			}
		}
	}
	st.notes = seedNotes()
	st.nextID = len(st.notes) + 1
}

func saveNotesLocked() {
	if st.dataFile == "" {
		return
	}
	if b, err := json.Marshal(st.notes); err == nil {
		_ = os.WriteFile(st.dataFile, b, 0o644)
	}
}

func badgeClasses(cat string) string {
	switch cat {
	case "Work":
		return "bg-indigo-100 dark:bg-indigo-950 text-indigo-700 dark:text-indigo-400"
	case "Personal":
		return "bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400"
	default:
		return "bg-amber-100 dark:bg-amber-950 text-amber-700 dark:text-amber-400"
	}
}

func renderHTML(width, height float64, dark, full bool) string {
	route := router.Current()
	st.mu.Lock()
	var tpl string
	if route.Path == "/edit" {
		heading := "New Note"
		delBtn := ""
		if st.editID > 0 {
			heading = "Edit Note"
			delBtn = `<button class="w-20 h-9 bg-rose-100 dark:bg-rose-950 text-rose-700 dark:text-rose-400 rounded-lg text-xs font-semibold" on:click="deleteNote">Delete</button>`
		}
		tpl = fmt.Sprintf(`<div key="page-edit" class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center justify-between gap-2">
    <button class="w-20 h-9 bg-slate-200 dark:bg-slate-700 text-slate-900 dark:text-white rounded-lg text-xs font-semibold" on:click="back">Back</button>
    <h1 class="text-lg font-bold text-slate-900 dark:text-white">%s</h1>
    %s
  </div>
  <div class="flex flex-col gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">TITLE</span>
    <input class="h-11 text-sm text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" placeholder="Note title..." value="%s" on:change="setTitle" />
    <div class="flex flex-row items-center justify-between gap-2">
      <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">CATEGORY</span>
      <select class="w-36 h-9 text-sm text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" options="Work|Personal|Ideas" value="%s" on:change="setEditCat" />
    </div>
  </div>
  <div class="flex flex-col flex-1 gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">CONTENT</span>
    <textarea class="flex-1 text-sm text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" value="%s" on:change="setBody"></textarea>
  </div>
  <button class="h-12 bg-blue-600 text-white rounded-xl text-sm font-semibold" on:click="saveNote">Save Note</button>
</div>`, heading, delBtn, html.EscapeString(st.editTitle), html.EscapeString(st.editCat), html.EscapeString(st.editBody))
	} else {
		q := strings.ToLower(strings.TrimSpace(st.query))
		var rows strings.Builder
		shown := 0
		for _, n := range st.notes {
			if st.filter != "All" && n.Category != st.filter {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(n.Title), q) && !strings.Contains(strings.ToLower(n.Body), q) {
				continue
			}
			shown++
			rows.WriteString(fmt.Sprintf(
				`<div key="n-%d" class="flex flex-row items-center justify-between px-3 py-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl" value="%d" on:click="openNote">
  <span class="flex-1 text-sm font-medium text-slate-900 dark:text-white truncate">%s</span>
  <span class="px-2 py-1 rounded-full text-xs font-semibold %s">%s</span>
</div>`, n.ID, n.ID, html.EscapeString(n.Title), badgeClasses(n.Category), html.EscapeString(n.Category)))
		}
		tpl = fmt.Sprintf(`<div key="page-list" class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center justify-between gap-2">
    <div class="flex flex-col flex-1">
      <h1 class="text-xl font-bold text-slate-900 dark:text-white">TailNotes</h1>
      <span class="text-xs text-slate-500 dark:text-slate-400">Router · Reconciler · Virtualized List</span>
    </div>
    <span class="px-2 py-1 rounded-full bg-blue-100 dark:bg-blue-950 text-blue-700 dark:text-blue-400 text-xs font-semibold">%d / %d</span>
    <button class="w-16 h-9 bg-blue-600 text-white rounded-lg text-xs font-semibold" on:click="newNote">+ New</button>
  </div>
  <div class="flex flex-row items-center gap-2">
    <input class="flex-1 h-10 text-sm text-slate-900 dark:text-white bg-white dark:bg-slate-800 border border-slate-300 dark:border-slate-600 rounded-lg" placeholder="Search notes..." value="%s" on:change="setQuery" />
    <select class="w-28 h-10 text-xs text-slate-900 dark:text-white bg-white dark:bg-slate-800 border border-slate-300 dark:border-slate-600 rounded-lg" options="All|Work|Personal|Ideas" value="%s" on:change="setFilter" />
  </div>
  <div class="flex flex-col flex-1 gap-2 pb-4 overflow-y-auto">
    %s
  </div>
</div>`, shown, len(st.notes), html.EscapeString(st.query), html.EscapeString(st.filter), rows.String())
	}
	st.mu.Unlock()

	sessMu.Lock()
	var (
		out string
		err error
	)
	if full {
		out, err = sess.RenderFull(tpl, width, height, dark)
	} else {
		out, err = sess.RenderPatch(tpl, width, height, dark)
	}
	sessMu.Unlock()
	if err != nil {
		return `{"t":"span","tx":"` + html.EscapeString(err.Error()) + `","x":16,"y":40,"w":300,"h":40}`
	}
	return out
}

//export Java_dev_tailnative_notes_TailNativeActivity_nativeInit
func Java_dev_tailnative_notes_TailNativeActivity_nativeInit(env *C.JNIEnv, _ C.jobject, jDir C.jstring) {
	cDir := C.jni_utf(env, jDir)
	dir := C.GoString(cDir)
	C.jni_rel(env, jDir, cDir)
	loadNotes(dir)
}

//export Java_dev_tailnative_notes_TailNativeActivity_nativeRender
func Java_dev_tailnative_notes_TailNativeActivity_nativeRender(env *C.JNIEnv, _ C.jobject, width C.jfloat, height C.jfloat, dark C.jboolean) C.jstring {
	out := renderHTML(float64(width), float64(height), dark != 0, true)
	cs := C.CString(out)
	defer C.free(unsafe.Pointer(cs))
	return C.jni_str(env, cs)
}

//export Java_dev_tailnative_notes_TailNativeActivity_nativeEvent
func Java_dev_tailnative_notes_TailNativeActivity_nativeEvent(env *C.JNIEnv, obj C.jobject, jName C.jstring, jValue C.jstring, jChecked C.jboolean, width C.jfloat, height C.jfloat, dark C.jboolean) C.jstring {
	_, _ = obj, jChecked
	cName := C.jni_utf(env, jName)
	cVal := C.jni_utf(env, jValue)
	name := C.GoString(cName)
	val := C.GoString(cVal)
	C.jni_rel(env, jName, cName)
	C.jni_rel(env, jValue, cVal)

	shouldRender := true
	st.mu.Lock()
	switch name {
	case "setQuery":
		st.query = val
	case "setFilter":
		st.filter = val
	case "setTitle":
		st.editTitle = val
		shouldRender = false
	case "setBody":
		st.editBody = val
		shouldRender = false
	case "setEditCat":
		st.editCat = val
		shouldRender = false
	case "newNote":
		st.editID = 0
		st.editTitle = ""
		st.editCat = "Work"
		st.editBody = ""
		router.Push(tailnative.Route{Path: "/edit", Title: "New Note"})
	case "openNote":
		if id, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			for _, n := range st.notes {
				if n.ID == id {
					st.editID = n.ID
					st.editTitle = n.Title
					st.editCat = n.Category
					st.editBody = n.Body
					router.Push(tailnative.Route{Path: "/edit", Title: "Edit Note"})
					break
				}
			}
		}
	case "saveNote":
		title := strings.TrimSpace(st.editTitle)
		if title == "" {
			title = "Untitled Note"
		}
		if st.editID > 0 {
			for i := range st.notes {
				if st.notes[i].ID == st.editID {
					st.notes[i].Title = title
					st.notes[i].Category = st.editCat
					st.notes[i].Body = st.editBody
					break
				}
			}
		} else {
			n := note{
				ID:       st.nextID,
				Title:    title,
				Category: st.editCat,
				Body:     st.editBody,
			}
			st.nextID++
			st.notes = append([]note{n}, st.notes...)
		}
		saveNotesLocked()
		router.Pop()
	case "deleteNote":
		if st.editID > 0 {
			kept := make([]note, 0, len(st.notes))
			for _, n := range st.notes {
				if n.ID != st.editID {
					kept = append(kept, n)
				}
			}
			st.notes = kept
			saveNotesLocked()
		}
		router.Pop()
	case "back":
		router.Pop()
	}
	st.mu.Unlock()

	if !shouldRender {
		empty := C.CString("")
		defer C.free(unsafe.Pointer(empty))
		return C.jni_str(env, empty)
	}
	out := renderHTML(float64(width), float64(height), dark != 0, false)
	cs := C.CString(out)
	defer C.free(unsafe.Pointer(cs))
	return C.jni_str(env, cs)
}

func main() {}
