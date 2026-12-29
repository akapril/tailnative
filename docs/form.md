# Form validation

Keep a `form.Form` for the record being edited. The optional [Go package](../form/form.go) has no windowing dependencies. The [inventory example](../examples/06-inventory) connects a draft to the selected table row and displays messages with `widgets.FormField()`.

## Validate a draft

Save this as `main.go` in a new directory inside the module. Run `go run .` from that directory.

```go
package main

import (
    "fmt"

    "github.com/akapril/tailnative/form"
)

func main() {
    schema := form.Schema{
        "sku":   {form.Required("Enter a SKU"), form.MaxLength(12, "Use at most 12 characters")},
        "units": {form.Required("Enter a quantity"), form.IntRange(0, 9999, "Enter 0 to 9999")},
        "reason": {func(value string, all form.Values) string {
            if all["status"] == "blocked" {
                return form.Required("Explain the hold")(value, all)
            }
            return ""
        }},
    }
    f := form.New(schema, form.Values{"sku": "P-24", "units": "16"})
    f.Set("status", "blocked")
    fmt.Println(f.Validate(), f.Error("reason"))
    f.Set("status", "ready")
    fmt.Println(f.Validate(), f.Dirty())
    f.Reset(f.Values())
    fmt.Println(f.Dirty())
}
```

```text
false Explain the hold
true true
false
```

Changing `status` rechecks `reason` even though `status` has no rules of its own. Rules for a field run in declaration order until one returns a nonempty message. Fields may run in any order. Write synchronous rules without side effects. Each receives the exact input and a private snapshot of the draft.

## Connect a native editor

Register `widgets.All().Compile` with `app.TemplateCompiler`. Use a distinct input ID for each field.

```html
<ui-form-field label="Quantity" error="{{.UnitsError}}" error-id="units-error">
  <input id="units" value="{{.Units}}" on:change="editUnits" on:submit="save" />
</ui-form-field>
```

1. In `editUnits`, call `f.Set("units", e.Value)`. Bind `f.Value("units")` to `Units` and `f.Error("units")` to `UnitsError`. Refresh all related messages and call `app.Update()`. Initially, errors stay hidden until the field is edited or the form is submitted.
2. In `save`, call `f.Validate()` and refresh the messages. This reveals errors for every field. Stop if validation fails. A single empty `Error` can also mean the field is untouched.
3. On success, convert and save a snapshot from `f.Values()`. After persistence succeeds, pass the saved values to `f.Reset` to establish a clean baseline. A failed write should leave the draft intact.
4. Check `f.Dirty()` before switching records. Edits that restore the original strings clear the dirty flag. Missing and empty values compare equal. Call `f.Reset(next)` to load another record and hide its errors.

Use a single goroutine for each form. `New` copies the schema and the starting values. `Reset` copies the new values and keeps the original rules.

## Built-in rules

| Rule | Validation |
| --- | --- |
| `Required(message)` | Rejects empty input and Unicode whitespace alone. |
| `MaxLength(n, message)` | Counts Unicode code points, including surrounding spaces in nonblank input. |
| `IntRange(min, max, message)` | Trims surrounding whitespace for validation and checks a decimal integer against inclusive bounds. |
| `Match(other, message)` | Compares the original strings exactly, including case and surrounding spaces. |

Only `Required` rejects blank input among these rules. Put it first for a mandatory field. The draft always keeps the original strings. Trim numeric input before converting it with `strconv.Atoi`. Supply a localized, nonblank message for every built-in rule. Blank messages, negative length limits, inverted ranges and nil rules panic during setup.
