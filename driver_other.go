//go:build !(darwin && arm64) && !tailnative_web

package tailnative

import "errors"

type unsupportedDriver struct{}

func newPlatformDriver() platformDriver { return unsupportedDriver{} }

func (unsupportedDriver) run(hostController) error {
	return errors.New("tailnative currently supports darwin/arm64 only")
}
