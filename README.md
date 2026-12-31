# TailNative

[![CI](https://github.com/akapril/tailnative/actions/workflows/ci.yml/badge.svg)](https://github.com/akapril/tailnative/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

TailNative is a Go framework for building native apps on macOS, Windows, Linux, Android and iOS.

Describe the layout with a small set of HTML tags and Tailwind-style classes. Go handles events and state changes. TailNative updates native controls in place, without a WebView or JavaScript runtime.

## Quick start

Use Go 1.25 or later on macOS (Apple silicon), Windows or Linux. Linux requires GTK 3 and a graphical session. You can build desktop apps with `CGO_ENABLED=0`.

```sh
git clone https://github.com/akapril/tailnative.git
cd tailnative
go run ./examples/15-gallery
```

[Gallery](examples/15-gallery/) lets you try all 38 components on `main` and copy their templates. For a smaller example, run `go run ./examples/01-hello` and compare its [template](examples/01-hello/ui.html) with the [Go handlers](examples/01-hello/main.go). [Build the same Go main for Android and iOS](docs/mobile.md#one-go-main-on-five-platforms) with the bundled native hosts.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/gallery-dark.png">
  <img src="docs/screenshots/gallery.png" width="720" alt="TailNative Gallery with a component browser and an interactive chart">
</picture>

## A counter in Go

Install the latest release with `go get github.com/akapril/tailnative` in a Go module. Save this as `main.go` and run `go run .`.

```go
package main

import (
	"log"

	"github.com/akapril/tailnative"
)

func main() {
	var state struct{ Count int }
	app := tailnative.New("Counter", 300, 120)
	app.On("increment", func(tailnative.Event) { state.Count++ })

	const ui = `<div class="p-4 gap-2">
		<span class="text-lg font-bold">{{.Count}}</span>
		<button class="h-10 rounded-lg bg-blue-600 text-white" on:click="increment">Add one</button>
	</div>`
	if err := app.Run(ui, &state); err != nil {
		log.Fatal(err)
	}
}
```

## Documentation

- [Examples](examples/) · [Components](docs/components.md) · [API and platform support](docs/api.md)
- [Android and iOS](docs/mobile.md) · [Shared actions and headless tests](docs/actions.md)
- [Build and test](AGENTS.md#5-local-verification-commands) · [Benchmarks](bench/) · [Verification results](docs/release-check.md)
- [Roadmap](docs/roadmap.md) · [Changelog](CHANGELOG.md)
