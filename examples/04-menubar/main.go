package main

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/akapril/tailnative"
)

const ui = `
<div class="flex flex-col gap-3 p-4">
  <div class="flex flex-row items-center justify-between">
    <div class="flex flex-row items-center gap-2">
      <img src="sf:cpu.fill" class="w-5 h-5 text-violet-600 dark:text-violet-400" />
      <h1 class="text-base font-bold text-slate-900 dark:text-white">Pulse</h1>
    </div>
    <span class="px-2 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">{{if .Paused}}Paused{{else}}Live{{end}}</span>
  </div>

  <div class="grid grid-cols-2 gap-2">
    <div class="flex flex-col gap-1 p-3 bg-white/75 dark:bg-slate-800/75 border border-slate-200 dark:border-slate-700 rounded-xl">
      <span class="text-xs text-slate-500 dark:text-slate-400">Go Heap</span>
      <span class="text-lg font-bold font-mono text-slate-900 dark:text-white">{{.HeapMB}}</span>
    </div>
    <div class="flex flex-col gap-1 p-3 bg-white/75 dark:bg-slate-800/75 border border-slate-200 dark:border-slate-700 rounded-xl">
      <span class="text-xs text-slate-500 dark:text-slate-400">Goroutines</span>
      <span class="text-lg font-bold font-mono text-slate-900 dark:text-white">{{.Goroutines}}</span>
    </div>
    <div class="flex flex-col gap-1 p-3 bg-white/75 dark:bg-slate-800/75 border border-slate-200 dark:border-slate-700 rounded-xl">
      <span class="text-xs text-slate-500 dark:text-slate-400">GC Cycles</span>
      <span class="text-lg font-bold font-mono text-slate-900 dark:text-white">{{.GCCount}}</span>
    </div>
    <div class="flex flex-col gap-1 p-3 bg-white/75 dark:bg-slate-800/75 border border-slate-200 dark:border-slate-700 rounded-xl">
      <span class="text-xs text-slate-500 dark:text-slate-400">Uptime</span>
      <span class="text-lg font-bold font-mono text-slate-900 dark:text-white">{{.Uptime}}</span>
    </div>
  </div>

  <div class="flex flex-row items-center justify-between pt-1">
    <div class="flex flex-row items-center gap-2">
      <toggle checked="{{.Paused}}" on:toggle="togglePause" />
      <span class="text-xs text-slate-600 dark:text-slate-300">Pause</span>
    </div>
    <div class="flex flex-row items-center gap-2">
      <button class="bg-slate-200 dark:bg-slate-700 text-slate-800 dark:text-white rounded-md text-xs font-medium w-20" on:click="gc">Force GC</button>
      <button class="bg-blue-600 text-white rounded-md text-xs font-semibold w-16" on:click="quit">Quit</button>
    </div>
  </div>
</div>`

type state struct {
	HeapMB     string
	Goroutines int
	GCCount    uint32
	Uptime     string
	Paused     bool
	start      time.Time
}

func (s *state) refresh() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mb := float64(m.HeapAlloc) / (1024 * 1024)
	s.HeapMB = fmt.Sprintf("%.1f MB", mb)
	s.Goroutines = runtime.NumGoroutine()
	s.GCCount = m.NumGC
	s.Uptime = time.Since(s.start).Round(time.Second).String()
	return s.HeapMB
}

func main() {
	s := &state{start: time.Now()}
	initial := s.refresh()

	app := tailnative.New("Pulse", 310, 250).
		Menubar("sf:cpu.fill", initial).
		Vibrancy(true)

	app.On("togglePause", func(e tailnative.Event) {
		s.Paused = e.Checked
	})
	app.On("gc", func(tailnative.Event) {
		runtime.GC()
		app.SetMenubarTitle(s.refresh())
	})
	app.On("quit", func(tailnative.Event) {
		app.Quit()
	})

	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for range t.C {
			app.Dispatch(func() {
				if !s.Paused {
					app.SetMenubarTitle(s.refresh())
				}
			})
		}
	}()

	if err := app.Run(ui, s); err != nil {
		log.Fatal(err)
	}
}
