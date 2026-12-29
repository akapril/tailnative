package main

import "strings"

type entry struct {
	Tag, Name, Title, Hint, Doc string
}

// Each page is one related set of examples. Search spans all pages.
var pages = [][]entry{
	{
		{"ui-chart", "Chart", "数据图表", "切换图表类型，点击数据点查看当日的客流量。", "chart"},
		{"ui-node-editor", "NodeEditor", "节点编辑", "移动流程节点，试试拖放或点击空位，再撤销变更。", "nodeeditor"},
		{"ui-graph", "Graph", "关系网络", "点选节点，查看它和其他环节的连接。", "graph"},
		{"ui-diagram", "Diagram", "流程图", "点击流程节点查看前后环节。", "graph"},
		{"ui-canvas", "Canvas", "原生画布", "切换天空配色，观察原生绘图指令重绘海港。", "canvas"},
		{"ui-rich-text", "RichText", "富文本", "阅读多种样式的文本，点击文内链接。", "richtext"},
		{"ui-markdown", "Markdown", "文稿预览", "修改文稿，观察标题、列表与引用的排版。", "richtext"},
		{"ui-code-editor", "CodeEditor", "代码编辑", "编辑 Go 源码，试试查找和语法高亮预览。", "codeeditor"},
	}, {
		{"ui-data-table", "DataTable", "数据表格", "点击表头排序、勾选记录或翻页。", "datatable"},
		{"ui-tree-view", "TreeView", "树形视图", "展开层级并选择城市，检查路径。", "navigation"},
		{"ui-tabs", "Tabs", "标签页", "切换和关闭标签页，观察当前选择。", "navigation"},
		{"ui-virtual-list", "VirtualList", "虚拟列表", "滚动浏览一千条记录，观察列表如何更新。", "virtuallist"},
		{"ui-pagination", "Pagination", "分页导航", "点击页码或跳到指定页面。", "pagination"},
		{"ui-form-field", "FormField", "表单校验", "修改报名信息并提交，检查字段的错误提示。", "form"},
	}, {
		{"ui-date-picker", "DatePicker", "日期选择", "切换月份，选择新的出发日期。", "datepicker"},
		{"ui-combo-box", "ComboBox", "组合框", "输入关键词并从候选项中选择城市。", "choice"},
		{"ui-auto-complete", "AutoComplete", "自动补全", "输入城市名并查看匹配的建议。", "choice"},
		{"ui-multi-select", "MultiSelect", "多项选择", "选择多个目的地，再移除其中一项。", "choice"},
		{"ui-tree-select", "TreeSelect", "树形选择", "展开区域层级并选取目的地。", "hierarchy"},
		{"ui-cascader", "Cascader", "级联选择", "逐级浏览区域并选择城市。", "hierarchy"},
	}, {
		{"ui-app-shell", "AppShell", "应用布局", "切换工作区，观察各区域如何协作。", "shell"},
		{"ui-sidebar", "Sidebar", "侧边栏", "点击侧边导航，切换当前内容。", "sidebar"},
		{"ui-breadcrumb", "Breadcrumb", "面包屑", "点击上级路径，返回相应位置。", "sidebar"},
		{"ui-toolbar", "Toolbar", "工具栏", "点击工具按钮，查看当前操作。", "shell"},
		{"ui-split-pane", "SplitPane", "分栏布局", "拖动分隔条，调整两侧区域的比例。", "splitpane"},
		{"ui-drag-handle", "DragHandle", "拖动手柄", "从手柄发起拖动，或使用点击操作。", "dragdrop"},
		{"ui-drop-target", "DropTarget", "放置目标", "把条目送到目标区域。", "dragdrop"},
		{"ui-sortable-list", "SortableList", "排序列表", "调整列表顺序，观察移动后的结果。", "dragdrop"},
	}, {
		{"ui-dialog", "Dialog", "对话框", "打开确认窗口，取消或确认归档。", "overlays"},
		{"ui-toast", "Toast", "轻提示", "归档一份草稿，点击提示中的撤销。", "overlays"},
		{"ui-popover", "Popover", "气泡面板", "打开按钮旁的面板，为手记设置颜色。", "overlays"},
		{"ui-context-menu", "ContextMenu", "上下文菜单", "右键或点击操作按钮，选择一项命令。", "overlays"},
		{"ui-command-palette", "CommandPalette", "命令面板", "输入组件名称，按方向键和回车快速跳转。", "commands"},
	}, {
		{"ui-badge", "Badge", "状态徽标", "改变审核状态，比较不同色调的徽标。", "components"},
		{"ui-field", "Field", "字段", "输入标题，查看字段与内容如何同步。", "components"},
		{"ui-search", "Search", "搜索框", "输入关键词，按回车或点击搜索查找手记。", "components"},
		{"ui-pager", "Pager", "翻页器", "用前后箭头翻阅手记，首尾页会禁用对应按钮。", "components"},
		{"ui-empty-state", "EmptyState", "空状态", "从空列表创建第一份草稿。", "components"},
	},
}

var sections = []string{"图文", "数据", "选择", "布局", "浮层", "基础"}

func findEntry(tag string) (entry, int) {
	for i, group := range pages {
		for _, item := range group {
			if item.Tag == tag {
				return item, i
			}
		}
	}
	return entry{}, -1
}

// The examples use flat, consistently formatted component calls. Extract
// from the embedded source before expansion, never from user input.
func snippet(src, tag string) string {
	start := strings.Index(src, "<"+tag+" ")
	if start < 0 {
		return ""
	}
	src = src[start:]
	end := strings.IndexByte(src, '>')
	if end < 1 {
		return ""
	}
	if src[end-1] == '/' {
		return src[:end+1]
	}
	closeTag := "</" + tag + ">"
	if i := strings.Index(src, closeTag); i >= 0 {
		return src[:i+len(closeTag)]
	}
	return ""
}
