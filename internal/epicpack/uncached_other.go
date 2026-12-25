//go:build !windows

package epicpack

import "io"

func openUncached(path string) (io.ReadCloser, error) { return openPlain(path) }
