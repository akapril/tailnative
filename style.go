package tailnative

import (
	"strconv"
	"strings"
	"sync"
)

type styleCacheKey struct {
	cls  string
	dark bool
}

const maxStyleCacheEntries = 512

var (
	styleCacheMu sync.RWMutex
	styleCache   = map[styleCacheKey]Style{}
)

var tailwindColors = map[string]Color{
	"white":       {1.000, 1.000, 1.000, 1, true},
	"black":       {0.000, 0.000, 0.000, 1, true},
	"transparent": {0, 0, 0, 0, true},

	"slate-50":  {0.973, 0.980, 0.988, 1, true},
	"slate-100": {0.945, 0.961, 0.976, 1, true},
	"slate-200": {0.886, 0.910, 0.941, 1, true},
	"slate-300": {0.796, 0.835, 0.882, 1, true},
	"slate-400": {0.580, 0.639, 0.722, 1, true},
	"slate-500": {0.392, 0.455, 0.545, 1, true},
	"slate-600": {0.278, 0.333, 0.412, 1, true},
	"slate-700": {0.200, 0.255, 0.333, 1, true},
	"slate-800": {0.118, 0.161, 0.231, 1, true},
	"slate-900": {0.059, 0.090, 0.165, 1, true},
	"slate-950": {0.008, 0.024, 0.090, 1, true},

	"zinc-50":  {0.980, 0.980, 0.980, 1, true},
	"zinc-100": {0.957, 0.957, 0.961, 1, true},
	"zinc-200": {0.894, 0.894, 0.906, 1, true},
	"zinc-300": {0.831, 0.831, 0.847, 1, true},
	"zinc-400": {0.631, 0.631, 0.667, 1, true},
	"zinc-500": {0.443, 0.443, 0.478, 1, true},
	"zinc-600": {0.322, 0.322, 0.357, 1, true},
	"zinc-700": {0.247, 0.247, 0.275, 1, true},
	"zinc-800": {0.153, 0.153, 0.165, 1, true},
	"zinc-900": {0.094, 0.094, 0.106, 1, true},
	"zinc-950": {0.035, 0.035, 0.043, 1, true},

	"blue-50":  {0.937, 0.965, 1.000, 1, true},
	"blue-100": {0.859, 0.918, 0.996, 1, true},
	"blue-400": {0.376, 0.647, 0.980, 1, true},
	"blue-500": {0.231, 0.510, 0.965, 1, true},
	"blue-600": {0.145, 0.388, 0.922, 1, true},
	"blue-700": {0.114, 0.306, 0.847, 1, true},
	"blue-900": {0.118, 0.227, 0.541, 1, true},
	"blue-950": {0.090, 0.145, 0.329, 1, true},

	"emerald-50":  {0.925, 0.992, 0.961, 1, true},
	"emerald-100": {0.820, 0.980, 0.898, 1, true},
	"emerald-400": {0.204, 0.827, 0.600, 1, true},
	"emerald-500": {0.063, 0.725, 0.506, 1, true},
	"emerald-600": {0.020, 0.588, 0.412, 1, true},
	"emerald-700": {0.016, 0.471, 0.341, 1, true},
	"emerald-900": {0.024, 0.306, 0.231, 1, true},
	"emerald-950": {0.008, 0.173, 0.133, 1, true},

	"amber-50":  {1.000, 0.984, 0.922, 1, true},
	"amber-100": {0.996, 0.953, 0.780, 1, true},
	"amber-400": {0.984, 0.749, 0.141, 1, true},
	"amber-500": {0.961, 0.620, 0.043, 1, true},
	"amber-600": {0.851, 0.467, 0.024, 1, true},
	"amber-700": {0.706, 0.325, 0.035, 1, true},
	"amber-950": {0.271, 0.102, 0.012, 1, true},

	"rose-50":  {1.000, 0.945, 0.949, 1, true},
	"rose-100": {1.000, 0.894, 0.902, 1, true},
	"rose-400": {0.984, 0.443, 0.522, 1, true},
	"rose-500": {0.957, 0.247, 0.369, 1, true},
	"rose-600": {0.882, 0.114, 0.282, 1, true},
	"rose-700": {0.745, 0.071, 0.235, 1, true},
	"rose-950": {0.298, 0.020, 0.098, 1, true},

	"indigo-50":  {0.933, 0.949, 1.000, 1, true},
	"indigo-100": {0.878, 0.906, 1.000, 1, true},
	"indigo-400": {0.506, 0.549, 0.973, 1, true},
	"indigo-500": {0.388, 0.400, 0.945, 1, true},
	"indigo-600": {0.310, 0.275, 0.898, 1, true},
	"indigo-700": {0.263, 0.220, 0.792, 1, true},
	"indigo-900": {0.192, 0.180, 0.506, 1, true},
	"indigo-950": {0.118, 0.106, 0.294, 1, true},

	"violet-50":  {0.961, 0.953, 1.000, 1, true},
	"violet-100": {0.929, 0.914, 0.996, 1, true},
	"violet-400": {0.655, 0.545, 0.980, 1, true},
	"violet-500": {0.545, 0.361, 0.965, 1, true},
	"violet-600": {0.486, 0.227, 0.929, 1, true},
	"violet-700": {0.427, 0.157, 0.851, 1, true},
	"violet-950": {0.180, 0.063, 0.396, 1, true},

	"sky-50":  {0.941, 0.976, 1.000, 1, true},
	"sky-100": {0.878, 0.949, 0.996, 1, true},
	"sky-400": {0.220, 0.741, 0.973, 1, true},
	"sky-500": {0.055, 0.647, 0.914, 1, true},
	"sky-600": {0.008, 0.518, 0.780, 1, true},
	"sky-700": {0.012, 0.412, 0.631, 1, true},
	"sky-950": {0.031, 0.184, 0.286, 1, true},
}

// ParseStyle resolves Tailwind utility classes for light or dark appearance.
func ParseStyle(cls string, dark bool) Style {
	key := styleCacheKey{cls: cls, dark: dark}
	styleCacheMu.RLock()
	if cached, ok := styleCache[key]; ok {
		styleCacheMu.RUnlock()
		return cached
	}
	styleCacheMu.RUnlock()

	s := Style{
		FlexDir:    "col",
		FontSize:   13,
		FontWeight: 400,
		Opacity:    1,
	}
	var baseTokens, darkTokens []string
	for _, tok := range strings.Fields(cls) {
		if strings.HasPrefix(tok, "dark:") {
			darkTokens = append(darkTokens, tok[5:])
		} else {
			baseTokens = append(baseTokens, tok)
		}
	}
	for _, tok := range baseTokens {
		applyToken(&s, tok)
	}
	if dark {
		for _, tok := range darkTokens {
			applyToken(&s, tok)
		}
	}

	styleCacheMu.Lock()
	if len(styleCache) >= maxStyleCacheEntries {
		clear(styleCache)
	}
	styleCache[key] = s
	styleCacheMu.Unlock()
	return s
}

func applyToken(s *Style, tok string) {
	switch tok {
	case "hidden":
		s.Hidden = true
	case "flex":
		s.IsFlex = true
	case "flex-col":
		s.IsFlex = true
		s.FlexDir = "col"
	case "flex-row":
		s.IsFlex = true
		s.FlexDir = "row"
	case "flex-wrap":
		s.FlexWrap = true
	case "flex-1":
		s.FlexGrow = 1
	case "grid":
		s.IsGrid = true
		if s.GridCols == 0 {
			s.GridCols = 2
		}
	case "backdrop-blur", "backdrop-blur-sm", "backdrop-blur-md", "backdrop-blur-lg":
		s.BackdropBlur = true
	case "items-center":
		s.ItemsCenter = true
	case "items-end":
		s.ItemsEnd = true
	case "justify-between":
		s.JustifyBetween = true
	case "justify-center":
		s.JustifyCenter = true
	case "justify-end":
		s.JustifyEnd = true
	case "overflow-y-auto":
		s.ScrollY = true
	case "w-full":
		s.FullWidth = true
	case "h-full":
		s.FullHeight = true
	case "truncate":
		s.Truncate = true
	case "whitespace-pre-wrap", "break-words":
		s.WrapText = true
	case "font-mono":
		s.Mono = true
	case "font-normal":
		s.FontWeight = 400
	case "font-medium":
		s.FontWeight = 500
	case "font-semibold":
		s.FontWeight = 600
	case "font-bold":
		s.FontWeight = 700
	case "text-left":
		s.Align = 0
	case "text-center":
		s.Align = 1 // NSTextAlignmentCenter
	case "text-right":
		s.Align = 2 // NSTextAlignmentRight
	case "text-xs":
		s.FontSize = 11
	case "text-sm":
		s.FontSize = 12.5
	case "text-base":
		s.FontSize = 14
	case "text-lg":
		s.FontSize = 17
	case "text-xl":
		s.FontSize = 20
	case "text-2xl":
		s.FontSize = 24
	case "text-3xl":
		s.FontSize = 28
	case "border":
		s.BorderWidth = 1
	case "border-0":
		s.BorderWidth = 0
	case "border-2":
		s.BorderWidth = 2
	case "rounded":
		s.Radius = 4
	case "rounded-md":
		s.Radius = 6
	case "rounded-lg":
		s.Radius = 8
	case "rounded-xl":
		s.Radius = 12
	case "rounded-2xl":
		s.Radius = 16
	case "rounded-full":
		s.Radius = 999
	case "shadow-sm":
		s.Shadow = 1
	case "shadow-md", "shadow":
		s.Shadow = 2
	case "shadow-none":
		s.Shadow = 0
	}

	switch {
	case strings.HasPrefix(tok, "grid-cols-"):
		if n, err := strconv.Atoi(tok[10:]); err == nil && n > 0 {
			s.IsGrid = true
			s.GridCols = n
		}
	case strings.HasPrefix(tok, "gap-"):
		s.Gap = parseDim(tok[4:])
	case strings.HasPrefix(tok, "p-"):
		v := parseDim(tok[2:])
		s.PadTop, s.PadRight, s.PadBottom, s.PadLeft = v, v, v, v
	case strings.HasPrefix(tok, "px-"):
		v := parseDim(tok[3:])
		s.PadLeft, s.PadRight = v, v
	case strings.HasPrefix(tok, "py-"):
		v := parseDim(tok[3:])
		s.PadTop, s.PadBottom = v, v
	case strings.HasPrefix(tok, "pt-"):
		s.PadTop = parseDim(tok[3:])
	case strings.HasPrefix(tok, "pr-"):
		s.PadRight = parseDim(tok[3:])
	case strings.HasPrefix(tok, "pb-"):
		s.PadBottom = parseDim(tok[3:])
	case strings.HasPrefix(tok, "pl-"):
		s.PadLeft = parseDim(tok[3:])
	case strings.HasPrefix(tok, "w-"):
		if v, ok := parseDimOK(tok[2:]); ok {
			s.Width, s.HasWidth = v, true
		}
	case strings.HasPrefix(tok, "h-"):
		if v, ok := parseDimOK(tok[2:]); ok {
			s.Height, s.HasHeight = v, true
		}
	case strings.HasPrefix(tok, "min-w-"):
		if v, ok := parseDimOK(tok[6:]); ok {
			s.MinWidth = v
		}
	case strings.HasPrefix(tok, "min-h-"):
		if v, ok := parseDimOK(tok[6:]); ok {
			s.MinHeight = v
		}
	case strings.HasPrefix(tok, "max-w-"):
		if v, ok := parseDimOK(tok[6:]); ok {
			s.MaxWidth = v
		}
	case strings.HasPrefix(tok, "opacity-"):
		if n, err := strconv.ParseFloat(tok[8:], 64); err == nil {
			s.Opacity = max(0, min(1, n/100))
			s.HasOpacity = true
		}
	case strings.HasPrefix(tok, "bg-"):
		if c, ok := parseColor(tok[3:]); ok {
			s.Bg = c
		}
	case strings.HasPrefix(tok, "border-"):
		if c, ok := parseColor(tok[7:]); ok {
			s.BorderColor = c
		}
	case strings.HasPrefix(tok, "text-"):
		if c, ok := parseColor(tok[5:]); ok {
			s.TextColor = c
		}
	}
}

func parseDim(raw string) float64 {
	v, _ := parseDimOK(raw)
	return v
}

func parseDimOK(raw string) (float64, bool) {
	if raw == "px" {
		return 1, true
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "px]") {
		n, err := strconv.ParseFloat(raw[1:len(raw)-3], 64)
		return n, err == nil
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		n, err := strconv.ParseFloat(raw[1:len(raw)-1], 64)
		return n, err == nil
	}
	if n, err := strconv.ParseFloat(raw, 64); err == nil {
		return n * 4, true
	}
	return 0, false
}

func parseColor(raw string) (Color, bool) {
	alpha := 1.0
	if idx := strings.IndexByte(raw, '/'); idx > 0 {
		if n, err := strconv.ParseFloat(raw[idx+1:], 64); err == nil {
			alpha = max(0, min(1, n/100))
		}
		raw = raw[:idx]
	}
	if c, ok := tailwindColors[raw]; ok {
		if c.A > 0 {
			c.A *= alpha
		}
		return c, true
	}
	if strings.HasPrefix(raw, "[#") && strings.HasSuffix(raw, "]") {
		hex := raw[2 : len(raw)-1]
		if len(hex) == 6 {
			v, err := strconv.ParseUint(hex, 16, 32)
			if err == nil {
				return Color{
					R:   float64((v>>16)&0xff) / 255,
					G:   float64((v>>8)&0xff) / 255,
					B:   float64(v&0xff) / 255,
					A:   alpha,
					Set: true,
				}, true
			}
		}
	}
	return Color{}, false
}
