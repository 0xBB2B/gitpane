package gitx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0xBB2B/gitpane/internal/i18n"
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

const noRemoteHint = "没有配置远程仓库，按 C 添加"

func openNoRemoteRepo(t *testing.T) *Repo {
	t.Helper()
	isolateGitConfig(t)
	dir, git := initFilesRepo(t)
	git(dir, "commit", "-q", "--allow-empty", "-m", "one")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNoRemote_PushPullGiveHint(t *testing.T) {
	cases := []struct {
		name string
		run  func(r *Repo) error
	}{
		{"push", func(r *Repo) error {
			st, err := r.Status()
			if err != nil {
				t.Fatal(err)
			}
			return r.Push(st)
		}},
		{"pull", func(r *Repo) error { _, err := r.Pull(); return err }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := openNoRemoteRepo(t)
			err := c.run(r)
			if err == nil {
				t.Fatal("没有远程时应该报错")
			}
			got := Describe(err)
			if got != noRemoteHint {
				t.Fatalf("got %q want %q", got, noRemoteHint)
			}
			if strings.Contains(err.Error(), "There is no tracking information") {
				t.Fatalf("不应出现 git 原文：%v", err)
			}
		})
	}
}

func TestNoRemote_HintTranslated(t *testing.T) {
	cases := []struct {
		name string
		lang i18n.Lang
	}{
		{"en", i18n.En},
		{"zh-TW", i18n.ZhTW},
		{"ja", i18n.Ja},
		{"ko", i18n.Ko},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := openNoRemoteRepo(t)
			i18n.Set(c.lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			_, err := r.Pull()
			if err == nil {
				t.Fatal("没有远程时应该报错")
			}
			got := Describe(err)
			if strings.Contains(got, "没有配置远程仓库") || !strings.Contains(got, "C") || strings.Contains(got, "There is no tracking information") {
				t.Fatalf("提示应是 %s 译文且提到 C：%q", c.name, got)
			}
			if c.lang == i18n.En && strings.ContainsFunc(got, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) {
				t.Fatalf("英文提示不应含中文：%q", got)
			}
		})
	}
}

func TestRemoteListFails_ReturnsGitError(t *testing.T) {
	cases := []struct {
		name string
		run  func(r *Repo, st *Status) error
	}{
		{"push", func(r *Repo, st *Status) error { return r.Push(st) }},
		{"pull", func(r *Repo, st *Status) error { _, err := r.Pull(); return err }},
		{"pushTag", func(r *Repo, st *Status) error { return r.PushTag("v0.1.0") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			isolateGitConfig(t)
			dir, git := initFilesRepo(t)
			git(dir, "commit", "-q", "--allow-empty", "-m", "one")
			r, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			st, err := r.Status()
			if err != nil {
				t.Fatal(err)
			}
			if err := r.CreateTag("v0.1.0", "HEAD"); err != nil {
				t.Fatal(err)
			}
			cfg := filepath.Join(dir, ".git", "config")
			f, err := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0o644)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.WriteString("[bad\n"); err != nil {
				t.Fatal(err)
			}
			f.Close()
			err = c.run(r, st)
			if err == nil {
				t.Fatal("配置损坏时应该报错")
			}
			got := Describe(err)
			if !strings.Contains(got, "bad config") || strings.Contains(got, "按 C") {
				t.Fatalf("应返回 git 真实报错而不是按 C 的提示：%q", got)
			}
		})
	}
}

func TestPull_WithRemoteAndUpstream(t *testing.T) {
	isolateGitConfig(t)
	dir, git := initFilesRepo(t)
	bare := filepath.Join(t.TempDir(), "remote.git")
	git(dir, "init", "-q", "--bare", "-b", "main", bare)
	git(dir, "remote", "add", "origin", bare)
	git(dir, "commit", "-q", "--allow-empty", "-m", "one")
	git(dir, "push", "-q", "-u", "origin", "main")
	other := filepath.Join(t.TempDir(), "other")
	git(dir, "clone", "-q", bare, other)
	git(other, "commit", "-q", "--allow-empty", "-m", "two")
	git(other, "push", "-q", "origin", "main")
	want := strings.TrimSpace(git(other, "rev-parse", "HEAD"))
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Pull(); err != nil {
		t.Fatalf("有远程和上游时拉取应成功：%v", err)
	}
	if got := strings.TrimSpace(git(dir, "rev-parse", "HEAD")); got != want {
		t.Fatalf("HEAD 应前进到 %s，实际 %s", want, got)
	}
}

func openLocalUpstreamRepo(t *testing.T) *Repo {
	t.Helper()
	isolateGitConfig(t)
	dir, git := initFilesRepo(t)
	git(dir, "commit", "-q", "--allow-empty", "-m", "one")
	git(dir, "checkout", "-q", "-b", "feature")
	git(dir, "config", "branch.feature.remote", ".")
	git(dir, "config", "branch.feature.merge", "refs/heads/main")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNoRemoteWithLocalUpstream_PullRunsGit(t *testing.T) {
	r := openLocalUpstreamRepo(t)
	if _, err := r.Pull(); err != nil {
		t.Fatalf("没有远程但上游是本地分支时拉取应成功：%v", err)
	}
}

func TestNoRemoteWithLocalUpstream_PushLeftToGit(t *testing.T) {
	r := openLocalUpstreamRepo(t)
	st, err := r.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Upstream == "" {
		t.Fatal("测试前提：状态里应有上游")
	}
	if err := r.Push(st); err != nil && Describe(err) == noRemoteHint {
		t.Fatalf("有上游时不应提示按 C 添加：%v", err)
	}
}

func TestPush_FullWidthSpaceRemoteUsedWhole(t *testing.T) {
	isolateGitConfig(t)
	dir, git := initFilesRepo(t)
	const name = "team\u3000mirror"
	bare := filepath.Join(t.TempDir(), "mirror.git")
	git(dir, "init", "-q", "--bare", "-b", "main", bare)
	git(dir, "remote", "add", name, bare)
	git(dir, "commit", "-q", "--allow-empty", "-m", "one")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := r.Status()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Push(st); err != nil {
		t.Fatalf("Push: %v", err)
	}
	if got := strings.TrimSpace(git(dir, "config", "branch.main.remote")); got != name {
		t.Fatalf("上游远程应是 %q，实际 %q", name, got)
	}
}

func TestNoRemoteWithLocalUpstream_PullWithSameNameTag(t *testing.T) {
	isolateGitConfig(t)
	dir, git := initFilesRepo(t)
	git(dir, "commit", "-q", "--allow-empty", "-m", "one")
	git(dir, "checkout", "-q", "-b", "feature")
	git(dir, "config", "branch.feature.remote", ".")
	git(dir, "config", "branch.feature.merge", "refs/heads/main")
	git(dir, "tag", "feature")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Pull(); err != nil {
		t.Fatalf("存在同名标签时拉取也应照常执行 git pull：%v", err)
	}
}
