//go:build !windows && !linux

package domains

import "context"

func captureModeName() string {
	return "Domain capture unsupported on this platform"
}

// runCapture has no backend on macOS/other platforms; remote IP attribution is
// also unavailable from nettop on those systems.
func runCapture(ctx context.Context, emit func(Observation)) error {
	return ErrUnsupported
}
