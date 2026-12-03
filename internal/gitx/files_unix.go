//go:build !windows

package gitx

import (
	"os"
	"syscall"
)

// O_NONBLOCK 让检查后被换成 FIFO 的路径立即打开，而不是一直阻塞
func openNoBlock(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
