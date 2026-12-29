package choice_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/choice"
)

func cities() []choice.Option {
	return []choice.Option{
		{ID: "sha", Label: "上海", Keywords: "Shanghai SH"},
		{ID: "pek", Label: "北京", Disabled: true},
		{ID: "ntg", Label: "南通", Disabled: true},
		{ID: "can", Label: "广州", Keywords: "Guangzhou"},
		{ID: "hkg", Label: "香港", Keywords: "Hong Kong"},
	}
}

func model(t *testing.T, mode choice.Mode, limit int) *choice.Model {
	t.Helper()
	m, err := choice.New(mode, cities(), 2, limit)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestInvalidConfiguration(t *testing.T) {
	for _, tc := range []struct {
		mode        choice.Mode
		page, limit int
	}{{0, 1, 0}, {choice.MultiSelect, 0, 1}, {choice.MultiSelect, 2, -1}, {choice.AutoComplete, 1, 2}, {choice.ComboBox, 3, 2}} {
		if m, err := choice.New(tc.mode, nil, tc.page, tc.limit); err == nil || m != nil {
			t.Fatalf("accepted invalid configuration %+v", tc)
		}
	}
	if m, err := choice.New(choice.ComboBox, []choice.Option{{Label: "No ID"}}, 1, 0); err == nil || m != nil {
		t.Fatal("missing ID accepted")
	}
}

func TestSelectFromCurrentPageOnly(t *testing.T) {
	m := model(t, choice.ComboBox, 0)
	if m.Choose("sha") || m.GoTo(1) || m.Move(1) || m.Current() != "" {
		t.Fatal("closed model accepted input")
	}
	m.Toggle()
	v := m.View()
	if !v.Open || v.Page != 1 || v.Pages != 3 || v.Total != 5 || !v.HasNext || v.HasPrev || len(v.Rows) != 2 ||
		v.Rows[0].ID != "sha" || !v.Rows[0].Active || !v.Rows[1].Disabled {
		t.Fatalf("first page: %+v", v)
	}
	if m.Move(0) || m.Move(-1) || m.Choose("pek") || m.Choose("can") || m.Choose("unknown") || m.GoTo(-1) || m.GoTo(4) {
		t.Fatal("invalid navigation accepted")
	}
	if !m.Move(1) || m.Page() != 2 || m.Current() != "can" || !m.Move(1) || m.Current() != "hkg" || m.Page() != 3 || m.Move(1) {
		t.Fatal("did not skip disabled options or stop at end")
	}
	if !m.Move(-2) || m.Current() != "sha" || !m.GoTo(3) || m.GoTo(0) || m.Current() != "hkg" {
		t.Fatal("keyboard or paging changed the wrong row")
	}
	m.Open()
	if m.Choose("sha") || !m.Choose("hkg") || m.IsOpen() || m.Current() != "" || m.View().Label != "香港" || !slices.Equal(m.IDs(), []string{"hkg"}) {
		t.Fatal("stale page accepted or valid click dropped")
	}
	m.Open()
	v = m.View()
	if v.Page != 3 || v.HasNext || !v.HasPrev || !v.Rows[0].Selected || m.Current() != "hkg" {
		t.Fatalf("reopen lost selection: %+v", v)
	}
	m.Input(" sHanGH ")
	v = m.View()
	if v.Total != 1 || v.Query != " sHanGH " || m.Page() != 1 || m.Current() != "sha" || v.Label != "香港" || m.Choose("hkg") {
		t.Fatalf("search lost committed value: %+v", v)
	}
	m.Toggle()
	if m.IsOpen() || m.View().Query != "" || m.View().Label != "香港" {
		t.Fatal("cancel committed incomplete query")
	}
	m.Input("海")
	if m.Current() != "sha" || !m.Choose("sha") || m.View().Label != "上海" || m.View().Query != "" {
		t.Fatal("Chinese selection failed")
	}
	if m.SetSelected("sha", "hkg") == nil || !m.Remove("sha") || m.View().Label != "" || m.Remove("sha") {
		t.Fatal("strict single selection not enforced")
	}
}

func TestAllDisabledPageAndNoMatches(t *testing.T) {
	m, err := choice.New(choice.ComboBox, cities(), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.Open()
	if !m.GoTo(2) || m.Current() != "" || !m.Move(1) || m.Current() != "can" {
		t.Fatal("did not move past disabled page")
	}
	if !m.GoTo(3) || !m.Move(-1) || m.Current() != "sha" {
		t.Fatal("did not move back past disabled page")
	}
	m.Input("北京")
	if m.Current() != "" || m.Move(1) || m.Choose("pek") || m.View().Total != 1 {
		t.Fatal("disabled search result became selectable")
	}
	m.Input("不存在")
	if v := m.View(); m.Move(-1) || v.Pages != 1 || v.Page != 1 || v.Total != 0 || len(v.Rows) != 0 || v.HasPrev || v.HasNext {
		t.Fatalf("bad empty page: %+v", v)
	}
	m.Clear()
	if !m.IsOpen() || m.Pages() != 5 || m.View().Query != "" || m.Current() != "sha" {
		t.Fatal("clear did not restore results")
	}
}

func TestAutoCompleteKeepsUncommittedText(t *testing.T) {
	m := model(t, choice.AutoComplete, 0)
	m.Input("香港")
	if len(m.IDs()) != 0 || m.View().Label != "香港" || m.Current() != "hkg" {
		t.Fatal("exact match implicitly selected")
	}
	m.Close()
	const custom = "  海边 <K> & 研发部  "
	m.Input(custom)
	m.Close()
	if v := m.View(); v.Query != custom || v.Label != custom || len(v.Selected) != 0 || v.Open {
		t.Fatalf("free text changed: %+v", v)
	}
	m.Input("HoNG")
	if m.View().Query != "HoNG" || !m.Choose("hkg") || m.View().Query != "香港" || m.IsOpen() {
		t.Fatal("explicit suggestion did not commit")
	}
	m.Input("香")
	if len(m.IDs()) != 0 || m.View().Label != "香" {
		t.Fatal("typing kept obsolete ID")
	}
	if err := m.SetSelected("sha"); err != nil {
		t.Fatal(err)
	}
	if m.View().Query != "上海" || !m.Remove("sha") || m.View().Query != "" {
		t.Fatal("programmatic change and removal must sync text")
	}
	if err := m.SetSelected("hkg"); err != nil {
		t.Fatal(err)
	}
	if err := m.SetOptions([]choice.Option{{ID: "hkg", Label: "香港特别行政区"}}); err != nil {
		t.Fatal(err)
	}
	if v := m.View(); v.Query != "香港特别行政区" || len(v.Selected) != 1 {
		t.Fatalf("stale selected label: %+v", v)
	}
	if err := m.SetOptions(nil); err != nil {
		t.Fatal(err)
	}
	if len(m.IDs()) != 0 || m.View().Query != "香港特别行政区" {
		t.Fatal("removed option kept obsolete ID or erased text")
	}
	m.Clear()
	if m.View().Label != "" || m.View().Query != "" {
		t.Fatal("free text survived clear")
	}
}

func TestMultiSelectLimitOrderAndRemoval(t *testing.T) {
	m := model(t, choice.MultiSelect, 2)
	m.Open()
	if !m.GoTo(2) || !m.Choose("can") || !m.IsOpen() {
		t.Fatal("multi-select closed unexpectedly")
	}
	m.Input("上海")
	if !m.Choose("sha") || !m.IsOpen() || m.View().Query != "上海" {
		t.Fatal("search cleared after toggle")
	}
	m.Input("")
	v := m.View()
	if !v.AtLimit || v.Limit != 2 || v.Label != "广州、上海" || len(v.Selected) != 2 || v.Selected[1].ID != "sha" || v.Rows[0].Disabled || !v.Rows[0].Selected {
		t.Fatalf("summary/limit: %+v", v)
	}
	if !m.GoTo(3) || !m.View().Rows[0].Disabled || m.Choose("hkg") || m.Current() != "" || !m.Move(-1) || m.Current() != "can" {
		t.Fatal("limit blocked removal or allowed extra item")
	}
	if !m.Choose("can") || m.View().AtLimit || !m.Move(1) || !m.Choose("hkg") || !m.Remove("sha") || m.Remove("can") || !slices.Equal(m.IDs(), []string{"hkg"}) {
		t.Fatal("deselect or cross-page removal failed")
	}
	if err := m.SetSelected("hkg", "sha"); err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][]string{{"sha", "hkg", "can"}, {"sha", "sha"}, {"hkg", "pek"}, {"sha", "missing"}} {
		if m.SetSelected(ids...) == nil || !slices.Equal(m.IDs(), []string{"hkg", "sha"}) {
			t.Fatalf("bad selection was partially applied: %v", ids)
		}
	}
	m.Close()
	m.Clear()
	if m.IsOpen() || len(m.IDs()) != 0 || m.View().AtLimit {
		t.Fatal("clear did not reset selections")
	}
}

func TestOptionsAndSnapshotsAreIndependent(t *testing.T) {
	opts := []choice.Option{{ID: "1", Label: "同名"}, {ID: "2", Label: "同名"}, {ID: "3", Label: "Third"}}
	m, err := choice.New(choice.MultiSelect, opts, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	opts[0].ID = "changed"
	ids := []string{"2", "3", "1"}
	if err := m.SetSelected(ids...); err != nil {
		t.Fatal(err)
	}
	m.Open()
	v := m.View()
	ids[0] = "invalid"
	m.IDs()[1] = "invalid"
	v.Selected[0].ID = "invalid"
	v.Rows[0].Label = "invalid"
	if m.View().Rows[0].Label != "同名" || !slices.Equal(m.IDs(), []string{"2", "3", "1"}) || m.View().AtLimit {
		t.Fatal("caller mutated choice state")
	}
	m.Input("同名")
	for _, bad := range [][]choice.Option{{{ID: " ", Label: "A"}}, {{ID: "q", Label: "\t"}}, {{ID: "q", Label: "A"}, {ID: "q", Label: "B"}}} {
		if m.SetOptions(bad) == nil || m.View().Total != 2 || !slices.Equal(m.IDs(), []string{"2", "3", "1"}) {
			t.Fatal("invalid options changed the model")
		}
	}
	if err := m.SetOptions([]choice.Option{{ID: "1", Label: "同名", Disabled: true}, {ID: "2", Label: "同名新版"}}); err != nil {
		t.Fatal(err)
	}
	v = m.View()
	if v.Label != "同名新版" || !slices.Equal(m.IDs(), []string{"2"}) || v.Query != "同名" || !v.Rows[0].Disabled || m.Choose("3") || m.Choose("1") || !m.Choose("2") {
		t.Fatalf("bad replacement: %+v", v)
	}
}

func bigList(size int) []choice.Option {
	items := make([]choice.Option, size)
	for i := range items {
		id := strconv.Itoa(i)
		items[i] = choice.Option{ID: id, Label: "工作室 " + id, Keywords: "Studio " + id}
	}
	return items
}

func TestLargeListOnlyFormatsAPage(t *testing.T) {
	m, err := choice.New(choice.MultiSelect, bigList(10000), 7, 0)
	if err != nil {
		t.Fatal(err)
	}
	m.Open()
	if !m.GoTo(1429) || !m.Choose("9999") {
		t.Fatal("last page not reachable")
	}
	if v := m.View(); len(v.Rows) != 4 || v.Rows[0].ID != "9996" || v.Rows[3].ID != "9999" || v.HasNext || v.Pages != 1429 {
		t.Fatalf("last page: %+v", v)
	}
	m.Input("studio 12")
	if v := m.View(); v.Total != 111 || len(v.Rows) != 7 || v.Rows[0].ID != "12" || len(v.Selected) != 1 || v.Selected[0].ID != "9999" {
		t.Fatalf("filter: %+v", v)
	}
}

func BenchmarkChoice10K(b *testing.B) {
	m, err := choice.New(choice.MultiSelect, bigList(10000), 8, 0)
	if err != nil {
		b.Fatal(err)
	}
	if err := m.SetSelected("9999", "8989"); err != nil {
		b.Fatal(err)
	}
	m.Open()
	b.Run("Page", func(b *testing.B) {
		for b.Loop() {
			_ = m.View()
		}
	})
	b.Run("Search", func(b *testing.B) {
		for b.Loop() {
			m.Input("studio 12")
		}
	})
}
