package ui

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/0xBB2B/gitpane/internal/i18n"
)

func isolateConfig(t testing.TB) {
	t.Helper()
	dir := t.TempDir()
	// os.UserConfigDir 在 Linux 读 XDG_CONFIG_HOME、macOS 读 HOME、Windows 读 AppData，三个都要指向临时目录
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
}

func newRepoModel(t *testing.T) Model {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	isolateConfig(t)
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	m := New(dir, Options{})
	m.w, m.h = 120, 30
	return m
}

func press(t *testing.T, m Model, k tea.KeyMsg) Model {
	t.Helper()
	nm, _ := m.Update(k)
	return nm.(Model)
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestTabsStartOnGraphAndLabelOrder(t *testing.T) {
	m := newRepoModel(t)
	if m.tab != tabGraph {
		t.Fatalf("启动后应在图谱页，实际 %d", m.tab)
	}
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	var bar string
	for _, l := range lines[:min(4, len(lines))] {
		if strings.Contains(l, "图谱") && strings.Contains(l, "变更") && strings.Contains(l, "文件") {
			bar = l
			break
		}
	}
	if bar == "" {
		t.Fatalf("标签栏应含图谱、变更、文件：\n%s", strings.Join(lines[:min(4, len(lines))], "\n"))
	}
	if !(strings.Index(bar, "图谱") < strings.Index(bar, "变更") && strings.Index(bar, "变更") < strings.Index(bar, "文件")) {
		t.Fatalf("标签顺序应为 图谱、变更、文件：%q", bar)
	}
}

func TestTabSwitchKeys(t *testing.T) {
	tests := []struct {
		name string
		keys []tea.KeyMsg
		want []tab
	}{
		{"数字键", []tea.KeyMsg{runes("2"), runes("3"), runes("1")}, []tab{tabChanges, tabFiles, tabGraph}},
		{"Tab 循环", []tea.KeyMsg{{Type: tea.KeyTab}, {Type: tea.KeyTab}, {Type: tea.KeyTab}}, []tab{tabChanges, tabFiles, tabGraph}},
		{"Shift+Tab 循环", []tea.KeyMsg{{Type: tea.KeyShiftTab}, {Type: tea.KeyShiftTab}, {Type: tea.KeyShiftTab}}, []tab{tabChanges, tabFiles, tabGraph}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newRepoModel(t)
			for i, k := range tt.keys {
				m = press(t, m, k)
				if m.tab != tt.want[i] {
					t.Fatalf("第 %d 次按键后应在 %d，实际 %d", i+1, tt.want[i], m.tab)
				}
			}
		})
	}
}

func TestBranchKeyOutsideGraphShowsHint(t *testing.T) {
	const hint = "切换分支请到图谱页（按 1）"
	tests := []struct {
		name string
		key  string
	}{
		{"文件页", "3"},
		{"变更页", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newRepoModel(t)
			m = press(t, m, runes(tt.key))
			m = press(t, m, runes("b"))
			if !strings.Contains(m.msg, hint) {
				t.Fatalf("状态栏消息应含 %q，实际 %q", hint, m.msg)
			}
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			if !strings.Contains(lines[len(lines)-1], hint) {
				t.Fatalf("最后一行应含提示：%q", lines[len(lines)-1])
			}
			if m.picking {
				t.Fatal("非图谱页按 b 不应打开分支面板")
			}
		})
	}
}

func TestBranchKeyHintTranslations(t *testing.T) {
	tests := []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.ZhTW, "切換分支請到圖譜頁（按 1）"},
		{i18n.En, "Switch branches on the Graph tab (press 1)"},
		{i18n.Ja, "ブランチの切り替えはグラフ画面で（1 キー）"},
		{i18n.Ko, "브랜치 전환은 그래프 화면에서 (1 누르기)"},
	}
	for _, tt := range tests {
		t.Run(string(tt.lang), func(t *testing.T) {
			i18n.Set(tt.lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			m := newRepoModel(t)
			m = press(t, m, runes("3"))
			m = press(t, m, runes("b"))
			if !strings.Contains(m.msg, tt.want) {
				t.Fatalf("状态栏消息应含 %q，实际 %q", tt.want, m.msg)
			}
		})
	}
}

func TestNotRepoKeepsPlaceholder(t *testing.T) {
	isolateConfig(t)
	m := New(t.TempDir(), Options{})
	m.w, m.h = 120, 30
	if !strings.Contains(ansi.Strip(m.View()), "这里还不是 Git 仓库") {
		t.Fatal("非仓库目录应显示「这里还不是 Git 仓库」")
	}
}

func TestTabBarMouseClickSwitchesTab(t *testing.T) {
	tests := []struct {
		label string
		want  tab
	}{
		{"变更", tabChanges},
		{"文件", tabFiles},
		{"图谱", tabGraph},
	}
	m := newRepoModel(t)
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			bar := strings.Split(ansi.Strip(m.View()), "\n")[1]
			idx := strings.Index(bar, tt.label)
			if idx < 0 {
				t.Fatalf("标签栏没有 %q：%q", tt.label, bar)
			}
			x := ansi.StringWidth(bar[:idx])
			nm, _ := m.Update(tea.MouseMsg{X: x, Y: 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			m = nm.(Model)
			if m.tab != tt.want {
				t.Fatalf("点击 %q 后应在 %d，实际 %d", tt.label, tt.want, m.tab)
			}
		})
	}
}

func TestBranchKeyOnGraphOpensSwitchPicker(t *testing.T) {
	const hint = "切换分支请到图谱页（按 1）"
	m := newRepoModel(t)
	m = press(t, m, runes("2"))
	m = press(t, m, runes("1"))
	m = press(t, m, runes("b"))
	if !m.picking || !m.pickSwitchMode {
		t.Fatalf("图谱页按 b 应打开切换分支面板：picking=%v pickSwitchMode=%v", m.picking, m.pickSwitchMode)
	}
	if strings.Contains(m.msg, hint) {
		t.Fatalf("图谱页不应显示提示 %q", hint)
	}
}

func TestFilesSplitAdjustIsPerTab(t *testing.T) {
	m := newRepoModel(t)
	m.tab = tabFiles
	m.w = 120
	base := m.geom().listW
	otherBefore := m.split[tabChanges]

	m = press(t, m, runes(">"))
	if got := m.geom().listW; got <= base {
		t.Fatalf("按 > 后列表应变宽：%d -> %d", base, got)
	}
	if m.split[tabChanges] != otherBefore {
		t.Fatalf("变更页比例不应变化：%v -> %v", otherBefore, m.split[tabChanges])
	}
	if m.split[tabFiles].Wide <= 0 {
		t.Fatal("文件页应记下自己的比例")
	}

	m = press(t, m, runes("="))
	if got := m.geom().listW; got != base {
		t.Fatalf("按 = 应恢复默认宽度 %d，实际 %d", base, got)
	}
	if m.split[tabFiles] != (splitPref{}) {
		t.Fatalf("按 = 后文件页比例应清空：%v", m.split[tabFiles])
	}
	if m.split[tabChanges] != otherBefore {
		t.Fatalf("变更页比例不应变化：%v -> %v", otherBefore, m.split[tabChanges])
	}
}
