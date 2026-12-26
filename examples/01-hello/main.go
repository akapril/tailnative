package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tailnative/tailnative"
)

const ui = `
<div class="flex flex-col gap-4 p-5 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center gap-3">
    <img src="sf:sparkles" class="w-6 h-6 text-blue-600 dark:text-blue-400" />
    <div class="flex flex-col flex-1">
      <h1 class="text-lg font-bold text-slate-900 dark:text-white">TailNative</h1>
      <p class="text-xs text-slate-500 dark:text-slate-400">Zero WebView · Zero CGO · Pure Go + AppKit</p>
    </div>
    <span class="px-3 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">{{.SizeLabel}}</span>
  </div>
  <div class="flex flex-row items-center gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl shadow-sm">
    <input class="flex-1 text-sm" placeholder="Type your name..." value="{{.Name}}" on:change="setName" on:submit="greet" />
    <button class="bg-blue-600 text-white rounded-md font-semibold text-sm" on:click="greet">Greet</button>
  </div>
  <div class="flex flex-row items-center justify-between px-3 py-2 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg">
    <span class="text-sm font-medium text-slate-700 dark:text-slate-200">{{.Greeting}}</span>
    <span class="text-xs font-mono text-slate-400">{{.Count}} calls</span>
  </div>
</div>`

type state struct {
	Name      string
	Greeting  string
	SizeLabel string
	Count     int
}

func exeSizeLabel() string {
	exe, err := os.Executable()
	if err != nil {
		return "native"
	}
	fi, err := os.Stat(exe)
	if err != nil {
		return "native"
	}
	return fmt.Sprintf("%.1f MB", float64(fi.Size())/1_000_000)
}

func main() {
	s := &state{Greeting: "Press Greet or hit Enter", SizeLabel: exeSizeLabel()}
	app := tailnative.New("TailNative Hello", 480, 220)
	app.On("setName", func(e tailnative.Event) {
		s.Name = e.Value
	})
	app.On("greet", func(tailnative.Event) {
		s.Count++
		name := strings.TrimSpace(s.Name)
		if name == "" {
			name = "World"
		}
		s.Greeting = "Hello, " + name + "!"
	})
	if err := app.Run(ui, s); err != nil {
		log.Fatal(err)
	}
}
