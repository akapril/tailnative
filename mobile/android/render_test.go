package android

import (
	"strings"
	"testing"

	"github.com/akapril/tailnative/mobile"
)

func TestBridgeRecovery(t *testing.T) {
	var s mobile.Session
	send := func(html string, full bool, prefix string) {
		t.Helper()
		raw := Render(&s, html, 400, 300, false, full)
		if prefix == "" && raw != "" || !strings.HasPrefix(raw, prefix) {
			t.Fatalf("got %q, want prefix %q", raw, prefix)
		}
	}
	const ok = `<div><span>OK</span></div>`
	const bad = `<div><progress progress="NaN"/></div>`
	send(bad, true, "")
	send(ok, false, "{")
	send(bad, false, "")
	send(ok, false, "")
	send(`<div><span>Changed</span></div>`, false, "[")
	send(bad, true, "")
	send(ok, false, "{")
}
