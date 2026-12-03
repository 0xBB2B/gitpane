package gitx

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func initFilesRepo(t *testing.T) (string, func(dir string, args ...string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	dir := t.TempDir()
	git(dir, "init", "-q", "-b", "main")
	return dir, git
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func openFilesFixture(t *testing.T) *Repo {
	t.Helper()
	dir, _ := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, ".gitignore"), []byte("node_modules/\n.env\n"))
	writeFile(t, filepath.Join(dir, ".env"), []byte("K=V\n"))
	writeFile(t, filepath.Join(dir, ".github", "ci.yml"), []byte("on: push\n"))
	writeFile(t, filepath.Join(dir, "main.go"), []byte("package main\n"))
	writeFile(t, filepath.Join(dir, "a", "x.go"), []byte("package a\n"))
	if err := os.Mkdir(filepath.Join(dir, "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "a.go"), []byte("package a\n"))
	writeFile(t, filepath.Join(dir, "c.go"), []byte("package c\n"))
	writeFile(t, filepath.Join(dir, "node_modules", "x.js"), []byte("x\n"))
	if err := os.Mkdir(filepath.Join(dir, "tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "big.txt"), []byte(strings.Repeat("a", 3<<20)))
	bin := []byte(strings.Repeat("b", 100))
	bin = append(bin, 0)
	bin = append(bin, []byte(strings.Repeat("c", 248*1024-len(bin)))...)
	writeFile(t, filepath.Join(dir, "bin.dat"), bin)

	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestListDirRoot(t *testing.T) {
	r := openFilesFixture(t)
	got, err := r.ListDir("", false)
	if err != nil {
		t.Fatal(err)
	}

	want := []Entry{
		{Name: ".github", Path: ".github", IsDir: true},
		{Name: "a", Path: "a", IsDir: true},
		{Name: "b", Path: "b", IsDir: true},
		{Name: "node_modules", Path: "node_modules", IsDir: true, Ignored: true},
		{Name: "tmp", Path: "tmp", IsDir: true},
		{Name: ".env", Path: ".env", Ignored: true},
		{Name: ".gitignore", Path: ".gitignore"},
		{Name: "a.go", Path: "a.go"},
		{Name: "big.txt", Path: "big.txt"},
		{Name: "bin.dat", Path: "bin.dat"},
		{Name: "c.go", Path: "c.go"},
		{Name: "main.go", Path: "main.go"},
	}
	if len(got) != len(want) {
		t.Fatalf("条目数 got %d want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("第 %d 项 got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestListDirSubdirs(t *testing.T) {
	r := openFilesFixture(t)
	cases := []struct {
		name          string
		rel           string
		parentIgnored bool
		want          []Entry
	}{
		{"普通子目录路径带父目录", "a", false, []Entry{{Name: "x.go", Path: "a/x.go"}}},
		{"点开头目录", ".github", false, []Entry{{Name: "ci.yml", Path: ".github/ci.yml"}}},
		{"父目录已忽略则子项全部忽略", "node_modules", true, []Entry{{Name: "x.js", Path: "node_modules/x.js", Ignored: true}}},
		{"空目录返回 0 项", "tmp", false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := r.ListDir(c.rel, c.parentIgnored)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(c.want) {
				t.Fatalf("got %+v want %+v", got, c.want)
			}
			for i := range c.want {
				if got[i] != c.want[i] {
					t.Errorf("第 %d 项 got %+v want %+v", i, got[i], c.want[i])
				}
			}
		})
	}
}

func TestListDirNoIgnoredEntries(t *testing.T) {
	dir, _ := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, "main.go"), []byte("package main\n"))
	writeFile(t, filepath.Join(dir, "sub", "a.go"), []byte("package sub\n"))
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ListDir("", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	for _, e := range got {
		if e.Ignored {
			t.Errorf("%s 不该被忽略", e.Name)
		}
	}
}

func TestListDirHidesDotGit(t *testing.T) {
	dir, git := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, "main.go"), []byte("package main\n"))
	git(dir, "add", ".")
	git(dir, "commit", "-q", "-m", "one")
	wt := filepath.Join(t.TempDir(), "wt")
	git(dir, "worktree", "add", "-q", "-b", "wt", wt)

	cases := []struct {
		name string
		path string
	}{
		{"主工作区的 .git 目录", dir},
		{"linked worktree 的 .git 文件", wt},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Open(c.path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := r.ListDir("", false)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, e := range got {
				names = append(names, e.Name)
			}
			if len(got) != 1 || got[0].Name != "main.go" {
				t.Errorf("got %v want [main.go]", names)
			}
		})
	}
}

func TestListDirNotExist(t *testing.T) {
	r := openFilesFixture(t)
	_, err := r.ListDir("no-such-dir", false)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

func TestReadFileContent(t *testing.T) {
	r := openFilesFixture(t)
	cases := []struct {
		name          string
		rel           string
		wantTextLen   int
		wantSize      int64
		wantBinary    bool
		wantTruncated bool
	}{
		{"小文本完整读出", "main.go", len("package main\n"), int64(len("package main\n")), false, false},
		{"3MB 文本只读前 1MB 并标截断", "big.txt", 1 << 20, 3 << 20, false, true},
		{"含 NUL 的文件是二进制且无内容", "bin.dat", 0, 248 * 1024, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := r.ReadFile(c.rel)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Text) != c.wantTextLen {
				t.Errorf("Text 长度 got %d want %d", len(got.Text), c.wantTextLen)
			}
			if got.Size != c.wantSize {
				t.Errorf("Size got %d want %d", got.Size, c.wantSize)
			}
			if got.Binary != c.wantBinary {
				t.Errorf("Binary got %v want %v", got.Binary, c.wantBinary)
			}
			if got.Truncated != c.wantTruncated {
				t.Errorf("Truncated got %v want %v", got.Truncated, c.wantTruncated)
			}
		})
	}
}

func TestReadFileNotExist(t *testing.T) {
	r := openFilesFixture(t)
	_, err := r.ReadFile("no-such-file")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

func TestPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("权限用例在 root 或 Windows 下无效")
	}
	dir, _ := initFilesRepo(t)
	secret := filepath.Join(dir, "secret.txt")
	locked := filepath.Join(dir, "locked")
	writeFile(t, secret, []byte("x"))
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(secret, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Chmod(secret, 0o644)
		os.Chmod(locked, 0o755)
	})
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		call func() error
	}{
		{"读无权限文件", func() error { _, err := r.ReadFile("secret.txt"); return err }},
		{"列无权限目录", func() error { _, err := r.ListDir("locked", false); return err }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.call()
			if err == nil || !strings.Contains(err.Error(), "permission denied") {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func mkfifo(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("windows 没有命名管道")
	}
	if out, err := exec.Command("mkfifo", path).CombinedOutput(); err != nil {
		t.Skipf("mkfifo 不可用: %v %s", err, out)
	}
}

func TestReadFileNonRegular(t *testing.T) {
	tests := []struct {
		name string
		link bool
	}{
		{"命名管道", false},
		{"指向命名管道的符号链接", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, _ := initFilesRepo(t)
			fifo := filepath.Join(dir, "pipe")
			mkfifo(t, fifo)
			target := "pipe"
			if tt.link {
				if err := os.Symlink("pipe", filepath.Join(dir, "plink")); err != nil {
					t.Skip("不能建符号链接")
				}
				target = "plink"
			}
			r, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := r.ReadFile(target)
				done <- err
			}()
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("读命名管道应返回错误")
				}
			case <-time.After(2 * time.Second):
				if f, err := os.OpenFile(fifo, os.O_RDWR, 0); err == nil {
					f.Close()
				}
				t.Fatal("ReadFile 读命名管道卡住")
			}
		})
	}
}

func TestListDirSymlinkToDir(t *testing.T) {
	dir, _ := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, "vendor", "a.go"), []byte("package v\n"))
	writeFile(t, filepath.Join(dir, "z.go"), []byte("package z\n"))
	if err := os.Symlink("vendor", filepath.Join(dir, "linkdir")); err != nil {
		t.Skip("不能建符号链接")
	}
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		rel  string
		want func(t *testing.T, got []Entry)
	}{
		{"根目录里符号链接算目录并排在目录组", "", func(t *testing.T, got []Entry) {
			var names []string
			for _, e := range got {
				names = append(names, e.Name)
				if e.Name == "linkdir" && !e.IsDir {
					t.Errorf("linkdir 应 IsDir 为真")
				}
			}
			if strings.Join(names, ",") != "linkdir,vendor,z.go" {
				t.Errorf("顺序 = %v，want linkdir,vendor,z.go", names)
			}
		}},
		{"列符号链接目录返回目标里的文件", "linkdir", func(t *testing.T, got []Entry) {
			if len(got) != 1 || got[0].Name != "a.go" || got[0].Path != "linkdir/a.go" {
				t.Errorf("got %+v", got)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.ListDir(tt.rel, false)
			if err != nil {
				t.Fatal(err)
			}
			tt.want(t, got)
		})
	}
}

func TestListDirSubmodule(t *testing.T) {
	dir, git := initFilesRepo(t)
	sub, subGit := initFilesRepo(t)
	writeFile(t, filepath.Join(sub, "lib.go"), []byte("package lib\n"))
	subGit(sub, "add", "-A")
	subGit(sub, "commit", "-q", "-m", "init")
	writeFile(t, filepath.Join(dir, "main.go"), []byte("package main\n"))
	git(dir, "add", "-A")
	git(dir, "commit", "-q", "-m", "init")
	git(dir, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "vendor/lib")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ListDir("vendor/lib", false)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range got {
		names = append(names, e.Name)
	}
	if strings.Join(names, ",") != "lib.go" {
		t.Errorf("子模块内容 = %v，want lib.go", names)
	}
}

func TestReadFileNulAfterSniff(t *testing.T) {
	tests := []struct {
		name       string
		nulAt      int
		wantBinary bool
	}{
		{"NUL 在第 9000 字节", 9000, false},
		{"NUL 在第 100 字节", 100, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, _ := initFilesRepo(t)
			data := []byte(strings.Repeat("a", tt.nulAt))
			data = append(data, 0)
			data = append(data, []byte("tail")...)
			writeFile(t, filepath.Join(dir, "f.dat"), data)
			r, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			fc, err := r.ReadFile("f.dat")
			if err != nil {
				t.Fatal(err)
			}
			if fc.Binary != tt.wantBinary {
				t.Errorf("Binary = %v，want %v", fc.Binary, tt.wantBinary)
			}
			if !tt.wantBinary && fc.Text == "" {
				t.Error("文本文件 Text 不应为空")
			}
		})
	}
}

func TestListDirDoesNotRecurse(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("需要非 root 的类 Unix 环境")
	}
	dir, _ := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, ".gitignore"), []byte("node_modules/\n"))
	writeFile(t, filepath.Join(dir, "node_modules", "x.js"), []byte("x\n"))
	nm := filepath.Join(dir, "node_modules")
	if err := os.Chmod(nm, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(nm, 0o755) })
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ListDir("", false)
	if err != nil {
		t.Fatalf("列根目录不应因子目录无权限失败: %v", err)
	}
	found := false
	for _, e := range got {
		if e.Name == "node_modules" {
			found = true
		}
	}
	if !found {
		t.Error("根目录列表缺少 node_modules")
	}
}

func TestListDirParentIgnoredSkipsGit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 git 是 sh 脚本")
	}
	dir, _ := initFilesRepo(t)
	writeFile(t, filepath.Join(dir, "node_modules", "x.js"), []byte("x\n"))
	writeFile(t, filepath.Join(dir, "node_modules", "pkg", "i.js"), []byte("i\n"))
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	fakeBin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "git-called")
	script := "#!/bin/sh\n: > '" + marker + "'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin)

	t.Run("parentIgnored=true 不调用 git", func(t *testing.T) {
		got, err := r.ListDir("node_modules", true)
		if err != nil {
			t.Fatalf("父目录已忽略时不应调用 git: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %+v", got)
		}
		for _, e := range got {
			if !e.Ignored {
				t.Errorf("%s 应为已忽略", e.Path)
			}
		}
		if _, err := os.Stat(marker); err == nil {
			t.Error("parentIgnored=true 时不应调用 git")
		}
	})

	t.Run("parentIgnored=false 会调用 git", func(t *testing.T) {
		r.ListDir("node_modules", false)
		if _, err := os.Stat(marker); err != nil {
			t.Errorf("对照：parentIgnored=false 应调用假 git: %v", err)
		}
	})
}

func TestReadFileTruncatedByActualContent(t *testing.T) {
	const limit = 1 << 20
	tests := []struct {
		name      string
		size      int
		truncated bool
		textLen   int
	}{
		{"1 MB + 1 字节", limit + 1, true, limit},
		{"恰好 1 MB", limit, false, limit},
		{"1 MB - 1 字节", limit - 1, false, limit - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, _ := initFilesRepo(t)
			writeFile(t, filepath.Join(dir, "f.txt"), []byte(strings.Repeat("a", tt.size)))
			r, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			fc, err := r.ReadFile("f.txt")
			if err != nil {
				t.Fatal(err)
			}
			if fc.Truncated != tt.truncated || len(fc.Text) != tt.textLen {
				t.Fatalf("Truncated=%v Text=%d，期望 %v / %d", fc.Truncated, len(fc.Text), tt.truncated, tt.textLen)
			}
		})
	}
}
