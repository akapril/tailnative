package form_test

import (
	"testing"

	"github.com/akapril/tailnative/form"
)

func TestBuiltInRules(t *testing.T) {
	required := form.Required("missing")
	length := form.MaxLength(2, "long")
	amount := form.IntRange(-2, 10, "range")
	same := form.Match("other", "mismatch")
	for _, tt := range []struct {
		rule        form.Rule
		value, want string
	}{
		{required, "", "missing"},
		{required, " \t\n\u3000", "missing"},
		{required, " 0 ", ""},
		{length, "\u3000\t ", ""},
		{length, "牛🥛", ""},
		{length, "牛🥛奶", "long"},
		{length, " A ", "long"},
		{amount, "  ", ""},
		{amount, "\t-2 ", ""},
		{amount, "10", ""},
		{amount, "09", ""},
		{amount, "-3", "range"},
		{amount, "11", "range"},
		{amount, "9.0", "range"},
		{amount, "0xA", "range"},
		{amount, "9999999999999999999999999999", "range"},
		{same, " ", ""},
		{same, "AB", ""},
		{same, "AB ", "mismatch"},
	} {
		if got := tt.rule(tt.value, form.Values{"other": "AB"}); got != tt.want {
			t.Errorf("value %q produced %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestInvalidRuleConfiguration(t *testing.T) {
	for name, makeRule := range map[string]func(){
		"missing message":       func() { form.Required("") },
		"blank message":         func() { form.MaxLength(2, " ") },
		"negative limit":        func() { form.MaxLength(-1, "failed") },
		"inverted bounds":       func() { form.IntRange(10, 1, "failed") },
		"empty match message":   func() { form.Match("code", "") },
		"empty numeric message": func() { form.IntRange(0, 1, "") },
		"nil callback":          func() { form.New(form.Schema{"name": {nil}}, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("misconfigured rule accepted")
				}
			}()
			makeRule()
		})
	}
}
