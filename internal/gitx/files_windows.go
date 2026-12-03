//go:build windows

package gitx

import "os"

func openNoBlock(path string) (*os.File, error) {
	return os.Open(path)
}
