package main

import (
	tn "github.com/akapril/tailnative"
	"testing"
)

func openInbox(t *testing.T, dark bool) (*inbox, *tn.Headless) {
	t.Helper()
	b := newInbox()
	t.Cleanup(b.ClearToast)
	h, err := b.app.Headless(ui, b, dark)
	if err != nil {
		t.Fatal(err)
	}
	return b, h
}
func click(t *testing.T, h *tn.Headless, id string) {
	t.Helper()
	if err := h.Send(id, "click", tn.Event{}); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveIntentAndUndo(t *testing.T) {
	for _, dark := range []bool{false, true} {
		b, h := openInbox(t, dark)
		orig := h.Find("row-audit")
		if err := h.Send("row-audit", "contextmenu", tn.Event{Value: "print"}); err != nil {
			t.Fatal(err)
		}
		if b.Active.ID != "audit" || h.Find("actions").Anchor != "row-audit" || h.Find("row-audit").Y != orig.Y {
			t.Fatal("menu target or layout")
		}
		click(t, h, "actions-item-archive")
		if h.Find("row-brief") != nil || h.Find("more") != nil || h.Find("actions") != nil || !b.Dialog {
			t.Fatal("modal background enabled")
		}
		click(t, h, "ask-cancel")
		if h.Find("row-audit") == nil || b.Toast != "" {
			t.Fatal("cancel changed mailbox")
		}
		click(t, h, "more")
		click(t, h, "actions-item-archive")
		click(t, h, "ask-confirm")
		if h.Find("row-audit") != nil || h.Find("undo") == nil || b.Active.ID == "audit" {
			t.Fatal("archive failed")
		}
		click(t, h, "undo")
		if h.Find("row-audit") == nil || b.Active.ID != "audit" || h.Find("undo") != nil {
			t.Fatal("undo not single-use")
		}
		click(t, h, "tip-close")
		if h.Find("tip") != nil {
			t.Fatal("toast stayed")
		}
	}
}

func TestFilterAndMenu(t *testing.T) {
	b, h := openInbox(t, false)
	click(t, h, "filter")
	if h.Find("filters") == nil || h.Find("filters").Anchor != "filter" {
		t.Fatal("no anchored filters")
	}
	click(t, h, "filters-close")
	click(t, h, "filter")
	click(t, h, "filter-all")
	click(t, h, "row-print")
	click(t, h, "more")
	click(t, h, "actions-item-pin")
	if b.Rows[0].ID != "print" || !b.Active.Pinned || h.Find("actions") != nil {
		t.Fatal("pin did not reorder list")
	}
	click(t, h, "more")
	click(t, h, "actions-item-read")
	if b.Active.Unread {
		t.Fatal("item still unread")
	}
	click(t, h, "filter")
	click(t, h, "filter-unread")
	if h.Find("row-print") != nil || h.Find("filters") != nil {
		t.Fatal("filter failed")
	}
	for b.Active != nil {
		click(t, h, "more")
		click(t, h, "actions-item-read")
	}
	if h.Find("empty") == nil || h.Find("more") != nil {
		t.Fatal("empty selection")
	}
	click(t, h, "filter")
	click(t, h, "filter-all")
	click(t, h, "archive")
	click(t, h, "ask-confirm")
	click(t, h, "filter")
	click(t, h, "filter-archived")
	if b.Active == nil || !b.Active.Archived {
		t.Fatal("cannot revisit archive")
	}
	click(t, h, "more")
	click(t, h, "actions-item-archive")
	if b.Active != nil {
		t.Fatal("restore failed")
	}
}

func TestDialogKeepsPageGeometry(t *testing.T) {
	b, h := openInbox(t, false)
	base := h.Root().Children[1]
	click(t, h, "archive")
	bg := h.Root().Children[1]
	if !b.Dialog || !bg.Style.HasOpacity || bg.Style.Opacity >= 1 || base.H != bg.H || base.Y != bg.Y {
		t.Fatal("expected a dimmed, stationary background")
	}
	click(t, h, "ask-cancel")
	if h.Root().Children[1].Style.HasOpacity {
		t.Fatal("dimmed after cancel")
	}
}
