package canvas

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestSceneRoundTrip(t *testing.T) {
	s := Scene{Width: 300, Height: 200}
	s.Line(0, 0, 300, 200, 3, 0x00000a)
	s.Rect(15, 20, 100, 60, 0xfc9a02)
	s.Ellipse(12, 15, 8, 12, 0xffffff)
	const expect = "C1 300 200\nL 0 0 300 200 3 00000a\nR 15 20 100 60 0 fc9a02\nE 12 15 8 12 0 ffffff"
	enc, err := s.Encode()
	if err != nil || enc != expect {
		t.Fatal(enc, err)
	}
	got, err := Decode(strings.Replace(enc, "fc9a02", "FC9A02", 1))
	if err != nil || !reflect.DeepEqual(s, got) {
		t.Fatal(got, err)
	}
	k, x, y := got.Fit(900, 400)
	if k != 2 || x != 150 || y != 0 {
		t.Fatal(k, x, y)
	}
	k, x, y = got.Fit(150, 200)
	if k != .5 || x != 0 || y != 50 {
		t.Fatal(k, x, y)
	}
	if k, _, _ := got.Fit(0, 200); k != 0 {
		t.Fatal(k)
	}
}

func TestRejectPartialScenes(t *testing.T) {
	for _, bad := range []string{"", "C2 5 5", "C1 5 0", "C1 8193 1", "C1 20 30\n", "C1 2 3\nL 0 0 1 1 1 abcdef\nR 0 0 1 1 1 112233",
		"C1 9 9\nL 1 2 3 4 0 000000", "C1 9 9\nL 0 0 10 9 1 123456", "C1 50 50\nE 2 2 49 1 0 123456",
		"C1 1 1\nR 0 0 1 1 0 -12345", "C1 5 5\nL 1 1 1 1 2 0x0123", "C1 10000 1", "C1 9 9\n# 1 2 3 4 0 123456",
		"C1 1 1\nR 0 0 1 1 0 012345 extra", "C1 -1 2", "C1 2 3\nL 1 2", "C1 4 8\nR -1 0 4 8 0 222222", strings.Repeat(" ", maxBytes+1)} {
		if s, err := Decode(bad); err != ErrInvalid || len(s.Ops) != 0 {
			t.Fatalf("accepted %q", bad)
		}
	}
	for _, op := range []Op{{'L', 0, 0, 7, 7, 65, 0}, {'L', -1, 0, 1, 1, 1, 0}, {'E', 1, 1, math.MaxInt, 4, 0, 0}, {'R', 1, 1, 4, 0, 0, 0}, {'R', 0, 0, 1, 1, 0, 0x1000000}} {
		if _, err := (Scene{Width: 9, Height: 9, Ops: []Op{op}}).Encode(); err != ErrInvalid {
			t.Fatal(op)
		}
	}
}

func TestBudget(t *testing.T) {
	s := Scene{Width: MaxSize, Height: MaxSize}
	for range MaxOps {
		s.Line(8192, 8192, 0, 0, 64, 0xffffff)
	}
	raw, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Decode(raw); err != nil || len(got.Ops) != MaxOps {
		t.Fatal(err)
	}
	if _, err := Decode(raw + "\nR 0 0 1 1 0 000000"); err == nil {
		t.Fatal("uncapped decoder")
	}
	s.Rect(0, 0, 1, 1, 0)
	s.Rect(0, 0, 1, 1, 0)
	if _, err := s.Encode(); err != ErrInvalid || len(s.Ops) != MaxOps+1 {
		t.Fatal("truncated scene")
	}
}

func FuzzScene(f *testing.F) {
	f.Add("C1 20 10\nR 1 1 9 9 0 114477")
	f.Add("C1 2 4\nL 0 1 2 4 3 ffffff")
	f.Fuzz(func(t *testing.T, raw string) {
		scene, err := Decode(raw)
		if err != nil {
			return
		}
		normal, err := scene.Encode()
		if err != nil {
			t.Fatal(err)
		}
		check, err := Decode(normal)
		if err != nil || !reflect.DeepEqual(scene, check) {
			t.Fatal("invalid round trip")
		}
	})
}
