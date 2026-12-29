package pagination_test

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/pagination"
)

func pager(t *testing.T, total, size int) *pagination.Pager {
	t.Helper()
	p, err := pagination.New(total, size)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEmptyAndInvalid(t *testing.T) {
	for _, input := range [][2]int{{-1, 10}, {1, 0}, {1, -1}} {
		if _, err := pagination.New(input[0], input[1]); err == nil {
			t.Fatal("accepted invalid configuration", input)
		}
	}
	p := pager(t, 0, 10)
	if p.SetSize(-1) || p.SetSize(0) || p.SetTotal(-3) || p.GoTo(0) || p.GoTo(2) {
		t.Fatal("accepted invalid change")
	}
	v := p.View()
	if v.Page != 1 || v.Pages != 1 || v.Total != 0 || v.Size != 10 || v.Start != 0 || v.End != 0 || v.HasPrev || v.HasNext || len(v.Items) != 0 {
		t.Fatalf("empty view %+v", v)
	}
	if !p.SetTotal(1) || !p.SetSize(1) || len(p.View().Items) != 1 {
		t.Fatal("failed to repopulate")
	}
}

func TestPageActions(t *testing.T) {
	p := pager(t, 45, 10)
	if p.Action("prev") || !p.Action("next") || p.Page() != 2 || !p.Action("prev") || p.Page() != 1 {
		t.Fatal("relative commands")
	}
	if !p.Action(" 005 ") || p.Page() != 5 || p.Pages() != 5 {
		t.Fatal("numeric jump")
	}
	for _, bad := range []string{"", " ", "0", "-1", "+3", "1.5", "2x", "1 2", "next", "6", "９", "999999999999999999999"} {
		if p.Action(bad) || p.Page() != 5 {
			t.Fatalf("accepted invalid command %q", bad)
		}
	}
	v := p.View()
	if v.Start != 40 || v.End != 45 || !v.HasPrev || v.HasNext {
		t.Fatal("last page bounds", v)
	}
}

func TestSizeAndTotal(t *testing.T) {
	p := pager(t, 97, 10)
	if !p.GoTo(7) || !p.SetSize(25) {
		t.Fatal("resize")
	}
	v := p.View()
	if v.Page != 3 || v.Pages != 4 || v.Start != 50 || v.End != 75 || !v.HasPrev || !v.HasNext {
		t.Fatal("lost starting record", v)
	}
	if !p.SetTotal(1500) || p.Page() != 3 || !p.SetTotal(30) || p.Page() != 2 || p.View().End != 30 {
		t.Fatal("clamp", p.View())
	}
	if !p.SetTotal(0) || p.Page() != 1 || p.View().Start != 0 || p.View().End != 0 {
		t.Fatal("shrinking to empty", p.View())
	}
}

func TestPageWindow(t *testing.T) {
	for _, tc := range []struct {
		pages, page int
		want        []int
	}{
		{1, 1, []int{1}},
		{7, 4, []int{1, 2, 3, 4, 5, 6, 7}},
		{8, 4, []int{1, 2, 3, 4, 5, 0, 8}},
		{8, 5, []int{1, 0, 4, 5, 6, 7, 8}},
		{9, 5, []int{1, 0, 4, 5, 6, 0, 9}},
		{1200, 1000, []int{1, 0, 999, 1000, 1001, 0, 1200}},
		{math.MaxInt, math.MaxInt, []int{1, 0, math.MaxInt - 4, math.MaxInt - 3, math.MaxInt - 2, math.MaxInt - 1, math.MaxInt}},
	} {
		p := pager(t, tc.pages, 1)
		p.GoTo(tc.page)
		v := p.View()
		var got []int
		for _, it := range v.Items {
			got = append(got, it.Number)
			if it.Current != (it.Number == tc.page) || it.Wide != (it.Number > 999) {
				t.Fatalf("%+v page %d", it, tc.page)
			}
		}
		if !slices.Equal(got, tc.want) || v.Compact != (tc.pages > 99999) {
			t.Fatalf("page %d/%d has %v, want %v", tc.page, tc.pages, got, tc.want)
		}
		v.Items[0].Number = -1
		if p.View().Items[0].Number != 1 {
			t.Fatal("view aliases pager")
		}
	}
}

func TestExtremeBounds(t *testing.T) {
	p := pager(t, math.MaxInt, 1)
	if !p.Action(strconv.Itoa(math.MaxInt)) || p.Action("next") || p.Page() != math.MaxInt {
		t.Fatal("overflow navigating to last page")
	}
	if v := p.View(); v.End != math.MaxInt || v.Start != math.MaxInt-1 {
		t.Fatal(v)
	}
	if !p.SetSize(math.MaxInt - 1) {
		t.Fatal("large resize")
	}
	if v := p.View(); v.Pages != 2 || v.Page != 2 || v.Start != math.MaxInt-1 || v.End != math.MaxInt {
		t.Fatal(v)
	}
	if !p.SetSize(math.MaxInt) || p.View().Start != 0 || p.View().End != math.MaxInt {
		t.Fatal("max size overflow")
	}
}
