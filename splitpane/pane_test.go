package splitpane

import (
	"math"
	"testing"
)

func TestPane(t *testing.T) {
	for _, axis := range []string{"x", "y"} {
		p, err := New(Config{Axis: axis, Initial: 240, Min: 128, Max: 400, MinSecond: 190, Step: 25})
		if err != nil {
			t.Fatal(err)
		}
		v := p.View()
		if v.Axis != axis || v.Size != 240 || v.Min != 128 || v.MinSecond != 190 || v.FirstHidden || v.SecondHidden {
			t.Fatal(v)
		}
		for _, tc := range []struct {
			cmd  string
			size int
		}{{"larger", 265}, {"smaller", 240}, {"9999", 400}, {"0", 128}, {"reset", 240}, {"278", 278}} {
			if !p.Action(tc.cmd) || p.View().Size != tc.size {
				t.Fatal(tc, p.View())
			}
		}
		for _, bad := range []string{"", "-5", "2.5", "unknown", "9223372036854775808"} {
			if p.Action(bad) || p.View().Size != 278 {
				t.Fatal("bad command", bad)
			}
		}
		if !p.Action("toggle-first") || !p.View().FirstHidden || p.Action("120") {
			t.Fatal(p.View())
		}
		if !p.Action("toggle-second") || !p.View().SecondHidden || p.View().FirstHidden {
			t.Fatal(p.View())
		}
		if !p.Action("toggle-second") || p.View().SecondHidden || p.View().Size != 278 {
			t.Fatal(p.View())
		}
		p.Action("toggle-first")
		p.Action("reset")
		if p.View() != v {
			t.Fatal(p.View())
		}
	}
}
func TestConfig(t *testing.T) {
	for _, bad := range []Config{{Axis: "z"}, {Initial: -1}, {Min: -1}, {MinSecond: -1}, {Step: -1}, {Max: -1}, {Initial: 10, Min: 11}, {Initial: 10, Max: 8}} {
		if _, err := New(bad); err == nil {
			t.Fatal(bad)
		}
	}
	p, err := New(Config{Initial: 100})
	if err != nil || p.View().Axis != "x" || !p.Action("larger") || p.View().Size != 132 {
		t.Fatal(err, p)
	}
	p, _ = New(Config{Initial: 1, Step: math.MaxInt})
	p.Action("larger")
	if p.View().Size != math.MaxInt {
		t.Fatal("addition overflow")
	}
	p.Action("smaller")
	if p.View().Size != 0 {
		t.Fatal("subtraction")
	}
}
