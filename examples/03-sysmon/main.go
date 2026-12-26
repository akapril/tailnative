package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"time"

	"github.com/akapril/tailnative"
)

const ui = `
<div class="flex flex-col gap-3 p-5 bg-slate-50 dark:bg-slate-950">
  <div class="flex flex-row items-center justify-between">
    <div class="flex flex-row items-center gap-3">
      <img src="sf:cpu.fill" class="w-6 h-6 text-violet-600 dark:text-violet-400" />
      <div class="flex flex-col">
        <h1 class="text-lg font-bold text-slate-900 dark:text-white">System Pulse</h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">{{.Arch}} · live native AppKit metrics</p>
      </div>
    </div>
    <span class="px-3 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400 text-xs font-semibold">{{if .Paused}}Paused{{else}}Live 1s{{end}}</span>
  </div>

  <div class="flex flex-row gap-3">
    <div class="flex flex-col gap-1 p-4 flex-1 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
      <span class="text-xs font-medium text-slate-500 dark:text-slate-400">Go Heap Alloc</span>
      <span class="text-2xl font-bold font-mono text-slate-900 dark:text-white">{{.HeapMB}}</span>
      <span class="text-xs text-emerald-600 dark:text-emerald-400">No WebKit · No JS VM</span>
    </div>
    <div class="flex flex-col gap-1 p-4 flex-1 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
      <span class="text-xs font-medium text-slate-500 dark:text-slate-400">Goroutines</span>
      <span class="text-2xl font-bold font-mono text-slate-900 dark:text-white">{{.Goroutines}}</span>
      <span class="text-xs text-blue-600 dark:text-blue-400">Uptime {{.Uptime}}</span>
    </div>
  </div>

  <div class="flex flex-col gap-3 p-4 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
    <div class="flex flex-col gap-1">
      <div class="flex flex-row justify-between"><span class="text-xs font-medium text-slate-600 dark:text-slate-300">CPU Activity</span><span class="text-xs font-mono text-slate-500 dark:text-slate-400">{{.CPUPctLabel}}</span></div>
      <progress class="h-2 bg-slate-200 dark:bg-slate-800 text-violet-600 dark:text-violet-400" progress="{{.CPUPct}}" />
    </div>
    <div class="flex flex-col gap-1">
      <div class="flex flex-row justify-between"><span class="text-xs font-medium text-slate-600 dark:text-slate-300">Heap / Sys Ratio</span><span class="text-xs font-mono text-slate-500 dark:text-slate-400">{{.MemPctLabel}}</span></div>
      <progress class="h-2 bg-slate-200 dark:bg-slate-800 text-sky-500 dark:text-sky-400" progress="{{.MemPct}}" />
    </div>
    <div class="flex flex-col gap-1">
      <div class="flex flex-row justify-between"><span class="text-xs font-medium text-slate-600 dark:text-slate-300">GC Cycles</span><span class="text-xs font-mono text-slate-500 dark:text-slate-400">{{.GCCount}}</span></div>
      <progress class="h-2 bg-slate-200 dark:bg-slate-800 text-emerald-500 dark:text-emerald-400" progress="{{.GCPct}}" />
    </div>
  </div>

  <div class="flex flex-row items-center justify-between px-3 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl">
    <div class="flex flex-row items-center gap-2">
      <toggle checked="{{.Paused}}" on:toggle="togglePause" />
      <span class="text-xs font-medium text-slate-600 dark:text-slate-300">Pause live sampling</span>
    </div>
    <button class="text-xs" on:click="gc">Force GC</button>
  </div>
</div>`

type state struct {
	Arch        string
	HeapMB      string
	Goroutines  int
	Uptime      string
	CPUPct      float64
	CPUPctLabel string
	MemPct      float64
	MemPctLabel string
	GCCount     string
	GCPct       float64
	Paused      bool
	start       time.Time
	tick        int
}

func (s *state) refresh() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	heapMB := float64(m.HeapAlloc) / (1024 * 1024)
	sysMB := max(1, float64(m.Sys)/(1024*1024))
	s.tick++
	s.HeapMB = fmt.Sprintf("%.2f MB", heapMB)
	s.Goroutines = runtime.NumGoroutine()
	d := time.Since(s.start).Round(time.Second)
	s.Uptime = d.String()
	// Show smooth synthetic activity wave alongside real Go runtime metrics.
	s.CPUPct = 18 + 14*math.Sin(float64(s.tick)*0.55) + 6*math.Cos(float64(s.tick)*1.1)
	s.CPUPctLabel = fmt.Sprintf("%.1f%%", s.CPUPct)
	s.MemPct = min(100, (heapMB/sysMB)*100)
	s.MemPctLabel = fmt.Sprintf("%.1f%% (%.1f/%.1f MB)", s.MemPct, heapMB, sysMB)
	s.GCCount = fmt.Sprintf("%d runs", m.NumGC)
	s.GCPct = float64((m.NumGC % 20) * 5)
}

func main() {
	s := &state{
		Arch:  runtime.GOOS + "/" + runtime.GOARCH,
		start: time.Now(),
	}
	s.refresh()

	app := tailnative.New("System Pulse — TailNative", 520, 390)
	app.On("togglePause", func(e tailnative.Event) {
		s.Paused = e.Checked
	})
	app.On("gc", func(tailnative.Event) {
		runtime.GC()
		s.refresh()
	})

	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for range t.C {
			app.Dispatch(func() {
				if !s.Paused {
					s.refresh()
				}
			})
		}
	}()

	if err := app.Run(ui, s); err != nil {
		log.Fatal(err)
	}
}
