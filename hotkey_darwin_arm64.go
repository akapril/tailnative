//go:build darwin && !ios && arm64 && !tailnative_web

package tailnative

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	kEventClassKeyboard     uint32 = 0x6b657962 // 'keyb'
	kEventHotKeyPressed     uint32 = 5
	kEventParamDirectObject uint32 = 0x2d2d2d2d // '----'
	typeEventHotKeyID       uint32 = 0x686b6964 // 'hkid'
	tailnativeHotKeySig     uint32 = 0x544e484b // 'TNHK'
)

type carbonEventTypeSpec struct {
	eventClass uint32
	eventKind  uint32
}

type carbonHotKeyID struct {
	signature uint32
	id        uint32
}

type carbonHotkeyState struct {
	mu          sync.Mutex
	handlerRef  uintptr
	hotkeyRefs  []uintptr
	callbacks   map[uint32]func()
	nextID      uint32
	initOnce    sync.Once
	loadErr     error
	callbackUPP uintptr

	getAppTarget       func() uintptr
	installHandler     func(target, handler uintptr, numTypes uint32, list *carbonEventTypeSpec, userData uintptr, outRef *uintptr) int32
	removeHandler      func(handlerRef uintptr) int32
	registerHotKey     func(keyCode, mods uint32, packedID uint64, target uintptr, opts uint32, outRef *uintptr) int32
	unregisterHotKey   func(ref uintptr) int32
	getEventParam      func(ev uintptr, name, desiredType uint32, outActualType *uint32, bufSize uint32, outActualSize *uint32, outData unsafe.Pointer) int32
}

var carbonHK = &carbonHotkeyState{
	callbacks: map[uint32]func(){},
	nextID:    1,
}

func (c *carbonHotkeyState) ensureLoaded() error {
	c.initOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_LAZY)
		if err != nil {
			c.loadErr = err
			return
		}
		purego.RegisterLibFunc(&c.getAppTarget, lib, "GetApplicationEventTarget")
		purego.RegisterLibFunc(&c.installHandler, lib, "InstallEventHandler")
		purego.RegisterLibFunc(&c.removeHandler, lib, "RemoveEventHandler")
		purego.RegisterLibFunc(&c.registerHotKey, lib, "RegisterEventHotKey")
		purego.RegisterLibFunc(&c.unregisterHotKey, lib, "UnregisterEventHotKey")
		purego.RegisterLibFunc(&c.getEventParam, lib, "GetEventParameter")
		c.callbackUPP = purego.NewCallback(func(nextHandler, event, userData uintptr) int32 {
			var hkID carbonHotKeyID
			var actualSize uint32
			status := carbonHK.getEventParam(
				event,
				kEventParamDirectObject,
				typeEventHotKeyID,
				nil,
				uint32(unsafe.Sizeof(hkID)),
				&actualSize,
				unsafe.Pointer(&hkID),
			)
			if status != 0 || hkID.signature != tailnativeHotKeySig {
				return -9874 // eventNotHandledErr
			}
			carbonHK.mu.Lock()
			fn := carbonHK.callbacks[hkID.id]
			carbonHK.mu.Unlock()
			if fn != nil {
				fn()
				if activeHost != nil {
					_ = activeHost.rerender(false)
				}
			}
			return 0 // noErr
		})
	})
	return c.loadErr
}

func (h *darwinHost) installGlobalHotkeys() {
	if len(h.cfg.globalKeys) == 0 {
		return
	}
	if err := carbonHK.ensureLoaded(); err != nil {
		fmt.Fprintf(os.Stderr, "[tailnative] global hotkey unavailable: %v\n", err)
		return
	}
	target := carbonHK.getAppTarget()
	if target == 0 {
		return
	}
	spec := carbonEventTypeSpec{eventClass: kEventClassKeyboard, eventKind: kEventHotKeyPressed}
	var handlerRef uintptr
	if status := carbonHK.installHandler(target, carbonHK.callbackUPP, 1, &spec, 0, &handlerRef); status != 0 {
		fmt.Fprintf(os.Stderr, "[tailnative] InstallEventHandler failed: status=%d\n", status)
		return
	}
	carbonHK.mu.Lock()
	carbonHK.handlerRef = handlerRef
	carbonHK.mu.Unlock()

	for _, kb := range h.cfg.globalKeys {
		if kb.fn == nil {
			continue
		}
		code, mods, err := parseGlobalHotkey(kb.spec)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative] invalid global hotkey %q: %v\n", kb.spec, err)
			continue
		}
		carbonHK.mu.Lock()
		idNum := carbonHK.nextID
		carbonHK.nextID++
		carbonHK.callbacks[idNum] = kb.fn
		carbonHK.mu.Unlock()

		// Pack EventHotKeyID{signature, id} into a single 64-bit register (AAPCS64).
		packedID := uint64(tailnativeHotKeySig) | (uint64(idNum) << 32)
		var hkRef uintptr
		if status := carbonHK.registerHotKey(code, mods, packedID, target, 0, &hkRef); status != 0 {
			carbonHK.mu.Lock()
			delete(carbonHK.callbacks, idNum)
			carbonHK.mu.Unlock()
			fmt.Fprintf(os.Stderr, "[tailnative] RegisterEventHotKey(%q) failed: status=%d\n", kb.spec, status)
			continue
		}
		carbonHK.mu.Lock()
		carbonHK.hotkeyRefs = append(carbonHK.hotkeyRefs, hkRef)
		carbonHK.mu.Unlock()
	}
}

func (h *darwinHost) removeGlobalHotkeys() {
	carbonHK.mu.Lock()
	refs := carbonHK.hotkeyRefs
	carbonHK.hotkeyRefs = nil
	handlerRef := carbonHK.handlerRef
	carbonHK.handlerRef = 0
	clear(carbonHK.callbacks)
	carbonHK.mu.Unlock()

	for _, ref := range refs {
		if ref != 0 && carbonHK.unregisterHotKey != nil {
			carbonHK.unregisterHotKey(ref)
		}
	}
	if handlerRef != 0 && carbonHK.removeHandler != nil {
		carbonHK.removeHandler(handlerRef)
	}
}
