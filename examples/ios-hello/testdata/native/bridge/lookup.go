//go:build ios && arm64 && !tailnative_web

package tailnative

func probeBinding(name string) *iosBinding {
	h := activeIOSHost
	if h == nil {
		return nil
	}
	for _, b := range h.bindings {
		if b != nil && b.node != nil && b.node.ID == name && h.byNodeID[b.nodeID] == b && h.byView[b.view] == b {
			return b
		}
	}
	return nil
}

func IOSProbeView(name string) uintptr {
	if b := probeBinding(name); b != nil {
		return uintptr(b.view)
	}
	return 0
}

func IOSProbeNodeID(name string) uint32 {
	if b := probeBinding(name); b != nil {
		return b.nodeID
	}
	return 0
}

// IOSProbeFlush runs one pending UI frame before the synchronous UIKit
// assertions inspect views. The probe already owns the main thread.
// The scheduled wake will find an empty queue after this frame.
func IOSProbeFlush() {
	activeIOSHost.handleWake()
}
