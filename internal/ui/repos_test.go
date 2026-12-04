package ui

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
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
