# macOS benchmarks

For the latest recorded Hello and Gallery measurements, see [startup and idle memory](../docs/release-check.md#startup-and-idle-memory). The table below is an earlier snapshot of five apps on an Apple M4 running macOS 15.8.3. Only Hello and the WKWebView baseline display the same card.

## Recorded results

| App | Binary (MB) | Warm P50 (ms) | Warm P95 (ms) | Footprint (MiB) | RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Hello | 2.66 | 119.89 | 128.11 | 17.00 | 58.27 |
| ImageKit | 2.92 | 120.79 | 141.15 | 19.00 | 66.01 |
| System Pulse | 2.68 | 122.09 | 130.61 | 19.38 | 57.07 |
| Menubar | 2.68 | 114.66 | 174.90 | 17.12 | 52.73 |
| WKWebView baseline | 2.18 | 240.55 | 289.44 | 55.54 | 103.38 |

[Raw results](results.json) · [WKWebView source](wkwebview_baseline/main.go)

## Run the comparison

Run these commands from the repository root in a macOS graphical session on Apple silicon. The script opens and closes each app repeatedly. It prints JSON to the terminal and leaves the recorded results unchanged.

```sh
export GOWORK=off CGO_ENABLED=0
out=$(mktemp -d)
go build -trimpath -ldflags="-s -w" -o "$out/hello" ./examples/01-hello
go build -trimpath -ldflags="-s -w" -o "$out/imagekit" ./examples/02-imagekit
go build -trimpath -ldflags="-s -w" -o "$out/sysmon" ./examples/03-sysmon
go build -trimpath -ldflags="-s -w" -o "$out/menubar" ./examples/04-menubar
go build -trimpath -ldflags="-s -w" -o "$out/wkwebview_baseline" ./bench/wkwebview_baseline
python3 -B bench/compare.py "$out/hello" "$out/imagekit" "$out/sysmon" "$out/menubar" "$out/wkwebview_baseline"
```

## Reading the numbers

[compare.py](compare.py) measures the time from process launch until the app prints `READY`. It records the first launch separately, then calculates the median and 95th percentile over 20 warm launches.

For memory, the script waits three seconds after startup and averages eight samples. It sums the host process and any WebKit helpers discovered through `launchctl`. The historical baseline had four helpers. The native examples had none.

`phys_footprint` measures the memory macOS attributes to each process. RSS includes resident shared pages, so the two columns describe different things.
