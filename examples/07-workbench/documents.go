package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/akapril/tailnative/examples/internal/localfile"
)

// The catalog is trusted application data. The file name comes from its ID,
// never from user input or an event payload.
type document struct {
	id, parent, title, initial string
}

var catalog = []document{
	{"project", "", "项目手册", "在这里整理项目范围、里程碑和讨论记录。\n\n点击左侧的加号或减号即可展开和收起目录。"},
	{"brief", "project", "项目简报", `目标

让团队能够离线查阅项目资料，并在多份文档之间自由切换。

本周重点

01    整理访谈笔记，补齐关键场景。
02    确定首版范围，标注待验证的假设。
03    走查桌面端交互，整理发布清单。

协作约定

每份记录只讨论一个主题。在这里直接编辑，点击「保存」写入本地文件。`},
	{"plan", "project", "里程碑", "第 1 周    用户访谈与需求梳理\n第 2 周    制作首版交互原型\n第 3 周    可用性测试与改进\n第 4 周    发布前检查"},
	{"notes", "project", "会议纪要", "本周例会\n\n参会人\n\n主要结论\n\n待办事项\n\n下次复盘"},
	{"design", "", "产品设计", "从使用场景出发，记录取舍与测试结果。\n\n设计评审时同步更新这里的结论。"},
	{"research", "design", "用户研究", "研究问题\n\n用户如何在多份文档中找回工作进度？\n\n观察要点\n\n记录查找路径、切换次数和遇到的困难。"},
	{"interviews", "research", "访谈提纲", "1. 上一次整理项目资料时，你从哪里开始？\n2. 哪个步骤花的时间最长？\n3. 如何判断修改已经保存？"},
	{"prototype", "design", "交互原型", "主流程\n\n查找文档 → 打开多个标签 → 分别编辑 → 逐个保存\n\n边界情况\n\n没有搜索结果、文档冲突、窗口变窄。"},
	{"guide", "design", "视觉规范", "排版\n\n标题与正文采用系统字体。\n\n颜色\n\n在明暗主题中分别检查当前选中项和错误提示。"},
	{"release", "", "版本发布", "发布前核对测试范围、反馈入口和回退方案。"},
	{"checklist", "release", "验收清单", "□ 检查离线启动\n□ 检查未保存提示\n□ 检查深色外观\n□ 检查文件冲突"},
	{"log", "release", "更新日志", "新增功能\n\n问题修复\n\n已知限制"},
	{"review", "release", "发布复盘", "哪些目标已经达成？\n\n哪些假设需要重新验证？\n\n下一步由谁负责？"},
}

type draft struct {
	file        *localfile.File
	saved, body string
}

func (d document) load(dir string) (*draft, error) {
	f, b, err := localfile.Read(filepath.Join(dir, d.id+".md"))
	if err != nil {
		return nil, err
	}
	text := d.initial
	if b != nil {
		text = string(b)
		if !utf8.ValidString(text) || strings.IndexFunc(text, invalidCharacter) >= 0 {
			return nil, fmt.Errorf("文档包含无法显示的字符")
		}
	}
	return &draft{file: f, saved: text, body: text}, nil
}

// Native templates use XML character rules even for escaped text.
func invalidCharacter(r rune) bool {
	return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xfffe || r == 0xffff
}
