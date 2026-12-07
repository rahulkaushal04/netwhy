//go:build !linux && !darwin && !windows

package probe

import "errors"

func setDontFragment(int) error { return errors.New("not supported on this OS") }
