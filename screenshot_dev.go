//go:build darwin && !ios && arm64 && tailnative_dev && !tailnative_web

package tailnative

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/ebitengine/purego/objc"
)

func captureWindow(win id, path string) {
	winNum := objc.Send[int](win, selector("windowNumber"))
	cmd := exec.Command("/usr/sbin/screencapture", "-x", "-o", "-l", strconv.Itoa(winNum), path)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "screencapture failed: %v %s\n", err, string(out))
		os.Exit(1)
	}
}
