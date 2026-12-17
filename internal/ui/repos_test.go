package ui

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/0xBB2B/gitpane/internal/gitx"
)

func TestOKeyOpensRepoPickerAndSwitches(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	isolateConfig(t)
	root := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, name)
		if out, err := exec.Command("git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		putFile(t, dir, name+".txt", []byte("x\n"))
	}
	m := New(root, Options{Depth: 2})
	m.w, m.h = 120, 30
	m = drain(m, m.Init())

	m = key(m, enter())
	if m.repo == nil || filepath.Base(m.repo.Root) != "alpha" {
		t.Fatalf("测试前提：应先选中 alpha：%+v", m.repo)
	}

	m = key(m, runes("o"))
	if !m.repoPicking {
		t.Fatalf("按 o 应打开仓库选择面板")
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "alpha") || !strings.Contains(view, "beta") {
		t.Fatalf("面板应列出 alpha 和 beta：\n%s", view)
	}

	m = key(m, tea.KeyMsg{Type: tea.KeyDown})
	m = key(m, enter())
	if m.repoPicking {
		t.Fatal("回车后应关闭面板")
	}
	if m.repo == nil || filepath.Base(m.repo.Root) != "beta" {
		t.Fatalf("应切换到 beta：%+v", m.repo)
	}
}

func TestOKeyInsideRepoShowsHint(t *testing.T) {
	m := newRepoModel(t)
	m = press(t, m, runes("o"))
	if m.repoPicking || !strings.Contains(m.msg, "启动目录本身就是仓库，没有可切换的子仓库") {
		t.Fatalf("仓库内按 o 应提示且不开面板：picking=%v msg=%q", m.repoPicking, m.msg)
	}
}

func newCfgSingleSubRepo(t *testing.T) Model {
	t.Helper()
	cfgIsolate(t)
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "-b", "main", filepath.Join(root, "alpha")).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	m := New(root, Options{Depth: 2})
	m.w, m.h = 120, 30
	return m
}

func scanResult(t *testing.T, m Model) scanMsg {
	t.Helper()
	repos, trunc := gitx.FindRepos(m.workspace, 2)
	if len(repos) != 1 {
		t.Fatalf("测试前提：应只找到一个仓库：%v", repos)
	}
	return scanMsg{repos, trunc}
}

func TestSingleRepoAutoOpenWaitsForConfigPanel(t *testing.T) {
	t.Run("面板空闲", func(t *testing.T) {
		m := newCfgSingleSubRepo(t)
		m = cfgOpen(t, m)
		m = send(m, scanResult(t, m))
		if !strings.Contains(cfgView(m), "git 配置") || m.repo != nil {
			t.Fatalf("扫描结果到达时面板应仍开着，也不应打开仓库：repo=%v\n%s", m.repo, cfgView(m))
		}
		if strings.Contains(cfgLast(m), "已打开") {
			t.Fatalf("面板开着时不应出现「已打开」：%q", cfgLast(m))
		}
		m = cfgEsc(m)
		if m.repo == nil || filepath.Base(m.repo.Root) != "alpha" || !strings.Contains(cfgView(m), "已打开 alpha") {
			t.Fatalf("关掉面板后应进入 alpha 并提示已打开：repo=%v\n%s", m.repo, cfgView(m))
		}
	})
	t.Run("正在输入", func(t *testing.T) {
		m := newCfgSingleSubRepo(t)
		m = key(cfgOpen(t, m), enter())
		m = cfgType(m, "Gina")
		m = send(m, scanResult(t, m))
		if last := cfgLast(m); !strings.Contains(last, "user.name · 全局") || !strings.Contains(last, "Gina") || m.repo != nil {
			t.Fatalf("扫描结果到达后应仍在编辑全局配置：repo=%v %q", m.repo, last)
		}
		m = key(cfgType(m, "x"), enter())
		if got, _ := cfgGit(t, m.workspace, "config", "--global", "user.name"); got != "Ginax" {
			t.Fatalf("全局 user.name 应为 Ginax，实际 %q", got)
		}
		m = cfgEsc(m)
		if m.repo == nil || !strings.Contains(cfgView(m), "已打开 alpha") {
			t.Fatalf("关掉面板后应进入 alpha 并提示已打开：repo=%v\n%s", m.repo, cfgView(m))
		}
	})
}

func TestSingleRepoAutoOpenAfterOtherCloseWays(t *testing.T) {
	closers := []struct {
		name string
		do   func(t *testing.T, m Model) Model
	}{
		{"q", func(t *testing.T, m Model) Model { return key(m, runes("q")) }},
		{"C", func(t *testing.T, m Model) Model { return key(m, runes("C")) }},
		{"点返回", func(t *testing.T, m Model) Model { return cfgClickText(t, m, m.h-2, "返回") }},
	}
	for _, c := range closers {
		t.Run(c.name, func(t *testing.T) {
			m := newCfgSingleSubRepo(t)
			m = cfgOpen(t, m)
			m = send(m, scanResult(t, m))
			m = c.do(t, m)
			if m.repo == nil || filepath.Base(m.repo.Root) != "alpha" || !strings.Contains(cfgView(m), "已打开 alpha") {
				t.Fatalf("关掉面板后应进入 alpha 并提示已打开：repo=%v\n%s", m.repo, cfgView(m))
			}
		})
	}
}
