//go:build !windows

package gitx

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestOpenNoBlockOnFifo(t *testing.T) {
	dir, _ := initFilesRepo(t)
	fifo := filepath.Join(dir, "pipe")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Skipf("mkfifo 不可用: %v", err)
	}

	t.Run("openNoBlock 不阻塞且返回非普通文件", func(t *testing.T) {
		type res struct {
			f   *os.File
			err error
		}
		done := make(chan res, 1)
		go func() {
			f, err := openNoBlock(fifo)
			done <- res{f, err}
		}()
		select {
		case r := <-done:
			if r.err != nil {
				t.Fatalf("打开没有写入方的命名管道应成功：%v", r.err)
			}
			defer r.f.Close()
			fi, err := r.f.Stat()
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().IsRegular() {
				t.Fatalf("应是命名管道而不是普通文件：%v", fi.Mode())
			}
		case <-time.After(time.Second):
			if f, err := os.OpenFile(fifo, os.O_RDWR, 0); err == nil {
				f.Close()
			}
			t.Fatal("openNoBlock 打开命名管道卡住")
		}
	})

	t.Run("ReadFile 读命名管道返回错误", func(t *testing.T) {
		r, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := r.ReadFile("pipe")
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("读命名管道应返回错误")
			}
		case <-time.After(time.Second):
			if f, err := os.OpenFile(fifo, os.O_RDWR, 0); err == nil {
				f.Close()
			}
			t.Fatal("ReadFile 读命名管道卡住")
		}
	})
}
