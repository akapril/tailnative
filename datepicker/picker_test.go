package datepicker_test

import (
	"math"
	"testing"
	"time"

	"github.com/akapril/tailnative/datepicker"
)

func mustPicker(t *testing.T, c datepicker.Config) *datepicker.Picker {
	t.Helper()
	p, err := datepicker.New(c)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInvalidSetup(t *testing.T) {
	for _, c := range []datepicker.Config{
		{Today: "2023-02-29"}, {Today: "0000-10-10"}, {Min: "2024-1-01"}, {Max: "2023-03-32"},
		{Min: "2024-05-21", Max: "2024-05-20"}, {Disabled: []string{"2024-03-01", "bad"}},
		{Value: "2024-10-01T09:00:00Z"}, {Value: "2023-04-31"}, {Min: "2024-01-01", Value: "2023-12-31"},
		{Max: "2024-12-31", Value: "2025-01-01"}, {Value: "2024-01-01", Disabled: []string{"2024-01-01"}},
		{FirstDay: -1}, {FirstDay: 7}, {Weekdays: [7]string{"S", "M", "T", "W", "T", "F", " "}},
	} {
		if p, err := datepicker.New(c); p != nil || err == nil {
			t.Errorf("accepted invalid config %+v", c)
		}
	}
}

func TestMonthAndWeekStart(t *testing.T) {
	p := mustPicker(t, datepicker.Config{
		Value: "2024-02-29", Today: "2024-02-04", FirstDay: time.Monday,
		Weekdays: [7]string{"日", "一", "二", "三", "四", "五", "六"}, MonthFormat: "2006 年 1 月",
	})
	if v := p.View(); v.Value != "2024-02-29" || v.Open || len(v.Days) != 0 {
		t.Fatal("closed picker should only expose the field")
	}
	p.Toggle()
	v := p.View()
	if v.Title != "2024 年 2 月" || v.Weekdays != [7]string{"一", "二", "三", "四", "五", "六", "日"} || len(v.Days) != 42 {
		t.Fatalf("header: %+v", v)
	}
	if d := v.Days[0]; d.ISO != "2024-01-29" || d.Label != "29" || !d.Outside || d.Disabled {
		t.Fatalf("first cell: %+v", d)
	}
	if d := v.Days[6]; d.ISO != "2024-02-04" || !d.Today || d.Selected || d.Outside {
		t.Fatalf("today: %+v", d)
	}
	if d := v.Days[31]; d.ISO != "2024-02-29" || !d.Selected || d.Today || d.Disabled {
		t.Fatalf("selected: %+v", d)
	}
	v.Days[31].Disabled = true
	if p.View().Days[31].Disabled {
		t.Fatal("View mutates picker state")
	}
	if !p.Select(v.Days[32].ISO) || p.Value() != "2024-03-01" || p.IsOpen() {
		t.Fatal("adjacent month selection")
	}
	p.Open()
	if p.View().Title != "2024 年 3 月" {
		t.Fatal("selected month not restored")
	}
	p.Clear()
	if p.Value() != "" || p.IsOpen() {
		t.Fatal("clear did not close")
	}
	p.Toggle()
	if p.View().Title != "2024 年 2 月" || !p.Today() || p.Value() != "2024-02-04" || p.IsOpen() {
		t.Fatal("today selection")
	}
}

func TestLimitsAndDisabledDays(t *testing.T) {
	dates := []string{"2024-02-29"}
	p := mustPicker(t, datepicker.Config{
		Min: "2024-02-28", Max: "2024-03-01", Today: "2024-02-29", Disabled: dates,
	})
	dates[0] = "2024-02-28"
	p.Open()
	v := p.View()
	if v.Weekdays[0] != "Sun" || v.Title != "February 2024" || !v.TodayDisabled || !v.Days[32].Disabled || v.Days[31].Disabled || v.Days[33].Disabled || !v.Days[34].Disabled {
		t.Fatalf("day limits: %+v", v)
	}
	if !p.Select("2024-02-28") {
		t.Fatal("minimum denied")
	}
	p.Open()
	for _, id := range []string{"", "2024-02-27", "2024-02-29", "2024-03-02", "2024-03-01 ", "2024-02-30"} {
		if p.Select(id) || p.Value() != "2024-02-28" || !p.IsOpen() {
			t.Fatalf("invalid selection %q changed state", id)
		}
	}
	if p.Today() || !p.IsOpen() {
		t.Fatal("blocked Today must leave panel open")
	}
	if p.Move(-1) || !p.Move(1) || p.Move(1) || p.View().Title != "March 2024" {
		t.Fatal("navigation past boundary")
	}
	if !p.Select("2024-03-01") || p.Value() != "2024-03-01" {
		t.Fatal("maximum denied")
	}
}

func TestPagingNeverChangesSelection(t *testing.T) {
	p := mustPicker(t, datepicker.Config{Value: "2024-01-31", Today: "2026-01-01"})
	if p.Move(1) {
		t.Fatal("paged a closed picker")
	}
	p.Open()
	if p.Move(0) || p.Move(math.MaxInt) || p.Move(math.MinInt) || !p.Move(1) || p.View().Title != "February 2024" {
		t.Fatal("January 31 must not skip February")
	}
	if !p.Move(-12) || p.View().Title != "February 2023" || !p.Move(12) {
		t.Fatal("year step")
	}
	p.Open()
	if p.View().Title != "February 2024" || p.Value() != "2024-01-31" {
		t.Fatal("open changed a browsing session")
	}
	p.Toggle()
	if p.IsOpen() || p.Value() != "2024-01-31" {
		t.Fatal("dismissal changed the date")
	}
	p.Open()
	if p.View().Title != "January 2024" {
		t.Fatal("cancelled page carried forward")
	}
	p.Close()
}

func TestCalendarEdges(t *testing.T) {
	for _, tt := range []struct {
		c     datepicker.Config
		title string
		blank int
	}{
		{datepicker.Config{Max: "0001-01-01", Today: "2020-01-01"}, "January 0001", 0},
		{datepicker.Config{Min: "9999-12-31", Today: "2000-01-01"}, "December 9999", 41},
	} {
		p := mustPicker(t, tt.c)
		p.Open()
		v := p.View()
		if p.Move(-1) || p.Move(1) || v.Title != tt.title || v.Days[tt.blank].ISO != "" || !v.Days[tt.blank].Disabled || !v.TodayDisabled {
			t.Fatalf("calendar edge: %+v", v)
		}
	}
	p := mustPicker(t, datepicker.Config{})
	if !p.Today() || p.Value() == "" {
		t.Fatal("default Today unavailable")
	}
}
