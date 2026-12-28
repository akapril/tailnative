//go:build !tailnative_web && !(darwin && arm64) && !(ios && arm64) && !windows && !linux

package tailnative

import "errors"

type unsupportedDriver struct{}

func newPlatformDriver() platformDriver { return unsupportedDriver{} }

func (unsupportedDriver) run(hostController) error {
	return errors.New("tailnative supports darwin/arm64, ios/arm64, windows, and linux (or -tags tailnative_web)")
}
