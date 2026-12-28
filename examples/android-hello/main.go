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
	"strings"
	"sync"
	"unsafe"

	"github.com/akapril/tailnative"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/mobile/android"
)

type appState struct {
	mu       sync.Mutex
	name     string
	mode     string
	note     string
	greeting string
	count    int
	autoSync bool
}

var (
	app = tailnative.New("TailNative", 0, 0)
	st  = &appState{
		mode:     "Balanced",
		note:     "Multiline native EditText\nShared Go layout engine",
		greeting: "Tap Greet to test native Android View!",
		autoSync: true,
	}
	sessMu sync.Mutex
	sess   mobile.Session
)

// Restore only this Activity's form, without writing a preferences file.
func init() {
	type form struct {
		Name, Mode, Note, Greeting string
		Count                      int
		AutoSync                   bool
	}
	app.OnSaveState(func() string {
		st.mu.Lock()
		f := form{st.name, st.mode, st.note, st.greeting, st.count, st.autoSync}
		st.mu.Unlock()
		b, _ := json.Marshal(f)
		return string(b)
	}).OnRestoreState(func(state string) {
		var f form
		if json.Unmarshal([]byte(state), &f) != nil || f.Mode == "" {
			return
		}
		st.mu.Lock()
		st.name, st.mode, st.note = f.Name, f.Mode, f.Note
		st.greeting, st.count, st.autoSync = f.Greeting, f.Count, f.AutoSync
		st.mu.Unlock()
	})
	android.BindLifecycle(app)
}

func renderHTML(width, height float64, dark bool, full bool) string {
	st.mu.Lock()
	name := html.EscapeString(st.name)
	mode := html.EscapeString(st.mode)
	note := html.EscapeString(st.note)
	greeting := html.EscapeString(st.greeting)
	count := st.count
	autoSync := st.autoSync
	st.mu.Unlock()

	checkedAttr := ""
	if autoSync {
		checkedAttr = `checked="true"`
	}
	syncLabel := "OFF"
	if autoSync {
		syncLabel = "ON"
	}

	tpl := fmt.Sprintf(`<div class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center justify-between gap-2">
    <div class="flex flex-col gap-1">
      <h1 class="text-xl font-bold text-slate-900 dark:text-white">TailNative</h1>
      <span class="text-xs text-slate-500 dark:text-slate-400">Android arm64 · Native Views · Zero WebView</span>
    </div>
    <span class="px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">Go+JNI</span>
  </div>

  <div class="flex flex-col gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">YOUR NAME</span>
    <input class="h-11 text-sm text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" placeholder="Enter your name..." value="%s" on:change="setName" on:submit="greet" />
    <div class="flex flex-row gap-2">
      <button class="flex-1 h-11 bg-blue-600 text-white rounded-lg text-sm font-semibold" on:click="greet">Greet</button>
      <button class="w-24 h-11 bg-slate-200 dark:bg-slate-700 text-slate-900 dark:text-white rounded-lg text-sm font-medium" on:click="reset">Reset</button>
    </div>
  </div>

  <div class="flex flex-col gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <div class="flex flex-row items-center justify-between">
      <span class="text-sm font-medium text-slate-900 dark:text-white">%s</span>
      <span class="text-xs font-mono text-blue-600 dark:text-blue-400">%d calls</span>
    </div>
    <progress class="h-2 rounded-full bg-slate-200 dark:bg-slate-700 text-blue-600" progress="%d" />
  </div>

  <div class="flex flex-row items-center justify-between gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-sm font-semibold text-slate-900 dark:text-white">Profile</span>
    <select class="w-40 h-10 text-sm text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" options="Fast|Balanced|Accurate" value="%s" on:change="setMode" />
  </div>

  <div class="flex flex-row items-center justify-between p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <div class="flex flex-col gap-1">
      <span class="text-sm font-semibold text-slate-900 dark:text-white">Native Switch</span>
      <span class="text-xs text-slate-500 dark:text-slate-400">Mode: %s · Status: %s</span>
    </div>
    <toggle %s on:toggle="toggleSync">Auto</toggle>
  </div>

  <div class="flex flex-col gap-1 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">NOTES (MULTILINE)</span>
    <textarea class="h-20 text-xs font-mono text-slate-900 dark:text-white bg-slate-50 dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg" value="%s" on:change="setNote"></textarea>
  </div>

  <div class="flex flex-col flex-1 gap-2 p-3 overflow-y-auto bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">NATIVE RENDERED CARDS</span>
    <div class="flex flex-row items-center justify-between px-3 py-2 bg-slate-50 dark:bg-slate-900 rounded-lg">
      <span class="text-sm text-slate-900 dark:text-white">Reusable TailNativeView SDK</span>
      <span class="px-2 py-0.5 rounded-full bg-indigo-100 dark:bg-indigo-950 text-indigo-700 dark:text-indigo-400 text-xs font-semibold">SDK</span>
    </div>
    <div class="flex flex-row items-center justify-between px-3 py-2 bg-slate-50 dark:bg-slate-900 rounded-lg">
      <span class="text-sm text-slate-900 dark:text-white">macOS · Windows · Linux · Android</span>
      <span class="px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">4 OS</span>
    </div>
  </div>
</div>`, name, greeting, count, (count*20)%101, mode, mode, syncLabel, checkedAttr, note)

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

//export Java_dev_tailnative_hello_TailNativeActivity_nativeRender
func Java_dev_tailnative_hello_TailNativeActivity_nativeRender(env *C.JNIEnv, _ C.jobject, width C.jfloat, height C.jfloat, dark C.jboolean) C.jstring {
	out := renderHTML(float64(width), float64(height), dark != 0, true)
	cs := C.CString(out)
	defer C.free(unsafe.Pointer(cs))
	return C.jni_str(env, cs)
}

//export Java_dev_tailnative_hello_TailNativeActivity_nativeEvent
func Java_dev_tailnative_hello_TailNativeActivity_nativeEvent(env *C.JNIEnv, _ C.jobject, jName C.jstring, jValue C.jstring, jChecked C.jboolean, width C.jfloat, height C.jfloat, dark C.jboolean) C.jstring {
	cName := C.jni_utf(env, jName)
	cVal := C.jni_utf(env, jValue)
	name := C.GoString(cName)
	val := C.GoString(cVal)
	C.jni_rel(env, jName, cName)
	C.jni_rel(env, jValue, cVal)

	shouldRender := true
	st.mu.Lock()
	switch name {
	case "setName":
		st.name = val
		shouldRender = false
	case "setNote":
		st.note = val
		shouldRender = false
	case "setMode":
		st.mode = val
	case "greet":
		st.count++
		who := strings.TrimSpace(st.name)
		if who == "" {
			who = "Android"
		}
		st.greeting = "Hello, " + who + "!"
	case "reset":
		st.name = ""
		st.count = 0
		st.mode = "Balanced"
		st.greeting = "Reset done."
	case "toggleSync":
		st.autoSync = jChecked != 0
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
