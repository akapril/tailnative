package main

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
)

func TestCollectionControls(t *testing.T) {
	for _, test := range []struct {
		tag      string
		actions  []string
		id, want string
	}{
		{"data-table", []string{"table-sort-seats", "table-all", "table-next", "table-open-chengdu"}, "detail", "成都"},
		{"tree-view", []string{"tree-toggle-west", "tree-select-chengdu"}, "path", "成都"},
		{"tabs", []string{"tabs-activate-suzhou", "tabs-close-suzhou", "tabs-activate-shanghai"}, "tour", "街巷摄影"},
		{"virtual-list", []string{"list scroll 4400", "pin-100"}, "pinned", "0101"},
		{"pagination", []string{"pages-next", "pages-jump submit 21"}, "page-error", "1 到 20"},
		{"date-picker", []string{"date", "date-next", "date-today"}, "date-value", "-"},
		{"tree-select", []string{"category", "category-toggle-east", "category-opt-suzhou"}, "category-value", "苏州"},
		{"cascader", []string{"area", "area-opt-east", "area-back", "area-opt-west", "area-opt-chengdu"}, "area-value", "成都"},
		{"combo-box", []string{"combo", "combo-query change su", "combo-opt-suzhou"}, "combo-value", "苏州"},
		{"auto-complete", []string{"auto change hang", "auto-opt-hangzhou", "auto change 大理"}, "auto-value", "大理"},
		{"multi-select", []string{"multi", "multi-opt-suzhou", "multi-opt-hangzhou", "multi-opt-shanghai", "multi-opt-suzhou", "multi-close"}, "multi-value", "杭州、上海"},
		{"form-field", []string{"validate", "name change 小陈", "count change 12", "count change 4", "validate"}, "confirm", "校验通过"},
	} {
		t.Run(test.tag, func(t *testing.T) {
			_, h := galleryForTest(t, "ui-"+test.tag)
			for _, action := range test.actions {
				parts := strings.Fields(action)
				event, value := "click", ""
				if len(parts) == 3 {
					event, value = parts[1], parts[2]
				}
				if err := h.Send("ls-"+parts[0], event, tn.Event{Value: value}); err != nil {
					t.Fatal(action, err)
				}
			}
			n := h.Find("ls-" + test.id)
			if n == nil || !strings.Contains(n.Text, test.want) {
				t.Fatalf("expected %q in %q, got %+v", test.want, test.id, n)
			}
		})
	}
}

func TestCollectionResetKeepsBindings(t *testing.T) {
	g, h := galleryForTest(t, "ui-form-field")
	for i := 0; i < 2; i++ {
		if err := h.Send("ls-validate", "click", tn.Event{}); err != nil {
			t.Fatal(err)
		}
		if g.Lists.NameError == "" || g.Lists.Confirmation != "" {
			t.Fatal("empty submission accepted")
		}
		if err := h.Send("ls-name", "change", tn.Event{Value: "小陈"}); err != nil {
			t.Fatal(err)
		}
		if g.Lists.NameError != "" || g.Lists.Name != "小陈" {
			t.Fatal("draft failed to recover")
		}
		g.Lists.reset()
		if err := h.Render(); err != nil {
			t.Fatal(err)
		}
	}
}
