//go:build darwin && arm64 && !tailnative_dev

package tailnative

import (
	"fmt"
	"os"
)

func captureWindow(_ id, _ string) {
	fmt.Fprintln(os.Stderr, "rebuild with -tags tailnative_dev to enable --screenshot")
	os.Exit(2)
}
