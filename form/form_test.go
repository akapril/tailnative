package form_test

import (
	"testing"

	"github.com/akapril/tailnative/form"
)

func TestErrorsFollowTouchSubmitAndReset(t *testing.T) {
	schema := form.Schema{
		"name":  {form.Required("请填写名称")},
		"count": {form.Required("数量必填"), form.IntRange(1, 99, "超出范围")},
	}
	f := form.New(schema, nil)
	if f.Error("name") != "" || f.Error("count") != "" {
		t.Fatal("an untouched field displayed an error")
	}
	f.Set("name", "")
	if f.Error("name") != "请填写名称" || f.Error("count") != "" {
		t.Fatal("setting an empty field should only reveal its own error")
	}
	if f.Validate() || f.Error("name") != "请填写名称" || f.Error("count") != "数量必填" {
		t.Fatal("submit should surface all missing fields")
	}
	f.Set("count", "0")
	if got := f.Error("count"); got != "超出范围" {
		t.Fatalf("error after edit = %q", got)
	}
	f.Set("count", "1")
	f.Set("name", "Tea")
	if f.Error("name") != "" || f.Error("count") != "" || !f.Validate() {
		t.Fatal("correcting the values should clear both errors")
	}
	f.Set("name", "")
	f.Reset(form.Values{"name": "", "count": "500"})
	if f.Error("name") != "" || f.Error("count") != "" || f.Dirty() {
		t.Fatal("errors or dirty state leaked into another record")
	}
	if f.Validate() || f.Error("count") != "超出范围" {
		t.Fatal("reset should retain the schema")
	}
}

func TestCrossFieldRulesRefreshWhenOtherFieldChanges(t *testing.T) {
	f := form.New(form.Schema{
		"confirm": {form.Match("code", "mismatch")},
		"note": {func(value string, all form.Values) string {
			if all["status"] == "blocked" && value == "" {
				return "reason required"
			}
			return ""
		}},
	}, form.Values{"code": "A", "confirm": "A"})
	f.Set("code", "B")
	if f.Error("confirm") != "" {
		t.Fatal("changing a related field exposed an untouched field")
	}
	f.Set("confirm", "A")
	if got := f.Error("confirm"); got != "mismatch" {
		t.Fatalf("expected mismatch, got %q", got)
	}
	f.Set("code", "A")
	if f.Error("confirm") != "" || !f.Validate() {
		t.Fatal("matching the original field did not clear the error")
	}
	f.Set("status", "blocked")
	if f.Error("note") != "reason required" || f.Validate() {
		t.Fatal("custom rule missed a change in a field without its own rules")
	}
	f.Set("status", "ready")
	if f.Error("note") != "" || !f.Validate() {
		t.Fatal("stale conditional error")
	}
}

func TestFirstFailureStopsLaterRules(t *testing.T) {
	f := form.New(form.Schema{"sku": {
		form.Required("missing"),
		form.MaxLength(2, "long"),
		func(value string, all form.Values) string {
			if value != "AB" {
				t.Fatalf("later rule saw invalid %q", value)
			}
			return "taken"
		},
	}}, nil)
	for value, want := range map[string]string{"": "missing", "ABC": "long", "AB": "taken"} {
		f.Set("sku", value)
		if got := f.Error("sku"); got != want {
			t.Errorf("sku %q error = %q, want %q", value, got, want)
		}
	}
}

func TestDirtyRevertsToBaseline(t *testing.T) {
	f := form.New(nil, form.Values{"title": "tea"})
	f.Set("title", " tea ")
	f.Set("note", "new")
	if !f.Dirty() || f.Value("title") != " tea " {
		t.Fatal("edits should retain surrounding spaces")
	}
	f.Set("note", "")
	if !f.Dirty() {
		t.Fatal("one field still differs")
	}
	f.Set("title", "tea")
	if f.Dirty() {
		t.Fatal("initially absent and empty field values should compare equal")
	}
	f.Reset(nil)
	f.Set("note", "new")
	f.Reset(f.Values())
	if f.Dirty() || f.Value("note") != "new" || f.Value("title") != "" || !f.Validate() {
		t.Fatal("the new baseline did not replace the old one")
	}
}

func TestValuesAndRulesAreIsolated(t *testing.T) {
	initial := form.Values{"code": "AB", "confirm": "AB"}
	schema := form.Schema{
		"code": {form.Required("missing")},
		"confirm": {
			func(_ string, all form.Values) string {
				all["code"] = "changed"
				return ""
			},
			form.Match("code", "mismatch"),
		},
	}
	f := form.New(schema, initial)
	initial["code"] = "changed"
	f.Values()["code"] = "changed"
	schema["code"][0] = form.MaxLength(1, "length")
	delete(schema, "confirm")
	if !f.Validate() || f.Value("code") != "AB" || f.Dirty() {
		t.Fatal("external mutation changed the schema, current values, or baseline")
	}
	f.Set("confirm", "CD")
	if f.Error("confirm") != "mismatch" || f.Value("code") != "AB" {
		t.Fatal("schema or rule data leaked across ownership boundaries")
	}
	f.Reset(initial)
	initial["code"] = "another"
	if f.Value("code") != "changed" || f.Dirty() {
		t.Fatal("reset retained caller-owned data")
	}
}
