//go:build !(darwin && arm64)

package tailnative

import "errors"

func (a *App) runPlatform() error {
	return errors.New("tailnative v0.1 currently supports darwin/arm64 only")
}
