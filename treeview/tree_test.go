package treeview_test

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/treeview"
)

type node = treeview.Node

func forest() []node {
	return []node{
		{ID: "file", Parent: "docs", Label: "Résumé"},
		{ID: "root", Label: "Files"},
		{ID: "other", Label: "Other"},
		{ID: "bin", Parent: "root", Label: "Bin"},
		{ID: "docs", Parent: "root", Label: "Documents", Disabled: true},
		{ID: "memo", Parent: "docs", Label: "Memo"},
	}
}

func makeTree(t testing.TB, nodes []node, pageSize int) *treeview.Tree {
	t.Helper()
	tree, err := treeview.New(nodes, pageSize)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func expectPage(t *testing.T, tree *treeview.Tree, page, pages, count int, want ...string) {
	t.Helper()
	v := tree.View()
	var got []string
	for _, r := range v.Rows {
		got = append(got, r.ID)
		if r.Filtering != v.Filtering || r.Expanded != tree.Expanded(r.ID) || r.Selected != (r.ID == tree.Selected()) {
			t.Fatalf("inconsistent row %+v in %+v", r, v)
		}
	}
	if tree.Page() != page || tree.Pages() != pages || tree.Count() != count || v.Page != page || v.Pages != pages || v.Count != count || !slices.Equal(got, want) {
		t.Fatalf("page %d/%d count %d rows %v, want %d/%d count %d rows %v", v.Page, v.Pages, v.Count, got, page, pages, count, want)
	}
}

func TestEmptyAndInvalidTree(t *testing.T) {
	for _, n := range []int{-1, 0} {
		if _, err := treeview.New(nil, n); err == nil {
			t.Errorf("accepted page size %d", n)
		}
	}
	if _, err := treeview.New([]node{{ID: "root", Label: ""}}, 1); err == nil {
		t.Fatal("created tree with a blank label")
	}
	tree := makeTree(t, nil, 1)
	tree.ExpandAll()
	tree.Filter("missing")
	tree.CollapseAll()
	if tree.GoTo(0) || tree.GoTo(2) || tree.Move(1) || tree.Toggle("missing") || tree.Select("missing") || tree.Expanded("missing") {
		t.Fatal("accepted invalid action")
	}
	expectPage(t, tree, 1, 1, 0)
}

func TestSetNodesRejectsInvalidUpdatesAtomically(t *testing.T) {
	tree := makeTree(t, forest(), 2)
	tree.Select("file")
	tree.Filter("memo")
	tree.GoTo(2)
	for _, bad := range [][]node{
		{{ID: " ", Label: "Blank"}},
		{{ID: "a", Label: " \t "}},
		{{ID: "a", Label: "A"}, {ID: "a", Label: "B"}},
		{{ID: "a", Label: "A", Parent: "missing"}},
		{{ID: "a", Label: "A", Parent: "a"}},
		{{ID: "root", Label: "Files"}, {ID: "a", Label: "A", Parent: "b"}, {ID: "b", Label: "B", Parent: "a"}},
	} {
		if err := tree.SetNodes(bad); err == nil {
			t.Errorf("accepted %v", bad)
		}
		expectPage(t, tree, 2, 2, 3, "memo")
		if tree.Selected() != "file" || !tree.View().Filtering {
			t.Fatal("invalid edit replaced prior state")
		}
	}
	tree.Filter("")
	expectPage(t, tree, 1, 3, 6, "root", "bin")
}

func TestExpansionAndSiblingOrder(t *testing.T) {
	nodes := forest()
	tree := makeTree(t, nodes, math.MaxInt)
	nodes[1].Label = "changed"
	expectPage(t, tree, 1, 1, 2, "root", "other")
	if tree.Toggle("file") || tree.Toggle("unknown") || tree.Expanded("root") {
		t.Fatal("initial branch state")
	}
	if !tree.Toggle("root") || !tree.Toggle("docs") {
		t.Fatal("disabled branch should expand")
	}
	expectPage(t, tree, 1, 1, 6, "root", "bin", "docs", "file", "memo", "other")
	rows := tree.View().Rows
	if rows[0].Label != "Files" || rows[0].Indent != "pl-[0px]" || !rows[2].Disabled || !rows[2].Expanded || !rows[2].Branch ||
		rows[3].Label != "Résumé" || rows[3].Depth != 2 || rows[3].Indent != "pl-[32px]" || rows[3].Branch {
		t.Fatalf("bad nodes: %+v", rows)
	}
	rows[0].ID = "mutated"
	tree.Toggle("root")
	expectPage(t, tree, 1, 1, 2, "root", "other")
	tree.Toggle("root")
	expectPage(t, tree, 1, 1, 6, "root", "bin", "docs", "file", "memo", "other")
}

func TestSelectionRevealsAncestorsAndSurvivesCollapse(t *testing.T) {
	tree := makeTree(t, forest(), 2)
	if !tree.Select("memo") || tree.Select("docs") || tree.Select("missing") || tree.Selected() != "memo" {
		t.Fatal("invalid selection change")
	}
	expectPage(t, tree, 3, 3, 6, "memo", "other")
	tree.CollapseAll()
	expectPage(t, tree, 1, 1, 2, "root", "other")
	if tree.Selected() != "memo" || tree.Expanded("docs") || tree.Expanded("root") {
		t.Fatal("collapse discarded selection or retained branches")
	}
	tree.ExpandAll()
	tree.GoTo(3)
	if !tree.View().Rows[0].Selected || !tree.Select("") || tree.Selected() != "" {
		t.Fatal("unable to restore and clear hidden selection")
	}
}

func TestFilterTemporaryAncestorExpansion(t *testing.T) {
	tree := makeTree(t, forest(), 3)
	tree.Toggle("root")
	tree.Select("bin")
	tree.GoTo(2)
	tree.Filter("  RÉSUMÉ  ")
	expectPage(t, tree, 1, 1, 3, "root", "docs", "file")
	if !tree.View().Filtering || tree.Selected() != "bin" || !tree.Expanded("docs") || tree.Toggle("root") || tree.Select("other") || tree.Select("docs") {
		t.Fatal("filter altered selection or accepted invalid action")
	}
	tree.CollapseAll()
	expectPage(t, tree, 1, 1, 3, "root", "docs", "file")
	if !tree.Select("file") {
		t.Fatal("cannot select visible result")
	}
	tree.Filter("doc")
	expectPage(t, tree, 1, 1, 2, "root", "docs")
	if !tree.View().Rows[1].Branch || tree.Expanded("docs") {
		t.Fatal("matching parent should exclude unrelated children")
	}
	tree.ExpandAll()
	tree.Filter("none")
	expectPage(t, tree, 1, 1, 0)
	tree.Filter("   ")
	expectPage(t, tree, 1, 2, 4, "root", "bin", "docs")
	if tree.View().Filtering || tree.Expanded("docs") || !tree.Expanded("root") || tree.Selected() != "file" {
		t.Fatal("filter leaked into persistent expansion")
	}
}

func TestFilterIncludesPathsExactlyOnce(t *testing.T) {
	tree := makeTree(t, forest(), 6)
	tree.Filter("m")
	expectPage(t, tree, 1, 1, 4, "root", "docs", "file", "memo")
	if !tree.Move(1) || tree.Selected() != "root" || !tree.Move(1) || tree.Selected() != "file" {
		t.Fatal("navigation outside matches or into a disabled branch")
	}
	tree.Filter("other")
	expectPage(t, tree, 1, 1, 1, "other")
	if tree.Expanded("root") || tree.Expanded("docs") {
		t.Fatal("a previous search path remained expanded")
	}
}

func TestRefreshPreservesOnlyValidState(t *testing.T) {
	tree := makeTree(t, forest(), 2)
	tree.Select("file")
	tree.Filter("memo")
	tree.GoTo(2)
	changed := []node{{ID: "docs", Label: "Documents", Parent: "root"}, {ID: "root", Label: "Files"}, {ID: "file", Parent: "root", Label: "Memo Two"}}
	if err := tree.SetNodes(changed); err != nil {
		t.Fatal(err)
	}
	expectPage(t, tree, 1, 1, 2, "root", "file")
	if tree.Selected() != "file" || !tree.View().Filtering {
		t.Fatal("lost selection or query after reparenting")
	}
	tree.Filter("")
	if !tree.Expanded("root") || tree.Expanded("docs") {
		t.Fatal("lost valid expansion or kept leaf expanded")
	}
	changed[2].Disabled = true
	if err := tree.SetNodes(changed); err != nil {
		t.Fatal(err)
	}
	if tree.Selected() != "" {
		t.Fatal("retained disabled selection")
	}
	tree.Select("root")
	if err := tree.SetNodes(nil); err != nil {
		t.Fatal(err)
	}
	if tree.Selected() != "" || tree.Expanded("root") {
		t.Fatal("removed IDs persisted")
	}
}

func TestMoveSkipsDisabledAndCrossesPages(t *testing.T) {
	tree := makeTree(t, forest(), 2)
	tree.ExpandAll()
	for _, s := range []struct {
		delta    int
		ok       bool
		page     int
		selected string
	}{
		{0, false, 1, ""}, {1, true, 1, "root"}, {-1, false, 1, "root"}, {2, true, 2, "file"},
		{1, true, 3, "memo"}, {math.MinInt, false, 3, "memo"}, {math.MaxInt, false, 3, "memo"}, {-2, true, 1, "bin"},
	} {
		if tree.Move(s.delta) != s.ok || tree.Selected() != s.selected || tree.Page() != s.page {
			t.Fatalf("move %d: page %d id %q", s.delta, tree.Page(), tree.Selected())
		}
	}
	if !tree.GoTo(3) || !tree.Move(-1) || tree.Selected() != "other" {
		t.Fatal("reverse from an unselected page should start at its last row")
	}
	tree.Select("bin")
	tree.Toggle("root")
	if !tree.Move(1) || tree.Selected() != "root" {
		t.Fatal("did not restart with hidden selection")
	}
	tree = makeTree(t, []node{{ID: "x", Label: "X", Disabled: true}, {ID: "y", Label: "Y"}}, 1)
	if !tree.Move(1) || tree.Page() != 2 || tree.Selected() != "y" || tree.Move(-1) {
		t.Fatal("did not skip all-disabled page")
	}
}

func chain(size int) []node {
	nodes := make([]node, size)
	for i := range nodes {
		nodes[i] = node{ID: strconv.Itoa(size - i), Label: "Node"}
		if i+1 < size {
			nodes[i].Parent = strconv.Itoa(size - i - 1)
		}
	}
	return nodes
}

func TestDeepTreeRetainsDepthAndBoundsView(t *testing.T) {
	nodes := chain(10000)
	tree := makeTree(t, nodes, 3)
	if !tree.Select("10000") {
		t.Fatal("deep selection failed")
	}
	expectPage(t, tree, 3334, 3334, 10000, "10000")
	if r := tree.View().Rows[0]; r.Depth != 9999 || r.Indent != "pl-[96px]" {
		t.Fatalf("bad indentation: %+v", r)
	}
	tree.CollapseAll()
	tree.Filter("NODE")
	expectPage(t, tree, 1, 3334, 10000, "1", "2", "3")
	tree.Filter("")
	expectPage(t, tree, 1, 1, 1, "1")
	nodes[len(nodes)-1].Parent = "10000"
	if tree.SetNodes(nodes) == nil {
		t.Fatal("accepted deep cycle")
	}
}

func BenchmarkDeepTree10K(b *testing.B) {
	data := chain(10000)
	b.Run("Load", func(b *testing.B) {
		for b.Loop() {
			_ = makeTree(b, data, 25)
		}
	})
	tree := makeTree(b, data, 25)
	tree.ExpandAll()
	b.Run("View", func(b *testing.B) {
		tree.GoTo(200)
		for b.Loop() {
			_ = tree.View()
		}
	})
	b.Run("Move", func(b *testing.B) {
		tree.Select("5000")
		for b.Loop() {
			tree.Move(1)
			tree.Move(-1)
		}
	})
	b.Run("FilterAllMatches", func(b *testing.B) {
		for b.Loop() {
			tree.Filter("node")
		}
	})
}

func TestPath(t *testing.T) {
	tree := makeTree(t, forest(), 1)
	tree.Filter("other")
	want := []node{forest()[1], forest()[4], forest()[0]}
	got := tree.Path("file")
	if !slices.Equal(got, want) || tree.Path("") != nil || tree.Path("missing") != nil || !slices.Equal(tree.Path("root"), want[:1]) {
		t.Fatal("expected full path even for filtered-out rows", got)
	}
	got[0].Label = "changed"
	if !slices.Equal(tree.Path("file"), want) || tree.Expanded("root") || tree.Selected() != "" || tree.Page() != 1 {
		t.Fatal("path altered tree state")
	}
	want[2].Parent = "root"
	if err := tree.SetNodes(want); err != nil || !slices.Equal(tree.Path("file"), []node{want[0], want[2]}) {
		t.Fatal("did not follow replacement parents")
	}
}

func TestFirstMatch(t *testing.T) {
	tree := makeTree(t, forest(), 1)
	if tree.FirstMatch() != "root" {
		t.Fatal("expected enabled root")
	}
	tree.Filter("  MÉ ")
	if tree.FirstMatch() != "file" || tree.Page() != 1 || tree.Selected() != "" {
		t.Fatal("should return a matching label without selecting any ancestors")
	}
	tree.Filter("documents")
	if tree.FirstMatch() != "" {
		t.Fatal("only disabled label matched")
	}
}
