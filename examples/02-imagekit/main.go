package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/akapril/tailnative"
)

const ui = `
<div class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900">
  <div class="flex flex-row items-center gap-3 p-4 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl shadow-sm">
    <img src="sf:photo.stack.fill" class="w-7 h-7 text-blue-600 dark:text-blue-400" />
    <div class="flex flex-col flex-1">
      <h1 class="text-lg font-bold text-slate-900 dark:text-white">ImageKit</h1>
      <p class="text-xs text-slate-500 dark:text-slate-400">Batch PNG resizer · Native AppKit · Zero WebView</p>
    </div>
    <span class="px-3 py-1 rounded-full {{if .Running}}bg-amber-50 dark:bg-amber-950 text-amber-700 dark:text-amber-400{{else}}bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-400{{end}} text-xs font-semibold">{{.Badge}}</span>
  </div>

  <div class="flex flex-row items-center gap-2 p-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl">
    <button class="w-28 text-sm" on:click="pickIn">Input Folder</button>
    <span class="flex-1 text-xs font-mono text-slate-600 dark:text-slate-300 truncate">{{.InputLabel}}</span>
    <span class="text-xs text-slate-500 dark:text-slate-400">Max W:</span>
    <select class="w-24 text-sm" options="640|800|1024|1280" value="{{.MaxWidthStr}}" on:change="setWidth" />
    <button class="bg-blue-600 text-white rounded-md font-semibold text-sm w-28" on:click="resize" {{if not .CanRun}}disabled="true"{{end}}>{{.RunLabel}}</button>
  </div>

  <div class="flex flex-col gap-1 px-1">
    <div class="flex flex-row justify-between items-center">
      <span class="text-xs font-medium text-slate-600 dark:text-slate-300">{{.Summary}}</span>
      <span class="text-xs font-mono text-slate-500 dark:text-slate-400">{{.PctLabel}}</span>
    </div>
    <progress class="h-2 bg-slate-200 dark:bg-slate-700 text-blue-600 dark:text-blue-400" progress="{{.Pct}}" />
  </div>

  <div class="flex flex-col gap-2 p-2 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl flex-1 overflow-y-auto">
    {{range .Items}}
    <div class="flex flex-row items-center justify-between px-3 py-2 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-lg">
      <div class="flex flex-row items-center gap-2 flex-1">
        <img src="sf:photo" class="w-4 h-4 text-slate-400" />
        <span class="text-sm font-medium text-slate-800 dark:text-slate-100 truncate">{{.Name}}</span>
      </div>
      <span class="text-xs font-mono text-slate-500 dark:text-slate-400">{{.Dim}}</span>
    </div>
    {{end}}
  </div>
</div>`

type item struct {
	Path string
	Name string
	Dim  string
}

type state struct {
	InputDir    string
	InputLabel  string
	MaxWidth    int
	MaxWidthStr string
	Items       []item
	Running     bool
	Done        int
	Badge       string
	Summary     string
	Pct         float64
	PctLabel    string
	RunLabel    string
	CanRun      bool
}

func sampleItems() []item {
	return []item{
		{Name: "01_hero_banner.png", Dim: "2400×1600 → 800×533"},
		{Name: "02_product_card.png", Dim: "1920×1080 → 800×450"},
		{Name: "03_dashboard_ui.png", Dim: "2880×1800 → 800×500"},
		{Name: "04_mobile_frame.png", Dim: "1170×2532 → 800×1731"},
		{Name: "05_thumbnail.png", Dim: "640×480 → keep"},
		{Name: "06_avatar_hq.png", Dim: "1200×1200 → 800×800"},
		{Name: "07_chart_export.png", Dim: "2000×1000 → 800×400"},
		{Name: "08_doc_preview.png", Dim: "1600×2200 → 800×1100"},
		{Name: "09_icon_sheet.png", Dim: "512×512 → keep"},
		{Name: "10_wallpaper_4k.png", Dim: "3840×2160 → 800×450"},
	}
}

func outputSize(w, h, limit int) (int, int) {
	if w <= limit {
		return w, h
	}
	nh := (h*limit + w/2) / w
	if nh < 1 {
		nh = 1
	}
	return limit, nh
}

func scanFolder(dir string, maxW int) []item {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []item
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil {
			continue
		}
		dw, dh := outputSize(cfg.Width, cfg.Height, maxW)
		dim := fmt.Sprintf("%d×%d → keep", cfg.Width, cfg.Height)
		if dw != cfg.Width {
			dim = fmt.Sprintf("%d×%d → %d×%d", cfg.Width, cfg.Height, dw, dh)
		}
		out = append(out, item{Path: p, Name: e.Name(), Dim: dim})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func resizeOne(srcPath, dstPath string, maxW int) error {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	dw, dh := outputSize(cfg.Width, cfg.Height, maxW)
	if dw == cfg.Width {
		return os.WriteFile(dstPath, raw, 0o644)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	src, ok := im.(image.RGBA64Image)
	if !ok {
		return fmt.Errorf("unsupported PNG format")
	}
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	area := uint64(sw * sh)
	for y := 0; y < dh; y++ {
		y0, y1 := y*sh, (y+1)*sh
		for x := 0; x < dw; x++ {
			x0, x1 := x*sw, (x+1)*sw
			var r, g, b, a uint64
			for sy := y0 / dh; sy*dh < y1; sy++ {
				wy := min(y1, (sy+1)*dh) - max(y0, sy*dh)
				for sx := x0 / dw; sx*dw < x1; sx++ {
					wx := min(x1, (sx+1)*dw) - max(x0, sx*dw)
					wt := uint64(wx * wy)
					p := src.RGBA64At(sx, sy)
					r += uint64(p.R) * wt
					g += uint64(p.G) * wt
					b += uint64(p.B) * wt
					a += uint64(p.A) * wt
				}
			}
			if a != 0 {
				dst.SetNRGBA(x, y, color.NRGBA{
					R: uint8((r*255 + a/2) / a),
					G: uint8((g*255 + a/2) / a),
					B: uint8((b*255 + a/2) / a),
					A: uint8((a + area*128) / (area * 257)),
				})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return err
	}
	return os.WriteFile(dstPath, buf.Bytes(), 0o644)
}

func main() {
	s := &state{
		InputLabel:  "Demo preview · choose a folder to export",
		MaxWidth:    800,
		MaxWidthStr: "800",
		Items:       sampleItems(),
		Badge:       "Ready",
		Summary:     "10 images queued (demo preview)",
		Pct:         0,
		PctLabel:    "0 / 10",
		RunLabel:    "Resize PNGs",
		CanRun:      true,
	}

	app := tailnative.New("ImageKit — TailNative", 660, 500)
	app.On("pickIn", func(tailnative.Event) {
		dir := app.PickFolder("Select PNG folder")
		if dir == "" {
			return
		}
		items := scanFolder(dir, s.MaxWidth)
		s.InputDir = dir
		s.InputLabel = filepath.Base(dir)
		s.Items = items
		s.Done = 0
		s.Pct = 0
		s.Badge = "Ready"
		s.Summary = fmt.Sprintf("%d PNG files found", len(items))
		s.PctLabel = fmt.Sprintf("0 / %d", len(items))
	})
	app.On("setWidth", func(e tailnative.Event) {
		w, err := strconv.Atoi(strings.TrimSpace(e.Value))
		if err != nil || w <= 0 {
			return
		}
		s.MaxWidth = w
		s.MaxWidthStr = strconv.Itoa(w)
		if s.InputDir != "" {
			s.Items = scanFolder(s.InputDir, w)
		}
	})
	app.On("resize", func(tailnative.Event) {
		if s.Running {
			return
		}
		if s.InputDir == "" {
			dir := app.PickFolder("Select PNG folder")
			if dir == "" {
				return
			}
			s.InputDir = dir
			s.InputLabel = filepath.Base(dir)
			s.Items = scanFolder(dir, s.MaxWidth)
		}
		if len(s.Items) == 0 {
			s.Badge = "Empty"
			s.Summary = "No PNG files in selected folder"
			return
		}
		outDir := app.PickFolder("Select output folder")
		if outDir == "" {
			return
		}
		s.Running = true
		s.CanRun = false
		s.Badge = "Running"
		s.RunLabel = "Working..."
		items := append([]item(nil), s.Items...)
		maxW := s.MaxWidth
		go func() {
			for i, it := range items {
				dst := filepath.Join(outDir, it.Name)
				err := resizeOne(it.Path, dst, maxW)
				idx, name := i+1, it.Name
				app.Dispatch(func() {
					s.Done = idx
					s.Pct = float64(idx) * 100 / float64(len(items))
					s.PctLabel = fmt.Sprintf("%d / %d", idx, len(items))
					if err != nil {
						s.Summary = fmt.Sprintf("Failed %s: %v", name, err)
					} else {
						s.Summary = fmt.Sprintf("Processed %s", name)
					}
				})
			}
			app.Dispatch(func() {
				s.Running = false
				s.CanRun = true
				s.Badge = "Done"
				s.RunLabel = "Resize PNGs"
				s.Summary = fmt.Sprintf("Saved %d PNGs to %s", len(items), filepath.Base(outDir))
			})
		}()
	})

	if err := app.Run(ui, s); err != nil {
		log.Fatal(err)
	}
}
