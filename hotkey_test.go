package tailnative

import "testing"

func TestParseGlobalHotkey(t *testing.T) {
	cases := []struct {
		spec     string
		wantCode uint32
		wantMods uint32
		wantErr  bool
	}{
		{"cmd+shift+space", 0x31, hkCmdKey | hkShiftKey, false},
		{"Ctrl+Opt+K", 0x28, hkControlKey | hkOptionKey, false},
		{"command+alt+f1", 0x7A, hkCmdKey | hkOptionKey, false},
		{"super+enter", 0x24, hkCmdKey, false},
		{"shift+f12", 0x6F, hkShiftKey, false},
		{"ctrl+1", 0x12, hkControlKey, false},
		{"", 0, 0, true},
		{"cmd+shift", 0, 0, true},
		{"cmd+a+b", 0, 0, true},
		{"cmd+unknownkey", 0, 0, true},
	}
	for _, tc := range cases {
		code, mods, err := parseGlobalHotkey(tc.spec)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("parseGlobalHotkey(%q): expected error, got code=%#x mods=%#x", tc.spec, code, mods)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseGlobalHotkey(%q): unexpected error: %v", tc.spec, err)
		}
		if code != tc.wantCode || mods != tc.wantMods {
			t.Fatalf("parseGlobalHotkey(%q): got (%#x, %#x), want (%#x, %#x)", tc.spec, code, mods, tc.wantCode, tc.wantMods)
		}
	}
}

func TestOnGlobalKeyWindowConfig(t *testing.T) {
	a := New("Demo", 300, 200)
	called := false
	a.OnGlobalKey("cmd+shift+space", func() { called = true })
	cfg := a.windowConfig()
	if len(cfg.globalKeys) != 1 || cfg.globalKeys[0].spec != "cmd+shift+space" {
		t.Fatalf("unexpected globalKeys: %+v", cfg.globalKeys)
	}
	cfg.globalKeys[0].fn()
	if !called {
		t.Fatal("expected global key callback to run")
	}
}
