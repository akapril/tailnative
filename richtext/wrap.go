package richtext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Keep common combining sequences, paired flags and joined emoji intact.
// Ends are byte offsets so every fragment can share the original string.
func clusters(text string) []int {
	var ends []int
	var prev rune
	flags := 0
	for i, r := range text {
		flag := r >= 0x1f1e6 && r <= 0x1f1ff
		join := unicode.IsMark(r) || r == 0x200d || prev == 0x200d || r >= 0x1f3fb && r <= 0x1f3ff || flag && flags%2 == 1
		join = join || prev >= 0x1100 && prev <= 0x115f && r >= 0x1160 && r <= 0x11a7 || prev >= 0x1160 && prev <= 0x11a7 && r >= 0x11a8 && r <= 0x11ff
		if !join && i > 0 {
			ends = append(ends, i)
		}
		if flag {
			flags++
		} else {
			flags = 0
		}
		prev = r
	}
	if len(text) > 0 {
		ends = append(ends, len(text))
	}
	return ends
}

// Grow each probe from the current line, then binary search the last
// interval. Measuring the whole unconsumed suffix per line is quadratic.
func fit(text string, start int, ends []int, limit int, width func(string) int) int {
	lo, hi := 0, 1
	for {
		if width(text[start:ends[hi-1]]) > limit {
			break
		}
		lo = hi
		if lo == len(ends) {
			return lo
		}
		hi = min(2*hi, len(ends))
	}
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if width(text[start:ends[mid-1]]) <= limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

func wordBreak(text string, ends []int, n int) int {
	for ; n > 0; n-- {
		left, _ := utf8.DecodeLastRuneInString(text[:ends[n-1]])
		right, _ := utf8.DecodeRuneInString(text[ends[n-1]:])
		if unicode.IsSpace(left) || left == '-' || left == '/' {
			return n
		}
		if left >= 0x2e80 || right >= 0x2e80 {
			if !strings.ContainsRune("“‘《「『（【(", left) && !strings.ContainsRune("，。！？、．：；…）】》」』”’,.!?:;)", right) {
				return n
			}
		}
	}
	return 0
}
