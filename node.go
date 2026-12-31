package tailnative

// Node is a parsed element in the restricted HTML/Tailwind subset.
type Node struct {
	Tag         string
	Key         string
	Overlay     string // root-level dialog, popover, menu or toast
	Anchor      string // target ID for popover or menu placement
	ID          string
	Class       string
	Text        string
	Placeholder string
	Value       string
	Src         string
	Type        string
	Options     string // pipe-separated options for <select>, e.g. "640|800|1200"
	Checked     bool
	Disabled    bool
	Min         float64
	Max         float64
	Progress    float64
	Events      map[string]string // event name ("click", "contextmenu", "change", "submit", "toggle") -> handler name
	Children    []*Node

	// Local logical offsets for direct children of a stage. Keep these
	// separate from the output rectangle across repeated layout passes.
	StageX, StageY int

	// Computed style & geometry (logical points, top-left origin).
	Style        Style
	X, Y         float64
	W, H         float64
	baseFontSize float64 // Original logical size when a host scales text.
}

// Color is an sRGB color with alpha in [0, 1].
type Color struct {
	R, G, B, A float64
	Set        bool
}

// Style holds resolved Tailwind-subset properties for the current appearance.
type Style struct {
	IsFlex         bool
	FlexDir        string // "col" or "row"
	FlexGrow       float64
	FlexWrap       bool
	IsGrid         bool
	GridCols       int
	Gap            float64
	BackdropBlur   bool
	PadTop         float64
	PadRight       float64
	PadBottom      float64
	PadLeft        float64
	Width          float64
	Height         float64
	MinWidth       float64
	MinHeight      float64
	MaxWidth       float64
	HasWidth       bool
	HasHeight      bool
	FullWidth      bool
	FullHeight     bool
	Radius         float64
	BorderWidth    float64
	Bg             Color
	BorderColor    Color
	TextColor      Color
	FontSize       float64
	FontWeight     int // 400 regular, 500 medium, 600 semibold, 700 bold
	Align          int // 0 left, 1 center, 2 right (matches NSTextAlignment)
	Mono           bool
	Truncate       bool
	Opacity        float64
	HasOpacity     bool
	Shadow         int // 0 none, 1 sm, 2 md
	ItemsCenter    bool
	ItemsEnd       bool
	JustifyBetween bool
	JustifyCenter  bool
	JustifyEnd     bool
	ScrollY        bool
	WrapText       bool
	Hidden         bool
}
