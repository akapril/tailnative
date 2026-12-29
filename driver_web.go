//go:build tailnative_web

package tailnative

import (
	"context"
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type webDriver struct{}

func newPlatformDriver() platformDriver { return webDriver{} }

type webHost struct {
	host hostController
	cfg  windowConfig
	dark bool

	// Serialize UI work separately from client notifications. Handlers may
	// synchronously call SetTitle or Resize, both of which take mu.
	ui        sync.Mutex
	mu        sync.Mutex
	menuFuncs []func()
	clients   map[chan struct{}]struct{}
	wakeCh    chan struct{}
	quitCh    chan struct{}
	quitOnce  sync.Once
}

func newWebHost(host hostController) *webHost {
	cfg := host.windowConfig()
	wh := &webHost{
		host:    host,
		cfg:     cfg,
		dark:    cfg.darkMode == "dark",
		clients: map[chan struct{}]struct{}{},
		wakeCh:  make(chan struct{}, 1),
		quitCh:  make(chan struct{}),
	}
	for _, m := range cfg.menus {
		for _, item := range m.Items {
			if item.Title != "" {
				wh.menuFuncs = append(wh.menuFuncs, item.OnClick)
			}
		}
	}
	return wh
}

func (webDriver) run(host hostController) error {
	wh := newWebHost(host)
	defer wh.quit()
	host.attachCallbacks(hostCallbacks{
		wake: wh.wake,
		pick: func(title string, dir bool) string { return "" },
		save: func(title, defaultName string) string { return "" },
		mbTitle: func(title string) {
			wh.mu.Lock()
			wh.cfg.mbTitle = title
			wh.mu.Unlock()
		},
		winTitle: func(title string) {
			wh.mu.Lock()
			wh.cfg.title = title
			wh.mu.Unlock()
			wh.broadcast()
		},
		resize: func(w, h float64) {
			wh.mu.Lock()
			wh.cfg.width = w
			wh.cfg.height = h
			wh.mu.Unlock()
			wh.broadcast()
		},
		quit: wh.quit,
	})

	addr := os.Getenv("TAILNATIVE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("tailnative web listen %s: %w", addr, err)
	}
	defer ln.Close()

	srv := &http.Server{Handler: wh.handler()}

	stopWatch := make(chan struct{})
	defer close(stopWatch)
	if wp := host.watchFilePath(); wp != "" && !wh.cfg.bench && wh.cfg.shotPath == "" {
		go watchFile(wp, defaultWatchInterval, stopWatch, host.queueReload)
	}

	go func() {
		for {
			select {
			case <-wh.quitCh:
				return
			case <-wh.wakeCh:
				if wh.processPending() {
					wh.broadcast()
				}
			}
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			wh.quit()
		case <-wh.quitCh:
		}
	}()

	url := "http://" + ln.Addr().String()
	if wh.cfg.bench {
		fmt.Printf("READY pid=%d url=%s\n", os.Getpid(), url)
	} else {
		fmt.Fprintf(os.Stderr, "[tailnative-web] %s\n", url)
	}
	os.Stdout.Sync()

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-wh.quitCh:
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}

func (wh *webHost) wake() {
	select {
	case wh.wakeCh <- struct{}{}:
	default:
	}
}

func (wh *webHost) quit() {
	wh.quitOnce.Do(func() { close(wh.quitCh) })
}

func (wh *webHost) broadcast() {
	wh.mu.Lock()
	for ch := range wh.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	wh.mu.Unlock()
}

func (wh *webHost) processPending() bool {
	wh.ui.Lock()
	defer wh.ui.Unlock()
	dirty := wh.host.drainQueue()
	if nextTpl, ok := wh.host.takePendingTpl(); ok {
		wp := wh.host.watchFilePath()
		if _, err := wh.host.tryReloadTemplate(nextTpl, wh.dark); err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative-web] reload error (%s): %v\n", wp, err)
			return dirty
		}
		fmt.Fprintf(os.Stderr, "[tailnative-web] reloaded %s\n", wp)
		return true
	}
	return dirty
}

func (wh *webHost) config() windowConfig {
	wh.mu.Lock()
	defer wh.mu.Unlock()
	return wh.cfg
}

func (wh *webHost) renderFragment(dark bool) (string, error) {
	wh.ui.Lock()
	defer wh.ui.Unlock()
	return wh.renderLocked(dark)
}

func (wh *webHost) renderLocked(dark bool) (string, error) {
	wh.dark = dark
	root, err := wh.host.renderTree(dark)
	if err != nil {
		return "", err
	}
	if root == nil {
		return "", nil
	}
	cfg := wh.config()
	Layout(root, cfg.width, cfg.height)
	var b strings.Builder
	counter := 0
	renderNodeHTML(&b, root, &counter)
	return b.String(), nil
}

func (wh *webHost) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", wh.handleIndex)
	mux.HandleFunc("/_tn/fragment", wh.handleFragment)
	mux.HandleFunc("/_tn/event", wh.handleEvent)
	mux.HandleFunc("/_tn/key", wh.handleKey)
	mux.HandleFunc("/_tn/menu", wh.handleMenu)
	mux.HandleFunc("/_tn/events", wh.handleSSE)
	return mux
}

func (wh *webHost) requestDark(r *http.Request) bool {
	switch wh.cfg.darkMode {
	case "dark":
		return true
	case "light":
		return false
	default:
		return r.URL.Query().Get("dark") == "1" || r.FormValue("dark") == "1"
	}
}

func (wh *webHost) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	frag, err := wh.renderFragment(wh.requestDark(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var menuHTML strings.Builder
	if len(wh.cfg.menus) > 0 {
		menuHTML.WriteString(`<nav class="tn-menubar">`)
		idx := 0
		for _, m := range wh.cfg.menus {
			menuHTML.WriteString(`<span class="tn-menu-group"><strong>`)
			menuHTML.WriteString(html.EscapeString(m.Title))
			menuHTML.WriteString(`</strong>`)
			for _, item := range m.Items {
				if item.Title == "" {
					continue
				}
				fmt.Fprintf(&menuHTML, `<button type="button" data-tn-menu="%d">%s`, idx, html.EscapeString(item.Title))
				if item.Shortcut != "" {
					fmt.Fprintf(&menuHTML, ` <kbd>⌘%s</kbd>`, html.EscapeString(strings.ToUpper(item.Shortcut)))
				}
				menuHTML.WriteString(`</button>`)
				idx++
			}
			menuHTML.WriteString(`</span>`)
		}
		menuHTML.WriteString(`</nav>`)
	}
	cfg := wh.config()
	fmt.Fprintf(w, webPageTemplate,
		html.EscapeString(cfg.title),
		int(cfg.width),
		int(cfg.height),
		menuHTML.String(),
		frag,
		wh.cfg.darkMode,
	)
}

func (wh *webHost) handleFragment(w http.ResponseWriter, r *http.Request) {
	frag, err := wh.renderFragment(wh.requestDark(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(frag))
}

func (wh *webHost) handleEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	ev := Event{
		Name:    r.FormValue("name"),
		Value:   r.FormValue("value"),
		Checked: r.FormValue("checked") == "true" || r.FormValue("checked") == "1",
	}
	wh.respond(w, r, func() bool { return wh.host.emitEvent(ev.Name, ev) })
}

func (wh *webHost) handleKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	key := r.FormValue("key")
	wh.respond(w, r, func() bool { return wh.host.hasKeyHandlers() && wh.host.emitKey(key) })
}

func (wh *webHost) handleMenu(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	idx, err := strconv.Atoi(r.FormValue("index"))
	if err != nil || idx < 0 || idx >= len(wh.menuFuncs) || wh.menuFuncs[idx] == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	wh.respond(w, r, func() bool { wh.menuFuncs[idx](); return true })
}

// Keep an action and its resulting frame together. Release the UI lock before
// notifying other clients or waiting on a network write.
func (wh *webHost) apply(dark bool, action func() bool) (string, bool, error) {
	wh.ui.Lock()
	defer wh.ui.Unlock()
	if !action() {
		return "", false, nil
	}
	frag, err := wh.renderLocked(dark)
	return frag, true, err
}

func (wh *webHost) respond(w http.ResponseWriter, r *http.Request, action func() bool) {
	frag, handled, err := wh.apply(wh.requestDark(r), action)
	if !handled {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	wh.broadcast()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(frag))
}

func (wh *webHost) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := make(chan struct{}, 4)
	wh.mu.Lock()
	wh.clients[ch] = struct{}{}
	wh.mu.Unlock()
	defer func() {
		wh.mu.Lock()
		delete(wh.clients, ch)
		wh.mu.Unlock()
	}()
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-wh.quitCh:
			return
		case <-ch:
			_, _ = fmt.Fprint(w, "data: refresh\n\n")
			flusher.Flush()
		}
	}
}

func cssColor(c Color) string {
	r := int(c.R*255 + 0.5)
	g := int(c.G*255 + 0.5)
	b := int(c.B*255 + 0.5)
	if c.A >= 0.999 {
		return fmt.Sprintf("rgb(%d,%d,%d)", r, g, b)
	}
	return fmt.Sprintf("rgba(%d,%d,%d,%.3f)", r, g, b, c.A)
}

func nodeInlineStyle(s Style, isRoot bool) string {
	var parts []string
	parts = append(parts, "box-sizing:border-box")
	if s.Hidden {
		parts = append(parts, "display:none")
	} else if s.IsGrid && s.GridCols > 0 {
		parts = append(parts, fmt.Sprintf("display:grid;grid-template-columns:repeat(%d,minmax(0,1fr))", s.GridCols))
	} else {
		dir := "column"
		if s.FlexDir == "row" {
			dir = "row"
		}
		parts = append(parts, "display:flex;flex-direction:"+dir)
		if s.FlexWrap {
			parts = append(parts, "flex-wrap:wrap")
		}
	}
	if s.FlexGrow > 0 {
		parts = append(parts, fmt.Sprintf("flex:%g 1 0%%", s.FlexGrow))
	}
	if s.Gap > 0 {
		parts = append(parts, fmt.Sprintf("gap:%gpx", s.Gap))
	}
	if s.PadTop > 0 || s.PadRight > 0 || s.PadBottom > 0 || s.PadLeft > 0 {
		parts = append(parts, fmt.Sprintf("padding:%gpx %gpx %gpx %gpx", s.PadTop, s.PadRight, s.PadBottom, s.PadLeft))
	}
	if s.HasWidth {
		parts = append(parts, fmt.Sprintf("width:%gpx", s.Width))
	} else if s.FullWidth || isRoot {
		parts = append(parts, "width:100%")
	}
	if s.HasHeight {
		parts = append(parts, fmt.Sprintf("height:%gpx", s.Height))
	} else if s.FullHeight || isRoot {
		parts = append(parts, "min-height:100%")
	}
	if s.MinWidth > 0 {
		parts = append(parts, fmt.Sprintf("min-width:%gpx", s.MinWidth))
	}
	if s.MinHeight > 0 {
		parts = append(parts, fmt.Sprintf("min-height:%gpx", s.MinHeight))
	}
	if s.MaxWidth > 0 {
		parts = append(parts, fmt.Sprintf("max-width:%gpx", s.MaxWidth))
	}
	if s.ItemsCenter {
		parts = append(parts, "align-items:center")
	} else if s.ItemsEnd {
		parts = append(parts, "align-items:flex-end")
	}
	if s.JustifyBetween {
		parts = append(parts, "justify-content:space-between")
	} else if s.JustifyCenter {
		parts = append(parts, "justify-content:center")
	} else if s.JustifyEnd {
		parts = append(parts, "justify-content:flex-end")
	}
	if s.ScrollY {
		parts = append(parts, "overflow-y:auto;min-height:0")
	}
	if s.Bg.Set {
		parts = append(parts, "background:"+cssColor(s.Bg))
	}
	if s.BorderWidth > 0 {
		bc := s.BorderColor
		if !bc.Set {
			bc = Color{0.886, 0.910, 0.941, 1, true}
		}
		parts = append(parts, fmt.Sprintf("border:%gpx solid %s", s.BorderWidth, cssColor(bc)))
	}
	if s.Radius > 0 {
		parts = append(parts, fmt.Sprintf("border-radius:%gpx", s.Radius))
	}
	if s.Shadow == 1 {
		parts = append(parts, "box-shadow:0 1px 3px rgba(0,0,0,.08)")
	} else if s.Shadow >= 2 {
		parts = append(parts, "box-shadow:0 4px 12px rgba(0,0,0,.14)")
	}
	if s.TextColor.Set {
		parts = append(parts, "color:"+cssColor(s.TextColor))
	}
	if s.FontSize > 0 {
		parts = append(parts, fmt.Sprintf("font-size:%gpx", s.FontSize))
	}
	if s.FontWeight >= 500 {
		parts = append(parts, fmt.Sprintf("font-weight:%d", s.FontWeight))
	}
	if s.Mono {
		parts = append(parts, "font-family:ui-monospace,SFMono-Regular,Menlo,monospace")
	}
	switch s.Align {
	case 1:
		parts = append(parts, "text-align:center")
	case 2:
		parts = append(parts, "text-align:right")
	}
	if s.Truncate {
		parts = append(parts, "overflow:hidden;text-overflow:ellipsis;white-space:nowrap")
	} else if s.WrapText {
		parts = append(parts, "white-space:pre-wrap;overflow-wrap:anywhere")
	}
	if s.HasOpacity {
		parts = append(parts, fmt.Sprintf("opacity:%g", s.Opacity))
	}
	return strings.Join(parts, ";")
}

func renderNodeHTML(b *strings.Builder, n *Node, counter *int) {
	if n == nil || n.Style.Hidden {
		return
	}
	isRoot := *counter == 0
	*counter++
	tid := fmt.Sprintf("tn-%d", *counter)
	style := html.EscapeString(nodeInlineStyle(n.Style, isRoot))

	eventAttr := func(evName string) string {
		if n.Events == nil {
			return ""
		}
		if h := n.Events[evName]; h != "" {
			return fmt.Sprintf(` data-tn-%s="%s"`, evName, html.EscapeString(h))
		}
		return ""
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		fmt.Fprintf(b, `<%s data-tn-id="%s" style="%s;margin:0">%s</%s>`, n.Tag, tid, style, html.EscapeString(n.Text), n.Tag)
	case "button":
		dis := ""
		if n.Disabled {
			dis = " disabled"
		}
		val := ""
		if n.Value != "" {
			val = fmt.Sprintf(` value="%s"`, html.EscapeString(n.Value))
		}
		fmt.Fprintf(b, `<button type="button" data-tn-id="%s"%s%s%s style="%s;align-items:center;justify-content:center;cursor:pointer">%s</button>`,
			tid, val, dis, eventAttr("click"), style, html.EscapeString(n.Text))
	case "input":
		typ := "text"
		if n.Type == "password" {
			typ = "password"
		}
		dis := ""
		if n.Disabled {
			dis = " disabled"
		}
		fmt.Fprintf(b, `<input type="%s" data-tn-id="%s" value="%s" placeholder="%s"%s%s%s style="%s;padding:6px 10px" />`,
			typ, tid, html.EscapeString(n.Value), html.EscapeString(n.Placeholder), dis, eventAttr("change"), eventAttr("submit"), style)
	case "textarea":
		dis := ""
		if n.Disabled {
			dis = " disabled"
		}
		fmt.Fprintf(b, `<textarea data-tn-id="%s" placeholder="%s"%s%s style="%s;padding:8px 10px;resize:vertical">%s</textarea>`,
			tid, html.EscapeString(n.Placeholder), dis, eventAttr("change"), style, html.EscapeString(n.Value))
	case "checkbox", "toggle":
		chk := ""
		if n.Checked {
			chk = " checked"
		}
		dis := ""
		if n.Disabled {
			dis = " disabled"
		}
		ev := eventAttr("toggle")
		if ev == "" {
			ev = eventAttr("change")
		}
		fmt.Fprintf(b, `<label data-tn-id="%s" style="%s;flex-direction:row;align-items:center;gap:6px;cursor:pointer"><input type="checkbox"%s%s%s />%s</label>`,
			tid, style, chk, dis, ev, html.EscapeString(n.Text))
	case "select":
		fmt.Fprintf(b, `<select data-tn-id="%s"%s style="%s;padding:4px 8px">`, tid, eventAttr("change"), style)
		for _, opt := range splitSelectOptions(n.Options) {
			sel := ""
			if opt == n.Value {
				sel = " selected"
			}
			fmt.Fprintf(b, `<option value="%s"%s>%s</option>`, html.EscapeString(opt), sel, html.EscapeString(opt))
		}
		b.WriteString(`</select>`)
	case "progress":
		maxVal := n.Max
		if maxVal <= 0 {
			maxVal = 1
		}
		fmt.Fprintf(b, `<progress data-tn-id="%s" value="%g" max="%g" style="%s"></progress>`, tid, n.Progress, maxVal, style)
	case "canvas":
		webCanvas(b, tid, style, n.Value)
	case "img":
		if strings.HasPrefix(n.Src, "sf:") {
			fmt.Fprintf(b, `<span data-tn-id="%s" title="%s" style="%s;align-items:center;justify-content:center;font-size:11px;opacity:.75">●</span>`,
				tid, html.EscapeString(n.Src), style)
		} else {
			fmt.Fprintf(b, `<img data-tn-id="%s" src="%s" style="%s;object-fit:contain" />`, tid, html.EscapeString(n.Src), style)
		}
	default:
		fmt.Fprintf(b, `<div data-tn-id="%s" style="%s">`, tid, style)
		for _, c := range n.Children {
			renderNodeHTML(b, c, counter)
		}
		b.WriteString(`</div>`)
	}
}

const webPageTemplate = `<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>%s</title>
<style>
*{box-sizing:border-box}
html,body{margin:0;padding:0;height:100%%;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
body{display:flex;flex-direction:column;align-items:center;justify-content:center;background:#e2e8f0}
@media (prefers-color-scheme:dark){body{background:#020617;color:#f1f5f9}}
.tn-shell{width:min(100vw,%dpx);height:min(100vh,%dpx);display:flex;flex-direction:column;overflow:hidden;border-radius:10px;box-shadow:0 12px 32px rgba(0,0,0,.18)}
.tn-menubar{display:flex;gap:12px;align-items:center;padding:4px 10px;font-size:12px;background:#f8fafc;border-bottom:1px solid #cbd5e1}
.tn-menubar button{border:0;background:transparent;cursor:pointer;padding:2px 6px;border-radius:4px;font-size:12px}
.tn-menubar button:hover{background:#e2e8f0}
.tn-menubar kbd{font-size:10px;opacity:.65}
.tn-menu-group{display:flex;gap:6px;align-items:center}
#tn-root{flex:1;min-height:0;overflow:auto}
button:not(.tn-menubar button){border:0}
input,textarea,select{border:1px solid #cbd5e1;border-radius:6px;font:inherit}
</style>
</head>
<body>
<div class="tn-shell">
%s
<div id="tn-root">%s</div>
</div>
<script>
(() => {
  const mode = %q;
  const root = document.getElementById('tn-root');
  const darkParam = () => mode === 'dark' ? '1' : mode === 'light' ? '0' : (matchMedia('(prefers-color-scheme:dark)').matches ? '1' : '0');
  const apply = (html) => {
    const ae = document.activeElement;
    const id = ae && ae.getAttribute('data-tn-id');
    const ss = ae && typeof ae.selectionStart === 'number' ? ae.selectionStart : null;
    const se = ae && typeof ae.selectionEnd === 'number' ? ae.selectionEnd : null;
    root.innerHTML = html;
    if (id) {
      const next = root.querySelector('[data-tn-id="'+id+'"]');
      if (next) { next.focus(); if (ss !== null && next.setSelectionRange) next.setSelectionRange(ss, se); }
    }
  };
  const post = async (url, data) => {
    data.dark = darkParam();
    const res = await fetch(url, { method:'POST', headers:{'Content-Type':'application/x-www-form-urlencoded'}, body:new URLSearchParams(data) });
    if (res.status === 200) apply(await res.text());
  };
  const refresh = async () => {
    const res = await fetch('/_tn/fragment?dark=' + darkParam());
    if (res.ok) apply(await res.text());
  };
  root.addEventListener('click', (e) => {
    const el = e.target.closest('[data-tn-click]');
    if (el) post('/_tn/event', { name: el.getAttribute('data-tn-click'), value: el.value || '' });
  });
  root.addEventListener('change', (e) => {
    const t = e.target;
    const ev = t.getAttribute('data-tn-toggle') || t.getAttribute('data-tn-change');
    if (ev) post('/_tn/event', { name: ev, value: t.value || '', checked: String(!!t.checked) });
  });
  root.addEventListener('input', (e) => {
    const t = e.target;
    const ev = t.getAttribute('data-tn-change');
    if (ev && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA') && t.type !== 'checkbox') {
      post('/_tn/event', { name: ev, value: t.value || '' });
    }
  });
  root.addEventListener('keydown', (e) => {
    const t = e.target;
    const editing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT');
    if (e.key === 'Enter' && t && t.getAttribute('data-tn-submit')) {
      e.preventDefault();
      post('/_tn/event', { name: t.getAttribute('data-tn-submit'), value: t.value || '' });
      return;
    }
    if (!editing) {
      const k = e.key === ' ' ? 'space' : e.key.toLowerCase();
      post('/_tn/key', { key: k });
    }
  });
  document.addEventListener('click', (e) => {
    const m = e.target.closest('[data-tn-menu]');
    if (m) post('/_tn/menu', { index: m.getAttribute('data-tn-menu') });
  });
  const es = new EventSource('/_tn/events');
  es.onmessage = () => refresh();
  if (mode === 'auto') matchMedia('(prefers-color-scheme:dark)').addEventListener('change', refresh);
})();
</script>
</body>
</html>
`
