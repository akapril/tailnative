package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"github.com/akapril/tailnative"
)

//go:embed ui.html
var ui string

type state struct {
	Name      string
	Greeting  string
	SizeLabel string
	Count     int
}

func exeSizeLabel() string {
	// On mobile the executable belongs to the host, not the app package.
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		return "native"
	}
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
