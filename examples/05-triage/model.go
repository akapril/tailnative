package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/akapril/tailnative/action"
)

type Item struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Notes    string `json:"notes"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

type Board struct {
	NextID int    `json:"nextId"`
	Items  []Item `json:"items"`
}

type command = action.Call[Item]
type session = action.Session[Board, Item]

var statuses = map[string]string{"inbox": "待处理", "doing": "进行中", "done": "已完成"}
var priorities = map[string]string{"high": "高", "normal": "中", "low": "低"}

func validText(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 32 && r != '\n' && r != '\t' && r != '\r' || r == 0xfffe || r == 0xffff {
			return false
		}
	}
	return true
}

func validateItem(i Item) error {
	switch {
	case i.ID <= 0:
		return fmt.Errorf("无效的任务编号 %d", i.ID)
	case strings.TrimSpace(i.Title) == "" || !validText(i.Title) || strings.ContainsAny(i.Title, "\r\n\t") || utf8.RuneCountInString(i.Title) > 120:
		return fmt.Errorf("标题需为 1–120 个字符的单行文字")
	case !validText(i.Notes) || utf8.RuneCountInString(i.Notes) > 8000:
		return fmt.Errorf("备注需为有效文字，最多 8000 个字符")
	case statuses[i.Status] == "":
		return fmt.Errorf("无效的任务状态 %q", i.Status)
	case priorities[i.Priority] == "":
		return fmt.Errorf("无效的优先级 %q", i.Priority)
	}
	return nil
}

func validateBoard(b Board) error {
	if b.NextID < 1 {
		return fmt.Errorf("invalid nextId")
	}
	ids := make(map[int]bool, len(b.Items))
	for _, i := range b.Items {
		if err := validateItem(i); err != nil {
			return err
		}
		if ids[i.ID] || i.ID >= b.NextID {
			return fmt.Errorf("invalid or duplicate id %d", i.ID)
		}
		ids[i.ID] = true
	}
	return nil
}

func (b Board) index(id int) int {
	return slices.IndexFunc(b.Items, func(i Item) bool { return i.ID == id })
}

func (b Board) get(id int) (Item, bool) {
	if k := b.index(id); k >= 0 {
		return b.Items[k], true
	}
	return Item{}, false
}

func newSession(initial Board, save func(Board) error) *session {
	s := action.New[Board, Item](initial, func(b Board) Board { b.Items = slices.Clone(b.Items); return b }, save, 32)
	for _, name := range []string{"add", "edit", "move", "remove"} {
		if err := s.Register(name, func(b *Board, i Item) error { return b.change(name, i) }); err != nil {
			panic(err)
		}
	}
	return s
}

// All mutation paths, including the CLI and the preview pane, use these rules.
func (b *Board) change(name string, i Item) error {
	if name == "add" {
		if i.ID != 0 || b.NextID == int(^uint(0)>>1) {
			return fmt.Errorf("新增任务的编号由工作台分配")
		}
		i.ID = b.NextID
		if i.Status == "" {
			i.Status = "inbox"
		}
		if i.Priority == "" {
			i.Priority = "normal"
		}
	} else {
		k := b.index(i.ID)
		if k < 0 {
			return fmt.Errorf("找不到任务 #%d", i.ID)
		}
		switch name {
		case "remove":
			if i != (Item{ID: i.ID}) {
				return fmt.Errorf("删除操作只能指定任务编号")
			}
			b.Items = slices.Delete(b.Items, k, k+1)
			return nil
		case "move":
			if i != (Item{ID: i.ID, Status: i.Status}) {
				return fmt.Errorf("移动操作只能指定任务编号和状态")
			}
			if statuses[i.Status] == "" {
				return fmt.Errorf("无效的任务状态 %q", i.Status)
			}
			b.Items[k].Status = i.Status
			return nil
		case "edit":
			if err := validateItem(i); err != nil {
				return err
			}
			b.Items[k] = i
			return nil
		default:
			return fmt.Errorf("unknown operation %q", name)
		}
	}
	if err := validateItem(i); err != nil {
		return err
	}
	b.NextID++
	b.Items = append(b.Items, i)
	return nil
}

func sample() []command {
	rows := []Item{
		{Title: "核对离线缓存的过期策略", Notes: "确认断网时仍可读，联网后只刷新过期记录。", Status: "done", Priority: "normal"},
		{Title: "整理发布说明与变更记录", Notes: "标注数据格式变化，补充升级步骤。", Status: "inbox", Priority: "low"},
		{Title: "更新移动端首屏截图", Notes: "浅色与深色模式各一张。", Status: "done", Priority: "low"},
		{Title: "检查深色模式下的文字对比度", Notes: "重点检查禁用态按钮和表格的次要信息。", Status: "inbox", Priority: "normal"},
		{Title: "精简首次启动的引导流程", Notes: "保留工作区选择和常用快捷键说明。", Status: "doing", Priority: "normal"},
		{Title: "回归多窗口切换时的输入焦点", Notes: "覆盖中文输入法、长文本编辑和切回主窗口。", Status: "inbox", Priority: "high"},
		{Title: "验证离线编辑与冲突恢复", Notes: "在两台设备上修改同一条任务，确认离线内容不会被覆盖。\n\n检查项\n• 保留本地草稿\n• 显示冲突提示\n• 重新加载后核对内容", Status: "doing", Priority: "high"},
	}
	out := make([]command, len(rows))
	for k, i := range rows {
		out[k] = command{Name: "add", Args: i}
	}
	return out
}
