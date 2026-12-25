//go:build !windows

package steampack

import "io"

func openUncached(path string) (io.ReadCloser, error) { return openPlain(path) }
