//go:build darwin && !ios && arm64 && !tailnative_dev && !tailnative_web

package tailnative

import (
	"fmt"
	"os"
)

func captureWindow(_ id, _ string) {
	fmt.Fprintln(os.Stderr, "rebuild with -tags tailnative_dev to enable --screenshot")
	os.Exit(2)
}
