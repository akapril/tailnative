//go:build darwin && arm64

// Minimal WKWebView comparison binary displaying the same Hello card in HTML/CSS.
// Used solely by bench/compare.py for apples-to-apples memory and launch timing.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type id = objc.ID
type rect struct{ x, y, w, h float64 }

var sel = objc.RegisterName

func cls(name string) id                   { return id(objc.GetClass(name)) }
func send(o id, m string, args ...any) id  { return o.Send(sel(m), args...) }
func ns(s string) id                       { return send(cls("NSString"), "stringWithUTF8String:", s) }

const pageHTML = `<!doctype html><html><head><meta charset="utf-8"><style>
*{box-sizing:border-box;font-family:-apple-system,BlinkMacSystemFont,sans-serif}
body{margin:0;padding:20px;background:#0f172a;color:#f8fafc;display:flex;flex-direction:column;gap:14px}
.hdr{display:flex;align-items:center;justify-content:space-between}
h1{margin:0;font-size:18px}.sub{margin:2px 0 0;font-size:11px;color:#94a3b8}
.badge{padding:4px 10px;border-radius:99px;background:#022c22;color:#34d399;font-size:11px;font-weight:600}
.card{display:flex;gap:8px;padding:12px;background:#1e293b;border:1px solid #334155;border-radius:12px}
input{flex:1;padding:6px 10px;border-radius:6px;border:1px solid #475569;background:#0f172a;color:#fff}
button{padding:6px 14px;border-radius:6px;border:0;background:#2563eb;color:#fff;font-weight:600}
.foot{padding:8px 12px;background:#1e293b;border:1px solid #334155;border-radius:8px;font-size:13px;display:flex;justify-content:space-between}
</style></head><body>
<div class="hdr"><div><h1>WKWebView</h1><div class="sub">System WebKit baseline</div></div><span class="badge">WebView</span></div>
<div class="card"><input placeholder="Type your name..."/><button>Greet</button></div>
<div class="foot"><span>Press Greet or hit Enter</span><span style="color:#94a3b8;font-family:monospace">0 calls</span></div>
</body></html>`

func main() {
	runtime.LockOSThread()
	bench := flag.Bool("bench", false, "bench mode")
	flag.Parse()

	for _, name := range []string{"AppKit", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			panic(err)
		}
	}
	pool := send(cls("NSAutoreleasePool"), "new")
	app := send(cls("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", uintptr(1))
	send(app, "finishLaunching")

	win := send(send(cls("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		rect{0, 0, 480, 220}, uintptr(15), uintptr(2), false)
	send(win, "setTitle:", ns("WKWebView Baseline"))
	cfg := send(cls("WKWebViewConfiguration"), "new")
	wv := send(send(cls("WKWebView"), "alloc"), "initWithFrame:configuration:", rect{0, 0, 480, 220}, cfg)
	send(win, "setContentView:", wv)
	send(wv, "loadHTMLString:baseURL:", ns(pageHTML), id(0))
	send(win, "center")
	send(win, "orderFrontRegardless")
	send(win, "displayIfNeeded")
	send(pool, "drain")

	// Flush until the initial HTML load stops loading.
	for i := 0; i < 200; i++ {
		p := send(cls("NSAutoreleasePool"), "new")
		ev := send(app, "nextEventMatchingMask:untilDate:inMode:dequeue:",
			^uintptr(0), send(cls("NSDate"), "dateWithTimeIntervalSinceNow:", 0.01),
			ns("kCFRunLoopDefaultMode"), true)
		if ev != 0 {
			send(app, "sendEvent:", ev)
		}
		loading := objc.Send[bool](wv, sel("isLoading"))
		send(p, "drain")
		if i > 3 && !loading {
			break
		}
	}

	if *bench {
		fmt.Printf("READY pid=%d\n", os.Getpid())
		os.Stdout.Sync()
		done := make(chan struct{})
		go func() {
			sc := bufio.NewScanner(os.Stdin)
			for sc.Scan() {
				if strings.TrimSpace(sc.Text()) == "quit" {
					break
				}
			}
			close(done)
		}()
		for {
			select {
			case <-done:
				return
			default:
				p := send(cls("NSAutoreleasePool"), "new")
				ev := send(app, "nextEventMatchingMask:untilDate:inMode:dequeue:",
					^uintptr(0), send(cls("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05),
					ns("kCFRunLoopDefaultMode"), true)
				if ev != 0 {
					send(app, "sendEvent:", ev)
				}
				send(p, "drain")
			}
		}
	}
	send(app, "run")
}
