// Planner is a local draft for one workshop. It never sends invitations.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/choice"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/datepicker"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/form"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type plan struct {
	Date   string   `json:"date"`
	Topic  string   `json:"topic"`
	Room   string   `json:"room"`
	People []string `json:"people"`
}

type screen struct {
	Date                                          datepicker.View
	Room, Topic, People                           choice.View
	DateError, RoomError, TopicError, PeopleError string
	Day, Month, Weekday, Status                   string
	Count                                         int
	Saved, Failed                                 bool
}

type planner struct {
	app                 *tn.App
	file                *localfile.File
	date                *datepicker.Picker
	room, topic, people *choice.Model
	form                *form.Form
	view                screen
}

func main() {
	path := os.Getenv("PLANNER_FILE")
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(dir, "TailNative", "Planner", "meeting.json")
	}
	p, err := newPlanner(path, time.Now().Format(time.DateOnly))
	if err != nil {
		log.Fatal(err)
	}
	if err := p.app.Run(ui, &p.view); err != nil {
		log.Fatal(err)
	}
}

const maxTopic = 32

func validateTopic(value string, all form.Values) string {
	if issue := form.Required("请填写活动主题")(value, all); issue != "" {
		return issue
	}
	if strings.IndexFunc(value, func(r rune) bool { return r < 32 || r == 0xfffe || r == 0xffff }) >= 0 {
		return "主题不能含换行、制表符或控制字符"
	}
	return form.MaxLength(maxTopic, "主题最多 32 个字")(value, all)
}

func newPlanner(path, today string) (*planner, error) {
	f, raw, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	entry := plan{Date: today, Room: "atrium", Topic: "春季选题会", People: []string{"lin", "zhou"}}
	if raw != nil {
		entry = plan{}
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, err
		}
		if entry.Room == "" || len(entry.People) == 0 || validateTopic(entry.Topic, nil) != "" {
			return nil, fmt.Errorf("invalid saved workshop in %s", path)
		}
		if _, err := time.Parse(time.DateOnly, entry.Date); err != nil {
			return nil, err
		}
	}
	expired := entry.Date < today
	if expired {
		entry.Date = ""
	}
	lib := component.Library{widgets.FormField(), widgets.DatePicker(), widgets.ComboBox(), widgets.AutoComplete(), widgets.MultiSelect()}
	p := &planner{app: tn.New("Planner", 1040, 740).MinSize(970, 740).TemplateCompiler(lib.Compile), file: f}
	p.date, err = datepicker.New(datepicker.Config{Value: entry.Date, Today: today, Min: today, FirstDay: time.Monday, MonthFormat: "2006 年 1 月", Weekdays: [7]string{"日", "一", "二", "三", "四", "五", "六"}})
	if err != nil {
		return nil, err
	}
	p.room, err = choice.New(choice.ComboBox, []choice.Option{
		{ID: "atrium", Label: "中庭会客厅", Keywords: "atrium zhongting"},
		{ID: "south", Label: "南窗工作室", Keywords: "south nanchuang"},
		{ID: "library", Label: "阅览室 · 维护中", Disabled: true},
		{ID: "loft", Label: "阁楼放映厅", Keywords: "loft gelou"},
		{ID: "garden", Label: "花园书房", Keywords: "garden huayuan"},
		{ID: "online", Label: "线上会议", Keywords: "online"},
	}, 3, 1)
	if err != nil {
		return nil, err
	}
	p.topic, err = choice.New(choice.AutoComplete, []choice.Option{
		{ID: "spring", Label: "春季选题会", Keywords: "spring"},
		{ID: "photo", Label: "摄影分享会", Keywords: "photo"},
		{ID: "design", Label: "封面设计评审", Keywords: "design"},
		{ID: "weekly", Label: "编辑部周会", Keywords: "weekly"},
		{ID: "route", Label: "采风路线讨论", Keywords: "walk"},
	}, 4, 1)
	if err != nil {
		return nil, err
	}
	p.people, err = choice.New(choice.MultiSelect, []choice.Option{
		{ID: "lin", Label: "林澄", Keywords: "lin 编辑"},
		{ID: "chen", Label: "陈小禾", Keywords: "chen 设计"},
		{ID: "zhou", Label: "周朔", Keywords: "zhou 发行"},
		{ID: "lu", Label: "陆遥", Keywords: "lu 摄影"},
		{ID: "gu", Label: "顾青", Keywords: "gu 制作"},
		{ID: "shen", Label: "沈言", Keywords: "shen 内容"},
	}, 4, 3)
	if err != nil {
		return nil, err
	}
	if err := p.room.SetSelected(entry.Room); err != nil {
		return nil, err
	}
	if err := p.people.SetSelected(entry.People...); err != nil {
		return nil, err
	}
	p.topic.Input(entry.Topic)
	p.topic.Close()
	p.form = form.New(form.Schema{
		"date":   {form.Required("请选择活动日期")},
		"room":   {form.Required("请从列表中选择场地")},
		"topic":  {validateTopic},
		"people": {form.Required("请至少选择一位参与者")},
	}, p.values())
	p.view.Saved = raw != nil && !expired
	if expired {
		p.form.Set("date", "")
		p.view.Status = "上次活动日期已过，请重新选择。"
	}
	p.bind()
	p.refresh()
	return p, nil
}

func (p *planner) values() form.Values {
	return form.Values{"date": p.date.Value(), "topic": p.topic.View().Query, "room": strings.Join(p.room.IDs(), ""), "people": strings.Join(p.people.IDs(), ",")}
}

func (p *planner) refresh() {
	v := &p.view
	v.Date, v.Room, v.Topic, v.People = p.date.View(), p.room.View(), p.topic.View(), p.people.View()
	v.Count = len(v.People.Selected)
	v.DateError, v.RoomError, v.TopicError, v.PeopleError = p.form.Error("date"), p.form.Error("room"), p.form.Error("topic"), p.form.Error("people")
	v.Month, v.Day, v.Weekday = "日期", "—", "待定"
	if d, err := time.Parse(time.DateOnly, v.Date.Value); err == nil {
		v.Month, v.Day = d.Format("2006 年 1 月"), d.Format("02")
		v.Weekday = [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[d.Weekday()]
	}
}

func (p *planner) changed(field string) {
	values := p.values()
	for key, value := range values {
		if key == field || p.form.Value(key) != value {
			p.form.Set(key, value)
		}
	}
	if p.form.Dirty() {
		p.view.Saved = false
	}
	p.view.Status, p.view.Failed = "", false
	p.refresh()
}

func (p *planner) closeOthers(keep *choice.Model) {
	p.date.Close()
	for _, m := range []*choice.Model{p.topic, p.room, p.people} {
		if m != keep && m.IsOpen() {
			m.Close()
		}
	}
}

func (p *planner) save() {
	p.closeOthers(nil)
	defer p.refresh()
	p.view.Saved, p.view.Failed = false, true
	if !p.form.Validate() {
		p.view.Status = "请先修正表单中的提示。"
		return
	}
	record := plan{Date: p.date.Value(), Topic: p.topic.View().Query, Room: p.room.IDs()[0], People: p.people.IDs()}
	raw, err := json.Marshal(record)
	if err == nil {
		err = p.file.Save(raw)
	}
	if err != nil {
		p.view.Status = "保存失败，草稿已保留。请检查本地目录。"
		if errors.Is(err, localfile.ErrConflict) {
			p.view.Status = "文件已被其他窗口修改，未覆盖。请保留当前内容后重新打开。"
		}
		return
	}
	p.form.Reset(p.values())
	p.view.Saved, p.view.Failed = true, false
	p.view.Status = "已保存到本机。再次打开时会恢复这份安排。"
}

func (p *planner) bind() {
	a := p.app
	a.On("dateToggle", func(tn.Event) {
		open := p.date.IsOpen()
		p.closeOthers(nil)
		if !open {
			p.date.Open()
		}
		p.refresh()
	})
	move := func(delta int) tn.Handler {
		return func(e tn.Event) {
			step := delta
			if e.Value == "12" {
				step *= 12
			}
			p.date.Move(step)
			p.refresh()
		}
	}
	a.On("datePrev", move(-1))
	a.On("dateNext", move(1))
	a.On("datePick", func(e tn.Event) {
		if p.date.Select(e.Value) {
			p.changed("date")
		}
	})
	a.On("dateToday", func(tn.Event) { p.date.Today(); p.changed("date") })
	a.On("dateClear", func(tn.Event) { p.date.Clear(); p.changed("date") })
	query := func(m *choice.Model) tn.Handler {
		return func(e tn.Event) {
			p.closeOthers(m)
			m.Input(e.Value)
			p.changed("")
			a.Update()
		}
	}
	action := func(m *choice.Model) tn.Handler {
		return func(e tn.Event) {
			p.closeOthers(m)
			m.Action(e.Value)
			p.changed("")
		}
	}
	a.On("topicQuery", query(p.topic))
	a.On("roomQuery", query(p.room))
	a.On("peopleQuery", query(p.people))
	a.On("topicAction", action(p.topic))
	a.On("roomAction", action(p.room))
	a.On("peopleAction", action(p.people))
	a.On("pick", func(e tn.Event) {
		if m := p.openList(); m != nil && m.Choose(e.Value) {
			p.changed("")
		}
	})
	keys := func(key string) tn.Handler {
		return func(tn.Event) {
			if m := p.openList(); m != nil {
				m.Action(key)
				p.changed("")
			}
		}
	}
	// Only the topic editor remains mounted when its list is closed.
	// A key from that editor must never commit another field's suggestion.
	topicKey := func(key string) tn.Handler {
		return func(tn.Event) {
			p.closeOthers(p.topic)
			p.topic.Action(key)
			p.changed("")
		}
	}
	a.On("topicUp", topicKey("up"))
	a.On("topicDown", topicKey("down"))
	a.On("topicSubmit", topicKey("submit"))
	a.On("up", keys("up"))
	a.On("down", keys("down"))
	a.On("submit", keys("submit"))
	closePanels := func(tn.Event) { p.closeOthers(nil); p.refresh() }
	a.On("escape", closePanels)
	open := func() bool { return p.openList() != nil }
	a.OnKeyWhen("up", open, keys("up"))
	a.OnKeyWhen("down", open, keys("down"))
	a.OnKeyWhen("enter", open, keys("submit"))
	a.OnKeyWhen("escape", func() bool { return open() || p.date.IsOpen() }, closePanels)
	a.On("save", func(tn.Event) { p.save() })
	a.On("reset", func(tn.Event) {
		p.closeOthers(nil)
		p.date.Clear()
		p.room.Clear()
		p.topic.Clear()
		p.people.Clear()
		p.form.Reset(p.values())
		p.view.Saved, p.view.Failed = false, false
		p.view.Status = "表单已清空，已保存的文件保持不变。"
		p.refresh()
	})
}

func (p *planner) openList() *choice.Model {
	for _, m := range []*choice.Model{p.room, p.topic, p.people} {
		if m.IsOpen() {
			return m
		}
	}
	return nil
}
