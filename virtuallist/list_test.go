package virtuallist

import (
	"math"
	"strconv"
	"testing"
)

func TestBoundedQueries(t *testing.T) {
	var reads int
	list, err := New(100000, 40, 330, 2, func(i int) int { reads++; return 3 * i })
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		offset                  string
		start, end, top, bottom int
	}{
		{"0", 0, 11, 0, 3999560}, {"79", 0, 13, 0, 3999480},
		{"800", 18, 31, 720, 3998760}, {"8000000", 99989, 100000, 3999560, 0},
		{"1200", 28, 41, 1120, 3998360},
	} {
		list.Scroll(tc.offset)
		reads = 0
		v := list.View()
		if v.Start != tc.start || v.End != tc.end || v.Top != tc.top || v.Bottom != tc.bottom ||
			v.Top+v.Bottom+len(v.Rows)*40 != 4000000 || v.Height != 330 || v.Total != 100000 || reads != tc.end-tc.start {
			t.Fatalf("%s -> %+v, reads %d", tc.offset, v, reads)
		}
		for j, row := range v.Rows {
			if row.Index != tc.start+j || row.Data != row.Index*3 || row.Height != 40 {
				t.Fatal(row)
			}
		}
	}
}

func TestResetAndInvalidInputs(t *testing.T) {
	at := func(i int) int { return i }
	for _, bad := range [][4]int{{-1, 1, 1, 0}, {1, 0, 1, 0}, {1, 1, -1, 0}, {1, 1, 10, -1}, {math.MaxInt, 3, 10, 1}} {
		if _, err := New(bad[0], bad[1], bad[2], bad[3], at); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := New[int](10, 10, 10, 0, nil); err == nil {
		t.Fatal("nil loader")
	}
	l, err := New(100, 10, 20, 0, at)
	if err != nil {
		t.Fatal(err)
	}
	if !l.Scroll("12") || l.Scroll("12") || l.Scroll("1.2") || l.Scroll("-1") || l.Scroll("99999999999999999999999999999") {
		t.Fatal("scroll parsing")
	}
	v := l.View()
	if v.Start != 1 || v.End != 4 || v.Top != 10 || v.Bottom != 960 {
		t.Fatal(v)
	}
	v.Rows[0].Data = 0
	if l.View().Rows[0].Data != 1 {
		t.Fatal("shared state")
	}
	if l.Reset(-1) == nil || l.Reset(math.MaxInt) == nil || l.View().Top != 10 {
		t.Fatal("invalid reset changed list")
	}
	if l.Reset(100) != nil || l.View().Top != 0 || l.View().Generation == v.Generation {
		t.Fatal("reset must remount")
	}
	if l.Reset(1) != nil || l.Scroll("500") || len(l.View().Rows) != 1 {
		t.Fatal("short")
	}
	if l.Reset(0) != nil || l.Scroll("200") || len(l.View().Rows) != 0 {
		t.Fatal("empty")
	}
	big, _ := New(2, 1, math.MaxInt, math.MaxInt, at)
	if len(big.View().Rows) != 2 {
		t.Fatal("overflow")
	}
}

func TestRanges(t *testing.T) {
	for _, total := range []int{0, 1, 7, 300} {
		for _, height := range []int{1, 16, 45, 90, 400} {
			l, _ := New(total, 15, height, 2, func(i int) int { return i })
			for top := 0; top <= 15*total+15; top++ {
				l.Scroll(strconv.Itoa(top))
				v := l.View()
				if v.Top+len(v.Rows)*15+v.Bottom != total*15 || v.Top > top || v.End*15 < min(top+height, total*15) || len(v.Rows) > height/15+6 {
					t.Fatalf("offset=%d view=%+v", top, v)
				}
			}
		}
	}
}
