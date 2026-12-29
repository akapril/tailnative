package form

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// An empty message means success, so reject accidental blank messages
// when constructing a rule.
func checkMessage(message string) {
	if strings.TrimSpace(message) == "" {
		panic("form: a validation message is required")
	}
}

// Required rejects empty values and values containing only Unicode whitespace.
func Required(message string) Rule {
	checkMessage(message)
	return func(value string, _ Values) string {
		if strings.TrimSpace(value) == "" {
			return message
		}
		return ""
	}
}

// MaxLength limits nonblank input to n Unicode code points, including spaces.
// A negative limit panics.
func MaxLength(n int, message string) Rule {
	checkMessage(message)
	if n < 0 {
		panic("form: negative length limit")
	}
	return func(value string, _ Values) string {
		if strings.TrimSpace(value) != "" && utf8.RuneCountInString(value) > n {
			return message
		}
		return ""
	}
}

// IntRange accepts blank input or a decimal integer in [min, max] after
// trimming whitespace. An inverted range panics.
func IntRange(min, max int, message string) Rule {
	checkMessage(message)
	if min > max {
		panic("form: minimum exceeds maximum")
	}
	return func(value string, _ Values) string {
		value = strings.TrimSpace(value)
		if value == "" {
			return ""
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < min || n > max {
			return message
		}
		return ""
	}
}

// Match compares nonblank input with the exact value of another field.
func Match(other, message string) Rule {
	checkMessage(message)
	return func(value string, all Values) string {
		if strings.TrimSpace(value) != "" && value != all[other] {
			return message
		}
		return ""
	}
}
