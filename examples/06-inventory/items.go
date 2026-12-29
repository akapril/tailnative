package main

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/form"
)

type item struct {
	ID, Name               string
	Stock, Reserved, Limit int
}

func (r item) available() int { return r.Stock - r.Reserved }
func (r item) low() bool      { return r.available() <= r.Limit }
func (r item) values() form.Values {
	return form.Values{"name": r.Name, "stock": strconv.Itoa(r.Stock), "reserved": strconv.Itoa(r.Reserved), "limit": strconv.Itoa(r.Limit)}
}

func sampleItems() []item {
	names := []string{"便携固态硬盘", "无线机械键盘", "桌面扩展坞", "降噪耳机", "编织数据线", "磁吸充电器", "双屏支架", "蓝牙鼠标", "便携读卡器", "折叠支架"}
	colors := []string{"岩灰", "米白", "深蓝", "松绿", "琥珀"}
	rows := make([]item, 10000)
	for i := range rows {
		r := item{
			ID:    fmt.Sprintf("WH-%05d", i+1),
			Name:  fmt.Sprintf("%s · %s %02d", names[i%10], colors[(i/10+i)%5], i/50+1),
			Stock: (i*67 + 83) % 251, Limit: 15 + i%13,
		}
		r.Reserved = (i*11 + 17) % min(42, r.Stock+1)
		rows[i] = r
	}
	return rows
}

func columns() []datatable.Column[item] {
	return []datatable.Column[item]{
		{Key: "id", Title: "商品编号", Width: 104, Text: func(r item) string { return r.ID }, Compare: func(a, b item) int { return cmp.Compare(a.ID, b.ID) }, Class: func(item) string { return "font-mono text-xs text-slate-500 dark:text-slate-300" }},
		{Key: "name", Title: "商品名称", Text: func(r item) string { return r.Name }, Compare: func(a, b item) int { return cmp.Compare(a.Name, b.Name) }, Class: func(item) string { return "font-medium" }},
		quantity("stock", "在库", func(r item) int { return r.Stock }),
		quantity("reserved", "预留", func(r item) int { return r.Reserved }),
		quantity("available", "可用", item.available),
		{Key: "state", Title: "状态", Width: 74,
			Text: func(r item) string {
				if r.low() {
					return "需补货"
				}
				return "正常"
			},
			Class: func(r item) string {
				if r.low() {
					return "font-semibold text-rose-600 dark:text-rose-400"
				}
				return "font-medium text-emerald-700 dark:text-emerald-400"
			},
		},
	}
}

func quantity(key, title string, get func(item) int) datatable.Column[item] {
	return datatable.Column[item]{Key: key, Title: title, Width: 76,
		Text:    func(r item) string { return strconv.Itoa(get(r)) },
		Compare: func(a, b item) int { return cmp.Compare(get(a), get(b)) }}
}

func number(s string) (int, error) { return strconv.Atoi(strings.TrimSpace(s)) }

func itemSchema() form.Schema {
	required := form.Required("此项必填")
	units := form.IntRange(0, 99999, "请输入 0 到 99999 之间的整数")
	withinStock := func(value string, all form.Values) string {
		stock, err := number(all["stock"])
		reserved, _ := number(value) // IntRange has already checked this field.
		if err == nil && stock >= 0 && reserved > stock {
			return "预留数量不能超过在库数量"
		}
		return ""
	}
	return form.Schema{
		"name":     {form.Required("请输入商品名称"), form.MaxLength(40, "名称最多 40 个字符")},
		"stock":    {required, units},
		"reserved": {required, units, withinStock},
		"limit":    {required, units},
	}
}
