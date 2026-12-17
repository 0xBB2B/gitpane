package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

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

// waitBlink 并发执行 cmd（含批量命令里的每一个），返回其中的光标闪烁消息。
func waitBlink(t *testing.T, cmd tea.Cmd) cursor.BlinkMsg {
	t.Helper()
	ch := make(chan tea.Msg, 16)
	var run func(c tea.Cmd)
	run = func(c tea.Cmd) {
		if c == nil {
			return
		}
		go func() {
			msg := c()
			if b, ok := msg.(tea.BatchMsg); ok {
				for _, sub := range b {
					run(sub)
				}
				return
			}
			ch <- msg
		}()
	}
	run(cmd)
	timeout := time.After(3 * time.Second)
	for {
		select {
		case msg := <-ch:
			if b, ok := msg.(cursor.BlinkMsg); ok {
				return b
			}
		case <-timeout:
			t.Fatal("3 秒内没有收到光标闪烁消息")
		}
	}
}

func updateWith(m Model, msg tea.Msg) (Model, tea.Cmd) {
	nm, c := m.Update(msg)
	return nm.(Model), c
}

func openCommitInput(t *testing.T) (Model, tea.Cmd) {
	m, dir := newCfgRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgGit(t, dir, "add", "a.txt")
	m = refresh(m)
	m.tab = tabChanges
	if m.stagedCount() == 0 {
		t.Fatal("夹具应有已暂存文件")
	}
	m, cmd := updateWith(m, runes("c"))
	if !m.committing {
		t.Fatal("按 c 应打开提交信息输入框")
	}
	return m, cmd
}

func openTagInput(t *testing.T) (Model, tea.Cmd) {
	m, dir := newCfgRepo(t)
	cfgCommit(t, dir)
	m = refresh(m)
	m.tab = tabGraph
	m, cmd := updateWith(m, runes("T"))
	if !m.tagging {
		t.Fatal("按 T 应打开打标签输入框")
	}
	return m, cmd
}

func openIdentityInput(t *testing.T) (Model, tea.Cmd) {
	m, _ := newCfgRepo(t)
	m, cmd := updateWith(cfgOpen(t, m), enter())
	if !m.cfg.editing {
		t.Fatal("配置面板应进入输入状态")
	}
	return m, cmd
}

func TestInputCursorBlinks(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)

	openCommit := openCommitInput
	openTag := openTagInput
	openCfg := func(t *testing.T, remote string, downs int, k tea.KeyMsg) (Model, tea.Cmd) {
		var m Model
		if remote == "" {
			m, _ = newCfgRepo(t)
		} else {
			m, _ = newCfgRepo(t, remote)
		}
		m = cfgDown(cfgOpen(t, m), downs)
		m, cmd := updateWith(m, k)
		if !m.cfg.editing {
			t.Fatal("配置面板应进入输入状态")
		}
		return m, cmd
	}

	tests := []struct {
		name string
		open func(t *testing.T) (Model, tea.Cmd)
		esc  tea.KeyMsg
	}{
		{"提交信息", openCommit, tea.KeyMsg{Type: tea.KeyEsc}},
		{"打标签", openTag, tea.KeyMsg{Type: tea.KeyEsc}},
		{"配置面板改用户名", func(t *testing.T) (Model, tea.Cmd) { return openCfg(t, "", 0, enter()) }, tea.KeyMsg{Type: tea.KeyEsc}},
		{"配置面板新增远程", func(t *testing.T) (Model, tea.Cmd) { return openCfg(t, "", 0, runes("a")) }, tea.KeyMsg{Type: tea.KeyEsc}},
		{"配置面板改远程地址", func(t *testing.T) (Model, tea.Cmd) {
			return openCfg(t, "origin=https://h/r.git", 6, enter())
		}, tea.KeyMsg{Type: tea.KeyEsc}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, cmd := tt.open(t)
			if m.input.Cursor.Blink {
				t.Fatal("输入框刚打开时光标应显示")
			}
			shown := m.View()

			first := waitBlink(t, cmd)
			m, cmd = updateWith(m, first)
			if !m.input.Cursor.Blink {
				t.Fatal("第一次闪烁后光标应隐藏")
			}
			if cmd == nil {
				t.Fatal("闪烁后应继续安排下一次闪烁")
			}
			if m.View() == shown {
				t.Fatal("光标隐藏后画面应和显示时不同")
			}

			second := waitBlink(t, cmd)
			m, cmd = updateWith(m, second)
			if m.input.Cursor.Blink {
				t.Fatal("第二次闪烁后光标应重新显示")
			}
			if m.View() != shown {
				t.Fatal("光标重新显示后画面应和最初一致")
			}
			if cmd == nil {
				t.Fatal("闪烁后应继续安排下一次闪烁")
			}

			// 隐藏状态下打字：光标立刻显示，之前排队的闪烁作废，并重新计时
			pending := waitBlink(t, cmd)
			m, cmd = updateWith(m, pending)
			if !m.input.Cursor.Blink {
				t.Fatal("夹具应处在光标隐藏状态")
			}
			stale := waitBlink(t, cmd)
			m, typeCmd := updateWith(m, runes("z"))
			if m.input.Cursor.Blink {
				t.Fatal("打字后光标应立刻显示")
			}
			if typeCmd == nil {
				t.Fatal("打字后应重新开始闪烁计时")
			}
			m, _ = updateWith(m, stale)
			if m.input.Cursor.Blink {
				t.Fatal("打字之前排队的闪烁消息不应让光标隐藏")
			}

			// 关闭后，已排队的闪烁消息不再产生新的闪烁
			late := waitBlink(t, typeCmd)
			m, _ = updateWith(m, tt.esc)
			_, cmd = updateWith(m, late)
			if cmd != nil {
				t.Fatal("输入框关闭后不应继续安排闪烁")
			}
		})
	}
}

func TestInputCursorMoveShowsCursor(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	for _, k := range []tea.KeyMsg{{Type: tea.KeyLeft}, {Type: tea.KeyHome}, {Type: tea.KeyEnd}} {
		t.Run(k.String(), func(t *testing.T) {
			m, _ := openCommitInput(t)
			m, cmd := updateWith(m, runes("ab"))
			if k.Type == tea.KeyEnd {
				m, cmd = updateWith(m, tea.KeyMsg{Type: tea.KeyHome})
			}
			if cmd == nil {
				t.Fatal("打字、移动光标后应有闪烁计时")
			}
			m, cmd = updateWith(m, waitBlink(t, cmd))
			if !m.input.Cursor.Blink {
				t.Fatal("夹具应处在光标隐藏状态")
			}
			stale := waitBlink(t, cmd)
			m, moveCmd := updateWith(m, k)
			if m.input.Cursor.Blink {
				t.Fatalf("按 %s 移动光标后光标应立刻显示", k)
			}
			if moveCmd == nil {
				t.Fatal("移动光标后应重新开始闪烁计时")
			}
			m, _ = updateWith(m, stale)
			if m.input.Cursor.Blink {
				t.Fatal("移动之前排队的闪烁消息不应让光标隐藏")
			}
		})
	}
}

func TestInputCtrlVLeavesContentUnchanged(t *testing.T) {
	tests := []struct {
		name string
		open func(t *testing.T) (Model, tea.Cmd)
	}{
		{"提交信息", openCommitInput},
		{"打标签", openTagInput},
		{"配置面板改用户名", openIdentityInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := tt.open(t)
			m, _ = updateWith(m, runes("ab"))
			before, pos := m.input.Value(), m.input.Position()
			m, cmd := updateWith(m, tea.KeyMsg{Type: tea.KeyCtrlV})
			for _, c := range flattenCmds(cmd) {
				msg := c()
				if _, ok := msg.(cursor.BlinkMsg); ok {
					continue
				}
				var next tea.Cmd
				m, next = updateWith(m, msg)
				if next != nil {
					t.Fatalf("ctrl+v 的结果消息 %T 不应让输入框产生后续命令", msg)
				}
			}
			if got := m.input.Value(); got != before || m.input.Position() != pos {
				t.Fatalf("按 ctrl+v 后输入框内容应不变：%q -> %q，光标 %d -> %d", before, got, pos, m.input.Position())
			}
			if m.input.Err != nil {
				t.Fatalf("按 ctrl+v 后输入框不应记下剪贴板错误：%v", m.input.Err)
			}
		})
	}
}

func newDiscardModel(t *testing.T) (Model, string) {
	t.Helper()
	m := newRepoModel(t)
	dir := m.repo.Root
	putFile(t, dir, "a.txt", []byte("one\n"))
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-q", "-m", "one")
	putFile(t, dir, "a.txt", []byte("two\n"))
	putFile(t, dir, "b.txt", []byte("staged\n"))
	gitIn(t, dir, "add", "b.txt")
	m = drain(m, m.Init())
	m = key(m, runes("2"))
	for i := 0; i < 10; i++ {
		if r, ok := m.currentRow(); ok && r.kind == rowFile && r.sec == secChanges {
			return m, dir
		}
		m = key(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	t.Fatalf("测试前提：光标应落在「变更」下的文件上：\n%s", ansi.Strip(m.View()))
	return m, dir
}

func TestDiscardConfirmDoesNotSurviveCommitInput(t *testing.T) {
	for _, submit := range []bool{false, true} {
		t.Run(fmt.Sprintf("提交=%v", submit), func(t *testing.T) {
			m, dir := newDiscardModel(t)
			m = key(m, runes("x"))
			if !strings.Contains(ansi.Strip(m.View()), "再按一次 x") {
				t.Fatalf("测试前提：第一次 x 应出现确认提示：\n%s", ansi.Strip(m.View()))
			}
			m = key(m, runes("c"))
			if !m.committing {
				t.Fatal("测试前提：按 c 应打开提交输入框")
			}
			if submit {
				m = key(cfgType(m, "msg"), enter())
			} else {
				m = key(m, tea.KeyMsg{Type: tea.KeyEsc})
			}
			if r, ok := m.currentRow(); !ok || r.kind != rowFile || r.sec != secChanges {
				t.Fatalf("测试前提：光标应仍在「变更」下的文件上：%+v", r)
			}
			m = key(m, runes("x"))
			if !strings.Contains(ansi.Strip(m.View()), "再按一次 x") {
				t.Fatalf("输入之后第一次 x 应只显示确认提示：\n%s", ansi.Strip(m.View()))
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "two\n" {
				t.Fatalf("改动不应被放弃：%q", got)
			}
		})
	}
}
