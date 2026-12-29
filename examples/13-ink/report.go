package main

import (
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"strconv"

	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/richtext"
)

const starterArticle = "# 城市漫步周报\n\n本周的 **河岸步道** 开放了新路线，黄昏时段最受欢迎。\n\n" +
	"## 路线观察\n\n- 周三的夜间活动带来了一波客流。\n- 周末增设了 `2` 个志愿者服务站。\n\n" +
	"> 下周计划沿旧码头增设休息区。\n\n[编辑图表数据](ink:series)"

const starterSeries = `package report

// 周一到周日的访问量
var visits = []int{
    36, 48, 72, 51,
    62, 95, 83,
}
`

type notebook struct {
	Article string `json:"article"`
	Series  string `json:"series"`
	Bars    bool   `json:"bars"`
}

// Consume a single literal data declaration. No compilation or evaluation
// takes place, even when a user pastes an entire program into the editor.
func readSeries(src string) ([7]int, error) {
	var values [7]int
	invalid := errors.New("数据格式有误，请保留原声明并填入 7 个 0 到 9999 的整数。")
	if len(src) > 16<<10 {
		return values, invalid
	}
	var sc scanner.Scanner
	fs := token.NewFileSet()
	sc.Init(fs.AddFile("series.go", -1, len(src)), []byte(src), func(token.Position, string) {}, 0)
	next := func() string {
		_, tok, lit := sc.Scan()
		if tok == token.SEMICOLON {
			return ";"
		}
		if lit != "" {
			return lit
		}
		return tok.String()
	}
	for _, want := range []string{"package", "report", ";", "var", "visits", "=", "[", "]", "int", "{"} {
		if next() != want {
			return values, invalid
		}
	}
	for i := range values {
		if i > 0 && next() != "," {
			return values, invalid
		}
		raw := next()
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 9999 || strconv.Itoa(n) != raw {
			return values, invalid
		}
		values[i] = n
	}
	end := next()
	if end == "," {
		end = next()
	}
	if end != "}" || next() != ";" {
		return values, invalid
	}
	if _, tok, _ := sc.Scan(); tok != token.EOF || sc.ErrorCount != 0 {
		return values, invalid
	}
	return values, nil
}

func chart(values [7]int, bars bool) (string, richtext.View, error) {
	s := canvas.Scene{Width: 448, Height: 128}
	high, total := 1, 0
	for _, v := range values {
		high = max(high, v)
		total += v
	}
	for _, y := range []int{12, 46, 80, 114} {
		s.Line(4, y, 444, y, 1, 0x364557)
	}
	for i, v := range values {
		x := 32 + i*64
		h := (v*100 + high/2) / high
		y := 114 - h
		if bars {
			if h > 0 {
				c := uint32(0x55c5b1)
				if high == v {
					c = 0xffb16c
				}
				s.Rect(x-14, y, 28, h, c)
			}
			continue
		}
		if i > 0 {
			prev := 114 - (values[i-1]*100+high/2)/high
			s.Line(x-64, prev, x, y, 3, 0x63e1cd)
		}
	}
	if !bars {
		for i, v := range values {
			x, y := 32+i*64, 114-(v*100+high/2)/high
			s.Ellipse(x-6, y-6, 12, 12, 0x182535)
			c := uint32(0x63e1cd)
			if v == high {
				c = 0xffb16c
			}
			s.Ellipse(x-4, y-4, 8, 8, c)
		}
	}
	data, err := s.Encode()
	if err != nil {
		return "", richtext.View{}, err
	}
	summary, err := richtext.Layout([]richtext.Block{{Runs: []richtext.Run{
		{Text: fmt.Sprintf("本周共 %d 次", total), Bold: true},
		{Text: "  ·  日均 "},
		{Text: fmt.Sprintf("%.1f", float64(total)/7), Code: true},
		{Text: "  ·  "},
		{Text: "查看数据", Link: "ink:series"},
	}}}, 448)
	return data, summary, err
}
