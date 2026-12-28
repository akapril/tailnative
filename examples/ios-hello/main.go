//go:build ios && arm64 && cgo

package main

import "C"

import (
	"fmt"
	"log"
	"strings"

	"github.com/akapril/tailnative"
)

const ui = `<div class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center justify-between">
    <div class="flex flex-col gap-1">
      <h1 class="text-xl font-bold text-slate-900 dark:text-white">TailNative</h1>
      <span class="text-xs text-slate-500 dark:text-slate-400">iOS arm64 · Native UIKit · Zero WebView</span>
    </div>
    <span class="px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">Go+UIKit</span>
  </div>

  <div class="flex flex-col gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <span class="text-xs font-semibold text-slate-500 dark:text-slate-400">YOUR NAME</span>
    <input class="h-11 text-sm" placeholder="Enter your name..." value="{{.Name}}" on:change="setName" on:submit="greet" />
    <div class="flex flex-row gap-2">
      <button class="flex-1 h-11 bg-blue-600 text-white rounded-lg text-sm font-semibold" on:click="greet">Greet</button>
      <button class="w-24 h-11 bg-slate-200 dark:bg-slate-700 text-slate-900 dark:text-white rounded-lg text-sm font-medium" on:click="reset">Reset</button>
    </div>
  </div>

  <div class="flex flex-col gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <div class="flex flex-row items-center justify-between">
      <span class="text-sm font-medium text-slate-900 dark:text-white">{{.Greeting}}</span>
      <span class="text-xs font-mono text-blue-600 dark:text-blue-400">{{.Count}} calls</span>
    </div>
    <progress class="h-2 rounded-full bg-slate-200 dark:bg-slate-700 text-blue-600" progress="{{.Pct}}" />
  </div>

  <div class="flex flex-row items-center justify-between p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <div class="flex flex-col gap-1">
      <span class="text-sm font-semibold text-slate-900 dark:text-white">Native UISwitch</span>
      <span class="text-xs text-slate-500 dark:text-slate-400">Status: {{.SyncLabel}}</span>
    </div>
    <toggle checked="{{.AutoSync}}" on:toggle="toggleSync">Auto</toggle>
  </div>
</div>`

type state struct {
	Name      string
	Greeting  string
	Count     int
	Pct       float64
	AutoSync  bool
	SyncLabel string
}

//export TailNativeStart
func TailNativeStart() {
	s := &state{
		Greeting:  "Tap Greet to test native UIKit!",
		AutoSync:  true,
		SyncLabel: "ON",
	}
	app := tailnative.New("TailNative iOS", 390, 844)
	app.On("setName", func(e tailnative.Event) {
		s.Name = e.Value
	})
	app.On("greet", func(tailnative.Event) {
		s.Count++
		s.Pct = float64((s.Count * 20) % 101)
		who := strings.TrimSpace(s.Name)
		if who == "" {
			who = "iPhone"
		}
		s.Greeting = fmt.Sprintf("Hello, %s!", who)
	})
	app.On("reset", func(tailnative.Event) {
		s.Name = ""
		s.Count = 0
		s.Pct = 0
		s.Greeting = "Reset done."
	})
	app.On("toggleSync", func(e tailnative.Event) {
		s.AutoSync = e.Checked
		if s.AutoSync {
			s.SyncLabel = "ON"
		} else {
			s.SyncLabel = "OFF"
		}
	})
	if err := app.Run(ui, s); err != nil {
		log.Printf("tailnative ios start error: %v", err)
	}
}

func main() {}
