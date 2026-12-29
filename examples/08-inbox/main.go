// Inbox is an offline mailbox with sample messages. All edits are in memory.
package main

import (
	_ "embed"
	"log"
	"time"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/overlay"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type message struct {
	ID, Title, From, Team, Time, Summary, Detail, Next string
	Unread, Pinned, Archived, Selected                 bool
}

type inbox struct {
	overlay.State
	app             *tn.App
	messages        []message
	Rows            []*message
	Active          *message
	Filter, Heading string
	Unread          int
	Undo            *message
}

func main() {
	b := newInbox()
	defer b.ClearToast()
	if err := b.app.Run(ui, b); err != nil {
		log.Fatal(err)
	}
}

func newInbox() *inbox {
	lib := component.Library{widgets.Dialog(), widgets.Toast(), widgets.Popover(), widgets.ContextMenu()}
	b := &inbox{
		app: tn.New("Inbox", 1024, 680).MinSize(918, 640).TemplateCompiler(lib.Compile),
		messages: []message{
			{ID: "brief", Title: "秋季特刊的封面提案", From: "林澄", Team: "编辑部", Time: "10:32", Unread: true, Summary: "想请你从两组封面里选一个方向，我们周五送印。", Detail: "第一组用清晨的街景做满版照片，第二组把手绘地图印在折页上。地图标出了这次走访的七家小店，读者可以沿着路线散步。", Next: "周四前确定封面和折页用纸，给印厂留一天打样。"},
			{ID: "audit", Title: "街区访谈 · 第二轮校对", From: "沈言", Team: "内容组", Time: "09:46", Unread: true, Summary: "逐字稿的第二轮校对完成了。", Detail: "几位店主都确认了引文。旧书店搬迁的年份还需要和街道档案核对，照片的拍摄日期已经补齐。", Next: "核对开店年份，确认照片说明。"},
			{ID: "print", Title: "印刷打样已送达", From: "顾青", Team: "制作组", Time: "09:15", Unread: true, Summary: "两种纸张的样张放在工作室长桌上。", Detail: "自然白的纸面保留了照片里的暖色，亮白的纸面让细小的地图标记更清楚。两版用了相同的墨量。", Next: "在窗边对比色彩，再确认最终用纸。"},
			{ID: "walk", Title: "周末采风路线", From: "陆遥", Team: "摄影组", Time: "昨天", Summary: "这周从河边出发，沿旧铁路一直走到车站。", Detail: "约好上午九点在桥头会合。沿路的长椅和候车室可以作为拍摄点，下午去拜访修表铺。", Next: "出发前检查电池和录音设备。"},
			{ID: "index", Title: "独立书店清单", From: "周朔", Team: "发行组", Time: "周一", Summary: "本期新增三家寄售书店。", Detail: "东街和码头的两家书店可以在发刊日同步上架，北区书店会把刊物放进月底的主题书展。", Next: "按店铺确认寄售数量和收货地点。"},
		},
	}
	b.refresh("all", "brief")
	b.bind()
	return b
}

func (b *inbox) refresh(filter, id string) {
	b.Filter = filter
	b.Heading = map[string]string{"all": "全部来信", "unread": "未读来信", "archived": "已归档"}[filter]
	b.Active = nil
	b.Unread = 0
	b.Rows = b.Rows[:0]
	for i := range b.messages {
		m := &b.messages[i]
		m.Selected = false
		if m.Unread && !m.Archived {
			b.Unread++
		}
	}
	for _, pin := range []bool{true, false} {
		for i := range b.messages {
			m := &b.messages[i]
			if m.Pinned != pin || m.Archived != (filter == "archived") || filter == "unread" && !m.Unread {
				continue
			}
			b.Rows = append(b.Rows, m)
			if m.ID == id || b.Active == nil {
				b.Active = m
			}
		}
	}
	if b.Active != nil {
		b.Active.Selected = true
	}
}

func (b *inbox) selectRow(id string) bool {
	for _, m := range b.Rows {
		if m.ID == id {
			b.Active.Selected = false
			b.Active = m
			m.Selected = true
			b.Dismiss()
			return true
		}
	}
	return false
}

func (b *inbox) menu(anchor string) {
	m := b.Active
	if m == nil {
		return
	}
	read, pin, archive := "标为已读", "置顶来信", "归档…"
	if !m.Unread {
		read = "标为未读"
	}
	if m.Pinned {
		pin = "取消置顶"
	}
	if m.Archived {
		archive = "移回收件箱"
	}
	err := b.OpenMenu(anchor, []overlay.Item{
		{ID: "read", Label: read},
		{ID: "pin", Label: pin, Disabled: m.Archived},
		{ID: "archive", Label: archive, Danger: !m.Archived},
	})
	if err != nil {
		log.Print(err)
	}
}

func (b *inbox) notice(text string, undo *message) {
	b.Undo = undo
	b.Notify(text, 6*time.Second, b.app.Dispatch)
}

func (b *inbox) archive() {
	if b.Active == nil {
		return
	}
	b.Dismiss()
	if !b.Active.Archived {
		b.OpenDialog()
		return
	}
	b.Active.Archived = false
	b.refresh(b.Filter, "")
	b.notice("来信已移回收件箱", nil)
}

func (b *inbox) choose(id string) {
	if !b.Choose(id) {
		return
	}
	m := b.Active
	switch id {
	case "read":
		m.Unread = !m.Unread
		if m.Unread {
			b.notice("已标为未读", nil)
		} else {
			b.notice("已标为已读", nil)
		}
	case "pin":
		m.Pinned = !m.Pinned
		if m.Pinned {
			b.notice("来信已置顶", nil)
		} else {
			b.notice("已取消置顶", nil)
		}
	case "archive":
		b.archive()
		return
	}
	b.refresh(b.Filter, m.ID)
}

func (b *inbox) bind() {
	a := b.app
	a.On("select", func(e tn.Event) { b.selectRow(e.Value) })
	a.On("context", func(e tn.Event) {
		if b.selectRow(e.Value) {
			b.menu("row-" + e.Value)
		}
	})
	a.On("more", func(tn.Event) {
		if b.Menu {
			b.Dismiss()
		} else {
			b.menu("more")
		}
	})
	a.On("choose", func(e tn.Event) { b.choose(e.Value) })
	a.On("filters", func(tn.Event) {
		if b.Popover {
			b.Dismiss()
		} else {
			b.OpenPopover("filter")
		}
	})
	a.On("filter", func(e tn.Event) { b.Dismiss(); b.refresh(e.Value, "") })
	a.On("dismiss", func(tn.Event) { b.Dismiss() })
	a.On("archive", func(tn.Event) { b.archive() })
	a.On("confirm", func(tn.Event) {
		if !b.Dialog || b.Active == nil {
			return
		}
		m := b.Active
		m.Archived = true
		b.Dismiss()
		b.refresh(b.Filter, "")
		b.notice("来信已归档", m)
	})
	a.On("undo", func(tn.Event) {
		if b.Toast == "" || b.Undo == nil {
			return
		}
		b.Undo.Archived = false
		b.Dismiss()
		b.refresh("all", b.Undo.ID)
		b.notice("已撤销归档", nil)
	})
	a.On("clear", func(tn.Event) { b.ClearToast() })
	a.OnKeyWhen("escape", func() bool { return b.Dialog || b.Menu || b.Popover || b.Toast != "" }, func(tn.Event) {
		if !b.Dismiss() {
			b.ClearToast()
		}
	})
	menuOpen := func() bool { return b.Menu }
	a.OnKeyWhen("up", menuOpen, func(tn.Event) { b.Move(-1) })
	a.OnKeyWhen("down", menuOpen, func(tn.Event) { b.Move(1) })
	a.OnKeyWhen("enter", menuOpen, func(tn.Event) { b.choose(b.Current()) })
	a.OnKeyWhen("m", func() bool { return !b.Dialog && b.Active != nil }, func(tn.Event) { b.menu("more") })
}
