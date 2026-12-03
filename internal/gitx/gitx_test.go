package gitx

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUntrackedLinesFifoSymlink(t *testing.T) {
	dir, _ := initFilesRepo(t)
	fifo := filepath.Join(dir, "pipe")
	mkfifo(t, fifo)
	if err := os.Symlink("pipe", filepath.Join(dir, "plink")); err != nil {
		t.Skip("不能建符号链接")
	}
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	go func() { done <- r.UntrackedLines("plink") }()
	select {
	case n := <-done:
		if n != -1 {
			t.Errorf("UntrackedLines = %d，want -1", n)
		}
	case <-time.After(2 * time.Second):
		if f, err := os.OpenFile(fifo, os.O_RDWR, 0); err == nil {
			f.Close()
		}
		t.Fatal("UntrackedLines 读指向命名管道的符号链接卡住")
	}
}
