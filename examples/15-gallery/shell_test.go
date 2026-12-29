package main

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
)

func TestGalleryShell(t *testing.T) {
	g, h := galleryForTest(t, "ui-app-shell")
	show := func(tag string) {
		t.Helper()
		g.selectTag("ui-" + tag)
		if err := h.Render(); err != nil {
			t.Fatal(tag, err)
		}
	}
	click := func(id string) {
		t.Helper()
		if err := h.Send("sh-"+id, "click", tn.Event{}); err != nil {
			t.Fatal(id, err)
		}
	}
	drop := func(from, to string) {
		t.Helper()
		if err := h.Drop("sh-"+from, "sh-"+to); err != nil {
			t.Fatal(err)
		}
	}
	check := func(id, want string) {
		t.Helper()
		n := h.Find("sh-" + id)
		if n == nil || n.W <= 0 || n.H <= 0 || !strings.Contains(n.Text, want) {
			t.Fatalf("%s: expected visible %q, got %+v", id, want, n)
		}
	}
	click("next")
	check("heading", "灯塔上的风")
	click("pier")
	check("heading", "第一班渡轮")

	show("sidebar")
	click("side-item-tower")
	check("page", "白色灯塔")
	click("side-toggle")
	if h.Find("sh-side-title") != nil {
		t.Fatal("sidebar remains expanded")
	}
	check("side-item-market", "市集")
	click("side-item-market")
	check("page", "周末市集")

	show("breadcrumb")
	click("path-item-home")
	check("path-current", "旅行手册")
	click("jump")
	check("path-current", "周末市集")

	show("toolbar")
	click("tools-action-night")
	check("time", "夜航")
	click("tools-action-legend")
	if h.Find("sh-start") != nil {
		t.Fatal("legend remains visible")
	}
	click("tools-action-legend")
	check("start", "北岸码头")

	show("split-pane")
	if err := h.Send("sh-panels-divider", "drag", tn.Event{Value: "310"}); err != nil {
		t.Fatal(err)
	}
	check("size", "310 pt")
	if n := h.Find("sh-panels-first"); n == nil || n.W != 310 {
		t.Fatalf("unexpected first panel %+v", n)
	}
	click("restore")
	check("size", "280 pt")

	show("drag-handle")
	drop("grip", "handle-zone")
	check("cover-title", "黎明的码头.jpg")
	click("remove")
	check("cover-title", "将照片拖到这里")
	click("cover")
	check("cover-title", "黎明的码头.jpg")

	show("drop-target")
	drop("picture", "zone")
	check("index-photo", "黎明的码头.jpg")
	drop("picture", "front")
	check("index-photo", "拖到这里")
	check("front-photo", "黎明的码头.jpg")
	click("index")
	check("index-photo", "黎明的码头.jpg")

	show("sortable-list")
	drop("list-drag-pier", "list-row-market")
	check("position-pier", "第 3 站")
	click("list-up-pier")
	check("position-pier", "第 2 站")
	click("list-select-tower")
	check("current", "白色灯塔")
}
