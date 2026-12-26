package tailnative

import (
	"bytes"
	"os"
	"time"
)

const defaultWatchInterval = 150 * time.Millisecond

// watchFile polls path for content changes and calls onChange on each non-empty update.
// Polling handles atomic editor renames (VS Code, Vim, Zed) with zero external dependencies.
func watchFile(path string, interval time.Duration, stop <-chan struct{}, onChange func(content string)) {
	if interval <= 0 {
		interval = defaultWatchInterval
	}
	var last []byte
	if b, err := os.ReadFile(path); err == nil && len(bytes.TrimSpace(b)) > 0 {
		last = b
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			b, err := os.ReadFile(path)
			if err != nil || len(bytes.TrimSpace(b)) == 0 {
				// Ignore transient missing/empty states during atomic or in-progress saves.
				continue
			}
			if bytes.Equal(b, last) {
				continue
			}
			last = b
			onChange(string(b))
		}
	}
}
