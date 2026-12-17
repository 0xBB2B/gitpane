package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/0xBB2B/gitpane/internal/i18n"
)

var (
	reCfgKey  = regexp.MustCompile(`C\s+配置`)
	reHelpKey = regexp.MustCompile(`\?\s+帮助`)
	reHan     = regexp.MustCompile(`\p{Han}`)
)

func cfgIsolate(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	isolateConfig(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "0")
	_ = os.Unsetenv("GIT_CONFIG_COUNT")
	return global
}

func cfgGit(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("git %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	return strings.TrimSpace(string(out)), code
}

func newCfgRepo(t *testing.T, remotes ...string) (Model, string) {
	t.Helper()
	cfgIsolate(t)
	dir := t.TempDir()
	cfgGit(t, dir, "init", "-q", "-b", "main")
	for _, r := range remotes {
		name, url, _ := strings.Cut(r, "=")
		if out, code := cfgGit(t, dir, "remote", "add", name, url); code != 0 {
			t.Fatalf("remote add: %s", out)
		}
	}
	m := New(dir, Options{})
	m.w, m.h = 120, 30
	return drain(m, m.Init()), dir
}

func newCfgNoRepo(t *testing.T) (Model, string) {
	t.Helper()
	cfgIsolate(t)
	dir := t.TempDir()
	m := New(dir, Options{})
	m.w, m.h = 120, 30
	return drain(m, m.Init()), dir
}

func newCfgPicker(t *testing.T) Model {
	t.Helper()
	cfgIsolate(t)
	root := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		if out, err := exec.Command("git", "init", "-q", "-b", "main", filepath.Join(root, name)).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	}
	m := New(root, Options{Depth: 2})
	m.w, m.h = 120, 30
	m = drain(m, m.Init())
	if !m.repoPicking {
		t.Fatal("测试前提：应已打开选择仓库面板")
	}
	return m
}

func cfgLines(m Model) []string { return strings.Split(ansi.Strip(m.View()), "\n") }

func cfgLineIdx(m Model, sub string) int {
	for i, l := range cfgLines(m) {
		if strings.Contains(l, sub) {
			return i
		}
	}
	return -1
}

func cfgLine(t *testing.T, m Model, i int) string {
	t.Helper()
	ls := cfgLines(m)
	if i < 0 || i >= len(ls) {
		t.Fatalf("没有第 %d 行：\n%s", i, strings.Join(ls, "\n"))
	}
	return ls[i]
}

func cfgOpen(t *testing.T, m Model) Model {
	t.Helper()
	m = key(m, runes("C"))
	if !strings.Contains(ansi.Strip(m.View()), "git 配置") {
		t.Fatalf("按 C 应打开 git 配置面板：\n%s", ansi.Strip(m.View()))
	}
	return m
}

func cfgClickText(t *testing.T, m Model, y int, label string) Model {
	t.Helper()
	line := cfgLine(t, m, y)
	i := strings.Index(line, label)
	if i < 0 {
		t.Fatalf("第 %d 行没有 %q：%q", y, label, line)
	}
	return click(m, ansi.StringWidth(line[:i])+1, y, tea.MouseButtonLeft)
}

func cfgNoCmd(m Model, msg tea.Msg) Model {
	nm, _ := m.Update(msg)
	return nm.(Model)
}

func cfgType(m Model, s string) Model { return cfgNoCmd(m, runes(s)) }

func cfgClear(m Model) Model { return cfgNoCmd(m, tea.KeyMsg{Type: tea.KeyCtrlU}) }

func cfgDown(m Model, n int) Model {
	for i := 0; i < n; i++ {
		m = key(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	return m
}

func TestConfigPanelOpenClose(t *testing.T) {
	type env struct {
		name  string
		build func(t *testing.T) Model
		open  func(t *testing.T, m Model) Model
		back  string
	}
	tabKey := func(k string) func(t *testing.T, m Model) Model {
		return func(t *testing.T, m Model) Model { return cfgOpen(t, key(m, runes(k))) }
	}
	repo := func(t *testing.T) Model { m, _ := newCfgRepo(t); return m }
	noRepo := func(t *testing.T) Model { m, _ := newCfgNoRepo(t); return m }
	envs := []env{
		{"图谱页", repo, tabKey("1"), ""},
		{"变更页", repo, tabKey("2"), ""},
		{"文件页", repo, tabKey("3"), ""},
		{"非仓库界面", noRepo, func(t *testing.T, m Model) Model { return cfgOpen(t, m) }, "这里还不是 Git 仓库"},
		{"选择仓库面板", newCfgPicker, func(t *testing.T, m Model) Model { return cfgOpen(t, m) }, "选择仓库"},
	}
	closers := []struct {
		name string
		do   func(t *testing.T, m Model) Model
	}{
		{"Esc", func(t *testing.T, m Model) Model { return key(m, tea.KeyMsg{Type: tea.KeyEsc}) }},
		{"q", func(t *testing.T, m Model) Model { return key(m, runes("q")) }},
		{"C", func(t *testing.T, m Model) Model { return key(m, runes("C")) }},
		{"点返回", func(t *testing.T, m Model) Model { return cfgClickText(t, m, m.h-2, "返回") }},
	}
	for _, e := range envs {
		for _, c := range closers {
			t.Run(e.name+"/"+c.name, func(t *testing.T) {
				m := e.build(t)
				tab := m.tab
				m = e.open(t, m)
				tabOpened := m.tab
				m = c.do(t, m)
				view := ansi.Strip(m.View())
				if strings.Contains(view, "git 配置") {
					t.Fatalf("应已关闭面板：\n%s", view)
				}
				if e.back != "" && !strings.Contains(view, e.back) {
					t.Fatalf("应回到打开前的界面（含 %q）：\n%s", e.back, view)
				}
				if e.name == "选择仓库面板" && !m.repoPicking {
					t.Fatal("从选择仓库面板打开的，关闭后仍应是选择仓库面板")
				}
				if e.name != "选择仓库面板" && e.name != "非仓库界面" && m.tab != tabOpened {
					t.Fatalf("应回到打开前的标签页：打开前 %d，关闭后 %d（初始 %d）", tabOpened, m.tab, tab)
				}
			})
		}
	}
}

func TestConfigPanelCoversWholeScreen(t *testing.T) {
	m, _ := newCfgRepo(t)
	m = cfgOpen(t, m)
	view := ansi.Strip(m.View())
	for _, s := range []string{"图谱", "变更"} {
		if strings.Contains(view, s) {
			t.Fatalf("面板应盖住整屏，不应还有标签栏 %q：\n%s", s, view)
		}
	}
	if n := len(strings.Split(view, "\n")); n != m.h {
		t.Fatalf("面板应占满 %d 行，实际 %d", m.h, n)
	}
}

func TestConfigPanelHeader(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) (Model, string)
		want  string
	}{
		{"两个远程", func(t *testing.T) (Model, string) {
			return newCfgRepo(t, "origin=https://h/a.git", "up=https://h/b.git")
		}, "2 个远程"},
		{"没有远程", func(t *testing.T) (Model, string) { return newCfgRepo(t) }, "没有远程"},
		{"非仓库", newCfgNoRepo, "这里不是 Git 仓库，只有全局配置"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := tt.build(t)
			m.w = 260
			m = cfgOpen(t, m)
			l0 := cfgLine(t, m, 0)
			if !strings.Contains(l0, " git 配置 ") || !strings.Contains(l0, filepath.Base(dir)) || !strings.Contains(l0, tt.want) {
				t.Fatalf("第 1 行应含 git 配置、目录、%q：%q", tt.want, l0)
			}
			if strings.Index(l0, filepath.Base(dir)) > strings.LastIndex(l0, tt.want) {
				t.Fatalf("路径在左、状态在右：%q", l0)
			}
		})
	}
}

func TestConfigPanelOperationHint(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) (Model, string)
		want  string
	}{
		{"仓库内", func(t *testing.T) (Model, string) { return newCfgRepo(t) }, "↑↓ 或单击选择 · 回车修改 · a 新增远程 · x 删除远程 · Esc 返回"},
		{"非仓库", newCfgNoRepo, "↑↓ 或单击选择 · 回车修改 · Esc 返回"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := tt.build(t)
			m = cfgOpen(t, m)
			if l := strings.TrimSpace(cfgLine(t, m, 1)); l != tt.want {
				t.Fatalf("第 2 行应为 %q，实际 %q", tt.want, l)
			}
		})
	}
}

func TestConfigPanelLayoutInRepo(t *testing.T) {
	m, _ := newCfgRepo(t, "origin=https://h/a.git")
	m = cfgOpen(t, m)
	titles := []string{"用户名  user.name", "邮箱  user.email", "远程  remote"}
	idx := make([]int, len(titles))
	for i, s := range titles {
		idx[i] = cfgLineIdx(m, s)
		if idx[i] < 0 {
			t.Fatalf("缺少分组标题 %q：\n%s", s, strings.Join(cfgLines(m), "\n"))
		}
	}
	if idx[0] != 2 || idx[1] != 5 || idx[2] != 8 {
		t.Fatalf("三组应依次紧挨着排在第 3、6、9 行（组间不空行），实际下标 %v", idx)
	}
	for _, g := range idx[:2] {
		if !strings.Contains(cfgLine(t, m, g+1), "仓库级") || !strings.Contains(cfgLine(t, m, g+2), "全局") {
			t.Fatalf("标题下依次应是「仓库级」「全局」两行：%q / %q", cfgLine(t, m, g+1), cfgLine(t, m, g+2))
		}
	}
}

func TestConfigPanelLayoutNoRepo(t *testing.T) {
	m, _ := newCfgNoRepo(t)
	m = cfgOpen(t, m)
	if cfgLineIdx(m, "用户名  user.name") != 2 || cfgLineIdx(m, "邮箱  user.email") != 4 {
		t.Fatalf("非仓库应只有两组、每组标题后一行：\n%s", strings.Join(cfgLines(m), "\n"))
	}
	if !strings.Contains(cfgLine(t, m, 3), "全局") || !strings.Contains(cfgLine(t, m, 5), "全局") {
		t.Fatalf("每组只有「全局」一行")
	}
	view := ansi.Strip(m.View())
	if strings.Contains(view, "remote") || strings.Contains(view, "仓库级") {
		t.Fatalf("非仓库不应有远程组和仓库级行：\n%s", view)
	}
}

func TestConfigIdentityEffectiveRow(t *testing.T) {
	tests := []struct {
		name        string
		local, glob string
		wantLocal   []string
		wantGlobal  []string
	}{
		{"只设全局", "", "Gina", []string{"（未设置）"}, []string{"●", "生效", "Gina"}},
		{"两层都设", "Lena", "Gina", []string{"●", "生效", "Lena"}, []string{"已被仓库级覆盖", "Gina"}},
		{"只设仓库", "Lena", "", []string{"●", "生效", "Lena"}, []string{"（未设置）"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			if tt.local != "" {
				cfgGit(t, dir, "config", "--local", "user.name", tt.local)
			}
			if tt.glob != "" {
				cfgGit(t, dir, "config", "--global", "user.name", tt.glob)
			}
			m = cfgOpen(t, m)
			title := cfgLineIdx(m, "用户名  user.name")
			loc, glo := cfgLine(t, m, title+1), cfgLine(t, m, title+2)
			for _, w := range tt.wantLocal {
				if !strings.Contains(loc, w) {
					t.Fatalf("仓库行应含 %q：%q", w, loc)
				}
			}
			for _, w := range tt.wantGlobal {
				if !strings.Contains(glo, w) {
					t.Fatalf("全局行应含 %q：%q", w, glo)
				}
			}
			if tt.name == "只设全局" && strings.Contains(loc, "●") {
				t.Fatalf("仓库行不应是生效行：%q", loc)
			}
			if tt.name == "两层都设" && strings.Contains(glo, "●") {
				t.Fatalf("被覆盖的全局行不应是生效行：%q", glo)
			}
		})
	}
}

func TestConfigIdentityTitleStatus(t *testing.T) {
	t.Run("两层都没设", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = cfgOpen(t, m)
		if l := cfgLine(t, m, cfgLineIdx(m, "邮箱  user.email")); !strings.Contains(l, "两层都没设置") {
			t.Fatalf("标题行应含「两层都没设置」：%q", l)
		}
	})
	t.Run("环境变量提供的生效值", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "user.email")
		t.Setenv("GIT_CONFIG_VALUE_0", "ci@example.com")
		m = cfgOpen(t, m)
		l := cfgLine(t, m, cfgLineIdx(m, "邮箱  user.email"))
		if !strings.Contains(l, "生效值来自其他配置：ci@example.com") || strings.Contains(l, "两层都没设置") {
			t.Fatalf("标题行应含「生效值来自其他配置：ci@example.com」：%q", l)
		}
	})
}

func TestConfigCursorStart(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) (Model, string)
		want  string
	}{
		{"仓库内在用户名仓库行", func(t *testing.T) (Model, string) { return newCfgRepo(t) }, "user.name · 仓库级"},
		{"非仓库在用户名全局行", newCfgNoRepo, "user.name · 全局"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := tt.build(t)
			m = key(cfgOpen(t, m), enter())
			if !strings.Contains(ansi.Strip(m.View()), tt.want) {
				t.Fatalf("回车应进入 %q：\n%s", tt.want, ansi.Strip(m.View()))
			}
		})
	}
}

func TestConfigCursorMove(t *testing.T) {
	down := tea.KeyMsg{Type: tea.KeyDown}
	up := tea.KeyMsg{Type: tea.KeyUp}
	tests := []struct {
		name string
		keys []tea.KeyMsg
		want string
	}{
		{"下一次到用户名全局行", []tea.KeyMsg{down}, "user.name · 全局"},
		{"跨组跳过标题到邮箱仓库行", []tea.KeyMsg{down, down}, "user.email · 仓库级"},
		{"j 同 ↓", []tea.KeyMsg{runes("j"), runes("j")}, "user.email · 仓库级"},
		{"k 同 ↑", []tea.KeyMsg{runes("j"), runes("j"), runes("k")}, "user.name · 全局"},
		{"↑ 跨组跳过标题", []tea.KeyMsg{down, down, up}, "user.name · 全局"},
		{"顶部再 ↑ 不动", []tea.KeyMsg{up}, "user.name · 仓库级"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newCfgRepo(t)
			m = cfgOpen(t, m)
			for _, k := range tt.keys {
				m = key(m, k)
			}
			m = key(m, enter())
			if !strings.Contains(ansi.Strip(m.View()), tt.want) {
				t.Fatalf("回车应进入 %q：\n%s", tt.want, ansi.Strip(m.View()))
			}
		})
	}
}

func TestConfigClickOnlyMovesCursor(t *testing.T) {
	t.Run("点分组标题光标不动", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = cfgOpen(t, m)
		m = key(m, runes("j"))
		m = click(m, 4, cfgLineIdx(m, "邮箱  user.email"), tea.MouseButtonLeft)
		if strings.Contains(ansi.Strip(m.View()), "保存到") {
			t.Fatal("点标题不应进入修改")
		}
		m = key(m, enter())
		if !strings.Contains(ansi.Strip(m.View()), "user.name · 全局") {
			t.Fatalf("光标应仍在用户名全局行：\n%s", ansi.Strip(m.View()))
		}
	})
	t.Run("单击一行只移光标", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = cfgOpen(t, m)
		y := cfgLineIdx(m, "邮箱  user.email") + 1
		m = click(m, 4, y, tea.MouseButtonLeft)
		if strings.Contains(ansi.Strip(m.View()), "保存到") {
			t.Fatal("单击不应进入修改")
		}
		m = key(m, enter())
		if !strings.Contains(ansi.Strip(m.View()), "user.email · 仓库级") {
			t.Fatalf("光标应已移到邮箱仓库行：\n%s", ansi.Strip(m.View()))
		}
	})
}

func TestConfigButtons(t *testing.T) {
	tests := []struct {
		name    string
		build   func(t *testing.T) (Model, string)
		downs   int
		want    []string
		notWant []string
	}{
		{"用户名行", func(t *testing.T) (Model, string) { return newCfgRepo(t, "origin=https://h/a.git") }, 0,
			[]string{"✎ 修改", "+ 新增远程", "返回"}, []string{"删除远程"}},
		{"远程行", func(t *testing.T) (Model, string) { return newCfgRepo(t, "origin=https://h/a.git") }, 4,
			[]string{"✎ 修改", "+ 新增远程", "✕ 删除远程", "返回"}, nil},
		{"非仓库", newCfgNoRepo, 0, []string{"✎ 修改", "返回"}, []string{"新增远程", "删除远程"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := tt.build(t)
			m = cfgDown(cfgOpen(t, m), tt.downs)
			l := cfgLine(t, m, m.h-2)
			for _, w := range tt.want {
				if !strings.Contains(l, w) {
					t.Fatalf("按钮行应含 %q：%q", w, l)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(l, w) {
					t.Fatalf("按钮行不应含 %q：%q", w, l)
				}
			}
		})
	}
}

func TestConfigFooterNote(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) (Model, string)
		want  string
	}{
		{"仓库内", func(t *testing.T) (Model, string) { return newCfgRepo(t) }, "仓库级的值优先于全局 · 把值清空再保存 = 删除这一层的配置"},
		{"非仓库", newCfgNoRepo, "把值清空再保存 = 删除全局的这项配置"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := tt.build(t)
			m = cfgOpen(t, m)
			if l := cfgLine(t, m, m.h-1); !strings.Contains(l, tt.want) {
				t.Fatalf("最后一行应含 %q：%q", tt.want, l)
			}
		})
	}
}

func TestConfigRemoteGroupDisplay(t *testing.T) {
	t.Run("原样显示地址", func(t *testing.T) {
		m, _ := newCfgRepo(t, "origin=https://user:token@host/repo.git", "up=git@host:o/r.git")
		m = cfgOpen(t, m)
		for _, w := range []string{"origin", "https://user:token@host/repo.git", "up", "git@host:o/r.git"} {
			if !strings.Contains(ansi.Strip(m.View()), w) {
				t.Fatalf("应显示 %q：\n%s", w, ansi.Strip(m.View()))
			}
		}
		l := cfgLine(t, m, cfgLineIdx(m, "origin"))
		if !strings.Contains(l, "https://user:token@host/repo.git") {
			t.Fatalf("名字和地址应在同一行：%q", l)
		}
	})
	t.Run("没有远程", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = cfgOpen(t, m)
		if !strings.Contains(ansi.Strip(m.View()), "（没有远程，按 a 新增）") {
			t.Fatalf("应提示没有远程：\n%s", ansi.Strip(m.View()))
		}
	})
}

func TestConfigEditOpensWithPrefill(t *testing.T) {
	tests := []struct {
		name  string
		downs int
		click bool
		label string
		save  string
	}{
		{"回车改仓库级", 0, false, "user.name · 仓库级", "保存到仓库级"},
		{"回车改全局", 1, false, "user.name · 全局", "保存到全局"},
		{"回车改邮箱仓库级", 2, false, "user.email · 仓库级", "保存到仓库级"},
		{"点修改按钮", 0, true, "user.name · 仓库级", "保存到仓库级"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			cfgGit(t, dir, "config", "--local", "user.name", "Local Val")
			cfgGit(t, dir, "config", "--global", "user.name", "Global Val")
			cfgGit(t, dir, "config", "--local", "user.email", "local@x")
			m = cfgDown(cfgOpen(t, m), tt.downs)
			if tt.click {
				m = cfgClickText(t, m, m.h-2, "✎ 修改")
			} else {
				m = key(m, enter())
			}
			view := ansi.Strip(m.View())
			for _, w := range []string{tt.label, tt.save, "取消"} {
				if !strings.Contains(view, w) {
					t.Fatalf("修改界面应含 %q：\n%s", w, view)
				}
			}
			if !strings.Contains(cfgLine(t, m, 1), "回车保存 · 把值清空再保存 = 删除这一层的配置 · Esc 取消") {
				t.Fatalf("第 2 行应换成修改提示：%q", cfgLine(t, m, 1))
			}
			prefill := map[string]string{"user.name · 仓库级": "Local Val", "user.name · 全局": "Global Val", "user.email · 仓库级": "local@x"}[tt.label]
			if !strings.Contains(view, prefill) {
				t.Fatalf("输入框应预填 %q：\n%s", prefill, view)
			}
		})
	}
}

func TestConfigSaveWritesLayer(t *testing.T) {
	tests := []struct {
		name      string
		downs     int
		flag      string
		key       string
		msg       string
		rowOffset int
	}{
		{"用户名仓库级", 0, "--local", "user.name", "已保存仓库级的 user.name", 1},
		{"用户名全局", 1, "--global", "user.name", "已保存全局的 user.name", 2},
		{"邮箱仓库级", 2, "--local", "user.email", "已保存仓库级的 user.email", 1},
		{"邮箱全局", 3, "--global", "user.email", "已保存全局的 user.email", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			m = cfgDown(cfgOpen(t, m), tt.downs)
			m = cfgType(key(m, enter()), "Zhang San")
			m = key(m, enter())
			if got, _ := cfgGit(t, dir, "config", tt.flag, "--get", tt.key); got != "Zhang San" {
				t.Fatalf("%s %s 应为 Zhang San，实际 %q", tt.flag, tt.key, got)
			}
			if !strings.Contains(cfgLine(t, m, m.h-1), tt.msg) {
				t.Fatalf("最后一行应含 %q：%q", tt.msg, cfgLine(t, m, m.h-1))
			}
			if strings.Contains(ansi.Strip(m.View()), "保存到") {
				t.Fatal("保存后应回到列表")
			}
			titleText := "邮箱  user.email"
			if tt.key == "user.name" {
				titleText = "用户名  user.name"
			}
			title := cfgLineIdx(m, titleText)
			row := cfgLine(t, m, title+tt.rowOffset)
			if !strings.Contains(row, "Zhang San") || !strings.Contains(row, "●") || !strings.Contains(row, "生效") {
				t.Fatalf("该层应按新值显示为生效行：%q", row)
			}
		})
	}
}

func TestConfigClearDeletesLayer(t *testing.T) {
	tests := []struct {
		name   string
		preset bool
		downs  int
		flag   string
		key    string
		hint   string
		msg    string
	}{
		{"仓库级已设置", true, 0, "--local", "user.name", "已清空：回车后删除仓库级的 user.name", "已删除仓库级的 user.name"},
		{"仓库级本来没设", false, 0, "--local", "user.name", "已清空：回车后删除仓库级的 user.name", "已删除仓库级的 user.name"},
		{"全局已设置", true, 1, "--global", "user.name", "已清空：回车后删除全局的 user.name", "已删除全局的 user.name"},
		{"邮箱全局本来没设", false, 3, "--global", "user.email", "已清空：回车后删除全局的 user.email", "已删除全局的 user.email"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			if tt.preset {
				cfgGit(t, dir, "config", tt.flag, tt.key, "Old")
			}
			m = cfgDown(cfgOpen(t, m), tt.downs)
			m = key(m, enter())
			m = cfgClear(m)
			if !strings.Contains(ansi.Strip(m.View()), tt.hint) {
				t.Fatalf("清空后应提示 %q：\n%s", tt.hint, ansi.Strip(m.View()))
			}
			m = key(m, enter())
			if !strings.Contains(cfgLine(t, m, m.h-1), tt.msg) {
				t.Fatalf("最后一行应含 %q：%q", tt.msg, cfgLine(t, m, m.h-1))
			}
			if out, code := cfgGit(t, dir, "config", tt.flag, "--get", tt.key); code != 1 {
				t.Fatalf("该层应已删除（退出码 1），实际 %d %q", code, out)
			}
		})
	}
}

func TestConfigClearKeepsOtherLayer(t *testing.T) {
	m, dir := newCfgRepo(t)
	cfgGit(t, dir, "config", "--local", "user.name", "Lena")
	cfgGit(t, dir, "config", "--global", "user.name", "Gina")
	m = key(cfgOpen(t, m), enter())
	m = key(cfgClear(m), enter())
	if got, _ := cfgGit(t, dir, "config", "--global", "user.name"); got != "Gina" {
		t.Fatalf("全局值应保持，实际 %q", got)
	}
	title := cfgLineIdx(m, "用户名  user.name")
	if row := cfgLine(t, m, title+2); !strings.Contains(row, "●") || !strings.Contains(row, "生效") {
		t.Fatalf("仓库级删除后全局行应成为生效行：%q", row)
	}
}

func TestConfigEditCancel(t *testing.T) {
	cancels := []struct {
		name string
		do   func(t *testing.T, m Model) Model
	}{
		{"Esc", func(t *testing.T, m Model) Model { return key(m, tea.KeyMsg{Type: tea.KeyEsc}) }},
		{"点取消", func(t *testing.T, m Model) Model { return cfgClickText(t, m, m.h-2, "取消") }},
	}
	for _, c := range cancels {
		t.Run(c.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			cfgGit(t, dir, "config", "--local", "user.name", "Keep")
			m = key(cfgOpen(t, m), enter())
			m = cfgType(m, "Changed")
			m = c.do(t, m)
			view := ansi.Strip(m.View())
			if strings.Contains(view, "保存到") || !strings.Contains(view, "git 配置") {
				t.Fatalf("取消应回到列表而不是关闭面板：\n%s", view)
			}
			if got, _ := cfgGit(t, dir, "config", "--local", "user.name"); got != "Keep" {
				t.Fatalf("取消不应保存，实际 %q", got)
			}
			if !strings.Contains(view, "Keep") || strings.Contains(view, "Changed") {
				t.Fatalf("列表应显示原值：\n%s", view)
			}
		})
	}
}

func TestConfigSaveGlobalFailureShowsGitError(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("目录权限在 Windows 和 root 下不生效")
	}
	m, dir := newCfgRepo(t)
	global := os.Getenv("GIT_CONFIG_GLOBAL")
	cfgGit(t, dir, "config", "--global", "user.name", "Old")
	gdir := filepath.Dir(global)
	if err := os.Chmod(gdir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(gdir, 0o755) })
	m = cfgDown(cfgOpen(t, m), 1)
	m = cfgType(key(m, enter()), "New")
	m = key(m, enter())
	if l := cfgLine(t, m, m.h-1); !strings.Contains(l, "could not lock config file") {
		t.Fatalf("最后一行应显示 git 原文报错：%q", l)
	}
	view := ansi.Strip(m.View())
	if strings.Contains(view, "保存到") || !strings.Contains(view, "Old") || strings.Contains(view, "New") {
		t.Fatalf("应回到列表且值不变：\n%s", view)
	}
	if got, _ := cfgGit(t, dir, "config", "--global", "user.name"); got != "Old" {
		t.Fatalf("全局值应不变，实际 %q", got)
	}
}

func TestConfigNoRepoEditAndKeys(t *testing.T) {
	t.Run("a x 无反应", func(t *testing.T) {
		m, _ := newCfgNoRepo(t)
		m = cfgOpen(t, m)
		before := ansi.Strip(m.View())
		for _, k := range []string{"a", "x"} {
			m = key(m, runes(k))
			if got := ansi.Strip(m.View()); got != before {
				t.Fatalf("按 %s 画面应不变：\n%s", k, got)
			}
		}
	})
	t.Run("保存全局", func(t *testing.T) {
		m, dir := newCfgNoRepo(t)
		m = key(cfgOpen(t, m), enter())
		view := ansi.Strip(m.View())
		if !strings.Contains(view, "保存到全局") || !strings.Contains(cfgLine(t, m, 1), "回车保存") {
			t.Fatalf("应进入全局修改：\n%s", view)
		}
		m = key(cfgType(m, "Zed"), enter())
		if got, _ := cfgGit(t, dir, "config", "--global", "user.name"); got != "Zed" {
			t.Fatalf("全局 user.name 应为 Zed，实际 %q", got)
		}
		if !strings.Contains(cfgLine(t, m, m.h-1), "已保存全局的 user.name") {
			t.Fatalf("消息不对：%q", cfgLine(t, m, m.h-1))
		}
	})
}

func TestConfigStatusBarEntry(t *testing.T) {
	check := func(t *testing.T, m Model) {
		t.Helper()
		l := cfgLine(t, m, m.h-1)
		c, h := reCfgKey.FindStringIndex(l), reHelpKey.FindStringIndex(l)
		if c == nil || h == nil || c[0] >= h[0] {
			t.Fatalf("状态栏应有「C 配置」且在「? 帮助」左边：%q", l)
		}
		m = cfgClickText(t, m, m.h-1, l[c[0]:c[1]])
		if !strings.Contains(ansi.Strip(m.View()), "git 配置") {
			t.Fatalf("点「C 配置」应打开面板：\n%s", ansi.Strip(m.View()))
		}
	}
	for _, k := range []string{"1", "2", "3"} {
		t.Run("标签页"+k, func(t *testing.T) {
			m, _ := newCfgRepo(t)
			check(t, key(m, runes(k)))
		})
	}
	t.Run("非仓库界面", func(t *testing.T) {
		m, _ := newCfgNoRepo(t)
		check(t, m)
	})
}

func TestConfigPickerHint(t *testing.T) {
	m := newCfgPicker(t)
	if l := strings.TrimRight(cfgLine(t, m, 1), " "); !strings.HasSuffix(l, " · C 配置") {
		t.Fatalf("选择仓库面板第 2 行应以「 · C 配置」结尾：%q", l)
	}
}

func TestConfigHelpListsC(t *testing.T) {
	m, _ := newCfgRepo(t)
	m.h = 60
	m = key(m, runes("?"))
	i := cfgLineIdx(m, "切换子目录里的仓库")
	if i < 0 {
		t.Fatalf("帮助页应有 o 的说明：\n%s", ansi.Strip(m.View()))
	}
	next := strings.TrimSpace(cfgLine(t, m, i+1))
	if !strings.HasPrefix(next, "C") || !strings.Contains(next, "查看 / 修改 git 配置（用户名、邮箱、远程）") {
		t.Fatalf("o 的下一行应是 C 的说明：%q", next)
	}
}

func belowHeader(view string) string {
	_, rest, _ := strings.Cut(view, "\n")
	return rest
}

func TestConfigNoRepoNothingSetTitle(t *testing.T) {
	m, _ := newCfgNoRepo(t)
	m = cfgOpen(t, m)
	for _, g := range []string{"用户名  user.name", "邮箱  user.email"} {
		l := cfgLine(t, m, cfgLineIdx(m, g))
		if !strings.Contains(l, "没有设置") || strings.Contains(l, "两层都没设置") {
			t.Fatalf("非仓库全局没设时标题行应写「没有设置」：%q", l)
		}
	}
}

func TestConfigPanelEnglishHasNoChinese(t *testing.T) {
	i18n.Set(i18n.En)
	t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
	builds := []struct {
		name  string
		build func(t *testing.T) (Model, string)
	}{
		{"仓库内", func(t *testing.T) (Model, string) { return newCfgRepo(t) }},
		{"非仓库", newCfgNoRepo},
	}
	for _, b := range builds {
		t.Run(b.name, func(t *testing.T) {
			m, _ := b.build(t)
			m = key(m, runes("C"))
			view := ansi.Strip(m.View())
			if !strings.Contains(view, "user.name") {
				t.Fatalf("应已打开面板：\n%s", view)
			}
			if reHan.MatchString(belowHeader(view)) {
				t.Fatalf("列表界面有简体中文残留：\n%s", view)
			}
			m = key(m, enter())
			if view = ansi.Strip(m.View()); reHan.MatchString(belowHeader(view)) {
				t.Fatalf("修改界面有简体中文残留：\n%s", view)
			}
		})
	}
}

func TestConfigOpenFromRepoPickerWithoutRepoShowsOnlyGlobal(t *testing.T) {
	m := newCfgPicker(t)
	if m.repo != nil {
		t.Fatal("测试前提：还没选中仓库")
	}
	m = cfgOpen(t, m)
	title := cfgLineIdx(m, "用户名  user.name")
	if title < 0 || !strings.Contains(cfgLine(t, m, title+1), "全局") || cfgLineIdx(m, "邮箱  user.email") != title+2 {
		t.Fatalf("应只有用户名、邮箱各一行「全局」：\n%s", ansi.Strip(m.View()))
	}
	view := ansi.Strip(m.View())
	if strings.Contains(view, "仓库级") || strings.Contains(view, "remote") {
		t.Fatalf("不应有仓库级行和远程组：\n%s", view)
	}
}

func TestConfigSaveByClickingButton(t *testing.T) {
	m, dir := newCfgRepo(t)
	m = key(cfgOpen(t, m), enter())
	m = cfgType(m, "Click Save")
	m = cfgClickText(t, m, m.h-2, "✓ 保存到仓库级")
	if got, _ := cfgGit(t, dir, "config", "--local", "user.name"); got != "Click Save" {
		t.Fatalf("点保存按钮应写入仓库级，实际 %q", got)
	}
	if !strings.Contains(cfgLine(t, m, m.h-1), "已保存仓库级的 user.name") {
		t.Fatalf("消息不对：%q", cfgLine(t, m, m.h-1))
	}
}

func TestConfigValueShadowedByOtherSource(t *testing.T) {
	m, dir := newCfgRepo(t)
	cfgGit(t, dir, "config", "--global", "user.email", "a@x")
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "user.email")
	t.Setenv("GIT_CONFIG_VALUE_0", "ci@example.com")
	m = cfgOpen(t, m)
	title := cfgLineIdx(m, "邮箱  user.email")
	if l := cfgLine(t, m, title); !strings.Contains(l, "生效值来自其他配置：ci@example.com") {
		t.Fatalf("标题行应写生效值：%q", l)
	}
	if l := cfgLine(t, m, title+2); !strings.Contains(l, "a@x") || !strings.Contains(l, "已被其他配置覆盖") {
		t.Fatalf("全局行应含「已被其他配置覆盖」：%q", l)
	}
	for _, i := range []int{title + 1, title + 2} {
		if l := cfgLine(t, m, i); strings.Contains(l, "生效") || strings.Contains(l, "●") {
			t.Fatalf("两行都不应是生效行：%q", l)
		}
	}
}

func TestConfigStatusBarClickMatchesDrawnPosition(t *testing.T) {
	build := func(t *testing.T) Model {
		m := newCfgPicker(t)
		m = key(m, enter())
		if m.repo == nil || m.workspace == "" {
			t.Fatal("测试前提：子仓库模式下已选中仓库")
		}
		return m
	}
	col := func(line string, re *regexp.Regexp) int {
		loc := re.FindStringIndex(line)
		if loc == nil {
			return -1
		}
		return ansi.StringWidth(line[:loc[0]])
	}
	reO := regexp.MustCompile(`o\s+仓库`)
	for _, w := range []int{30, 36, 40, 120} {
		t.Run(fmt.Sprintf("w=%d", w), func(t *testing.T) {
			m := build(t)
			m.w = w
			m.msg = ""
			line := cfgLine(t, m, m.h-1)
			c := col(line, reCfgKey)
			if c < 0 {
				t.Fatalf("状态栏应画出「C 配置」：%q", line)
			}
			if got := ansi.Strip(click(m, c, m.h-1, tea.MouseButtonLeft).View()); !strings.Contains(got, "git 配置") {
				t.Fatalf("点画出来的「C」位置应打开面板：\n%s", got)
			}
			for name, re := range map[string]*regexp.Regexp{"o 仓库": reO, "? 帮助": reHelpKey} {
				if x := col(line, re); x >= 0 {
					if got := ansi.Strip(click(m, x, m.h-1, tea.MouseButtonLeft).View()); strings.Contains(got, "git 配置") {
						t.Fatalf("点「%s」不应打开配置面板：%q", name, line)
					}
				}
			}
		})
	}
}

func TestConfigEditSurvivesNarrowResize(t *testing.T) {
	m, _ := newCfgRepo(t)
	m = cfgType(key(cfgOpen(t, m), enter()), "ab")
	m = send(m, tea.WindowSizeMsg{Width: 60, Height: 30})
	l := cfgLine(t, m, m.h-1)
	if !strings.Contains(l, "user.name · 仓库级") || !strings.Contains(l, "ab") || strings.Contains(l, "…") {
		t.Fatalf("变窄后输入行应完整显示标签和值：%q", l)
	}
}

func lastToken(t *testing.T, view string, re *regexp.Regexp) string {
	t.Helper()
	all := re.FindAllString(view, -1)
	if len(all) == 0 {
		t.Fatalf("画面里找不到 %v：\n%s", re, view)
	}
	return all[len(all)-1]
}

func TestCursorRowStaysVisibleAfterShrink(t *testing.T) {
	const shortH = 10
	shrink := func(m Model) Model { return send(m, tea.WindowSizeMsg{Width: m.w, Height: shortH}) }
	tall := func(m Model) Model { m.h = 60; return m }

	t.Run("配置面板", func(t *testing.T) {
		m, _ := newCfgRepo(t, "r1=https://h/r1.git", "r2=https://h/r2.git", "r3=https://h/r3.git", "r4=https://h/r4.git", "r5=https://h/r5.git")
		m = cfgOpen(t, tall(m))
		m = cfgDown(m, 4+4)
		want := lastToken(t, ansi.Strip(m.View()), regexp.MustCompile(`https://h/r\d\.git`))
		if want != "https://h/r5.git" {
			t.Fatalf("测试前提：光标应在最后一个远程，实际最后一个远程是 %s", want)
		}
		m = shrink(m)
		if v := ansi.Strip(m.View()); !strings.Contains(v, "https://h/r5.git") {
			t.Fatalf("窗口变矮后光标行应仍可见：\n%s", v)
		}
	})
	t.Run("选择仓库面板", func(t *testing.T) {
		cfgIsolate(t)
		root := t.TempDir()
		for i := 1; i <= 14; i++ {
			if out, err := exec.Command("git", "init", "-q", "-b", "main", filepath.Join(root, fmt.Sprintf("rp%02d", i))).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
		}
		m := New(root, Options{Depth: 2})
		m.w, m.h = 120, 60
		m = drain(m, m.Init())
		if !m.repoPicking {
			t.Fatal("测试前提：应已打开选择仓库面板")
		}
		m = cfgDown(m, 13)
		want := lastToken(t, ansi.Strip(m.View()), regexp.MustCompile(`rp\d\d`))
		m = shrink(m)
		if v := ansi.Strip(m.View()); !strings.Contains(v, want) {
			t.Fatalf("窗口变矮后光标行 %s 应仍可见：\n%s", want, v)
		}
	})
	t.Run("选择仓库面板上叠配置面板缩窗后关闭", func(t *testing.T) {
		cfgIsolate(t)
		root := t.TempDir()
		for i := 1; i <= 25; i++ {
			if out, err := exec.Command("git", "init", "-q", "-b", "main", filepath.Join(root, fmt.Sprintf("rq%02d", i))).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
		}
		m := New(root, Options{Depth: 2})
		m.w, m.h = 120, 60
		m = drain(m, m.Init())
		if !m.repoPicking {
			t.Fatal("测试前提：应已打开选择仓库面板")
		}
		m = cfgDown(m, 22)
		want := lastToken(t, ansi.Strip(m.View()), regexp.MustCompile(`rq\d\d`))
		if want != "rq25" {
			t.Fatalf("测试前提：光标应在靠下的一项，实际列表最后一项 %s", want)
		}
		m = cfgOpen(t, m)
		m = shrink(m)
		m = key(m, tea.KeyMsg{Type: tea.KeyEsc})
		v := ansi.Strip(m.View())
		if !m.repoPicking || !strings.Contains(v, "选择仓库") || !strings.Contains(v, "rq23") {
			t.Fatalf("关闭配置面板后应回到选择仓库面板，且光标行 rq23 仍可见：\n%s", v)
		}
	})
	t.Run("切换工作区面板", func(t *testing.T) {
		cfgIsolate(t)
		base := t.TempDir()
		main := filepath.Join(base, "app")
		_ = os.MkdirAll(main, 0o755)
		cfgGit(t, main, "init", "-q", "-b", "main")
		cfgGit(t, main, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init")
		for i := 1; i <= 9; i++ {
			if out, code := cfgGit(t, main, "worktree", "add", "-q", "-b", fmt.Sprintf("wtb%d", i), filepath.Join(base, fmt.Sprintf("app-wtb%d", i))); code != 0 {
				t.Fatalf("worktree add: %s", out)
			}
		}
		m := New(main, Options{})
		m.w, m.h = 120, 60
		m = drain(m, m.Init())
		m.worktrees, _ = m.repo.Worktrees()
		m = key(m, runes("t"))
		if !m.wtPicking {
			t.Fatal("测试前提：应已打开工作区面板")
		}
		m = cfgDown(m, 9)
		want := lastToken(t, ansi.Strip(m.View()), regexp.MustCompile(`wtb\d`))
		m = shrink(m)
		if v := ansi.Strip(m.View()); !strings.Contains(v, want) {
			t.Fatalf("窗口变矮后光标行 %s 应仍可见：\n%s", want, v)
		}
	})
	t.Run("查看分支面板", func(t *testing.T) {
		m, dir := newCfgRepo(t)
		cfgGit(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init")
		for i := 1; i <= 14; i++ {
			cfgGit(t, dir, "branch", fmt.Sprintf("brx%02d", i))
		}
		m.h = 60
		m = drain(m, m.Init())
		m = key(m, runes("b"))
		if !m.picking {
			t.Fatal("测试前提：应已打开分支面板")
		}
		m = key(m, runes("G"))
		want := lastToken(t, ansi.Strip(m.View()), regexp.MustCompile(`brx\d\d`))
		m = shrink(m)
		if v := ansi.Strip(m.View()); !strings.Contains(v, want) {
			t.Fatalf("窗口变矮后光标行 %s 应仍可见：\n%s", want, v)
		}
	})
}

func TestConfigStaleLoadDoesNotOverrideNewer(t *testing.T) {
	m, dir := newCfgRepo(t)
	cfgGit(t, dir, "config", "--local", "user.name", "stale-x")
	nm, cmdA := m.Update(runes("C"))
	m = nm.(Model)
	msgsA := runCmds([]tea.Cmd{cmdA})
	m = key(m, tea.KeyMsg{Type: tea.KeyEsc})

	cfgGit(t, dir, "config", "--local", "user.name", "fresh-y")
	nm, cmdB := m.Update(runes("C"))
	m = nm.(Model)
	msgsB := runCmds([]tea.Cmd{cmdB})

	for _, msg := range append(msgsB, msgsA...) {
		nm, _ := m.Update(msg)
		m = nm.(Model)
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "fresh-y") || strings.Contains(view, "stale-x") {
		t.Fatalf("应显示后一次读取的结果：\n%s", view)
	}
}

func cfgCommit(t *testing.T, dir string) {
	t.Helper()
	cfgGit(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init")
}

func newCfgRemoteRepo(t *testing.T, remotes ...string) (Model, string) {
	t.Helper()
	m, dir := newCfgRepo(t, remotes...)
	cfgCommit(t, dir)
	return m, dir
}

func cfgRemotes(t *testing.T, dir string) string {
	t.Helper()
	out, _ := cfgGit(t, dir, "remote")
	return out
}

func cfgView(m Model) string { return ansi.Strip(m.View()) }

func cfgEsc(m Model) Model { return key(m, tea.KeyMsg{Type: tea.KeyEsc}) }

func TestConfigRemoteNoRemoteRowIgnoresX(t *testing.T) {
	m, dir := newCfgRepo(t)
	m = cfgDown(cfgOpen(t, m), 6)
	before := cfgView(m)
	m = key(m, runes("x"))
	if got := cfgView(m); got != before || strings.Contains(got, "再按一次") {
		t.Fatalf("没有远程时按 x 画面应不变：\n%s", got)
	}
	if cfgRemotes(t, dir) != "" {
		t.Fatal("不应有远程")
	}
}

func TestConfigRemoteAddStepOne(t *testing.T) {
	tests := []struct {
		name    string
		remotes []string
		click   bool
		inLast  []string
		notLast []string
	}{
		{"无 origin 预填", nil, false, []string{"新增远程 · 名字", "origin"}, nil},
		{"点按钮进入", nil, true, []string{"新增远程 · 名字", "origin"}, nil},
		{"已有 origin 留空并提示", []string{"origin=https://h/o.git"}, false, []string{"新增远程 · 名字", "给远程起个名字，比如 upstream"}, []string{"origin"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newCfgRemoteRepo(t, tt.remotes...)
			m = cfgOpen(t, m)
			if tt.click {
				m = cfgClickText(t, m, m.h-2, "+ 新增远程")
			} else {
				m = key(m, runes("a"))
			}
			if !strings.Contains(cfgLine(t, m, 1), "新增远程 · 第 1 步（共 2 步）：名字 · 回车下一步 · Esc 取消") {
				t.Fatalf("第 2 行提示不对：%q", cfgLine(t, m, 1))
			}
			btn, last := cfgLine(t, m, m.h-2), cfgLine(t, m, m.h-1)
			if !strings.Contains(btn, "✓ 下一步") || !strings.Contains(btn, "取消") {
				t.Fatalf("按钮不对：%q", btn)
			}
			for _, w := range tt.inLast {
				if !strings.Contains(last, w) {
					t.Fatalf("输入行应含 %q：%q", w, last)
				}
			}
			for _, w := range tt.notLast {
				if strings.Contains(last, w) {
					t.Fatalf("输入行不应含 %q：%q", w, last)
				}
			}
		})
	}
}

func TestConfigRemoteAddStepTwoAndSuccess(t *testing.T) {
	m, dir := newCfgRemoteRepo(t)
	m = cfgOpen(t, m)
	m = key(key(m, runes("a")), enter())
	last := cfgLine(t, m, m.h-1)
	if !strings.Contains(last, "新增远程 origin · 地址") || !strings.Contains(last, "比如 git@…") {
		t.Fatalf("第 2 步输入行不对：%q", last)
	}
	btn := cfgLine(t, m, m.h-2)
	if !strings.Contains(btn, "✓ 新增远程") || !strings.Contains(btn, "取消") {
		t.Fatalf("第 2 步按钮不对：%q", btn)
	}
	m = key(cfgType(m, "https://h/o.git"), enter())
	if !strings.Contains(cfgLine(t, m, m.h-1), "已新增远程 origin") {
		t.Fatalf("消息不对：%q", cfgLine(t, m, m.h-1))
	}
	if got, _ := cfgGit(t, dir, "remote", "get-url", "origin"); got != "https://h/o.git" {
		t.Fatalf("origin 地址应已写入，实际 %q", got)
	}
	if !strings.Contains(cfgLine(t, m, 0), "1 个远程") {
		t.Fatalf("第 1 行应变「1 个远程」：%q", cfgLine(t, m, 0))
	}
	m = key(m, enter())
	if !strings.Contains(cfgView(m), "origin · 地址") {
		t.Fatalf("光标应停在新远程上：\n%s", cfgView(m))
	}
}

func TestConfigRemoteAddSecondRemoteUpdatesCount(t *testing.T) {
	m, _ := newCfgRemoteRepo(t, "origin=https://h/o.git")
	m = key(cfgOpen(t, m), runes("a"))
	m = cfgType(m, "upstream")
	m = key(m, enter())
	m = key(cfgType(m, "https://h/u.git"), enter())
	if !strings.Contains(cfgLine(t, m, 0), "2 个远程") || !strings.Contains(cfgView(m), "https://h/u.git") {
		t.Fatalf("应显示 2 个远程和新地址：\n%s", cfgView(m))
	}
	if m = key(m, enter()); !strings.Contains(cfgView(m), "upstream · 地址") {
		t.Fatalf("光标应停在新远程 upstream：\n%s", cfgView(m))
	}
}

func TestConfigRemoteAddGitErrorKeepsInput(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	m, dir := newCfgRemoteRepo(t)
	m = key(cfgOpen(t, m), runes("a"))
	m = cfgType(cfgClear(m), "bad name")
	m = key(m, enter())
	m = key(cfgType(m, "https://h/b.git"), enter())
	last := cfgLine(t, m, m.h-1)
	if !strings.Contains(last, "新增远程 · 名字") || !strings.Contains(last, "bad name") || !strings.Contains(last, "✗ fatal: 'bad name' is not a valid remote name") {
		t.Fatalf("应回到第 1 步，保留名字并显示 git 报错：%q", last)
	}
	if cfgRemotes(t, dir) != "" {
		t.Fatal("不应新增远程")
	}
	m = key(m, enter())
	if !strings.Contains(cfgLine(t, m, m.h-1), "https://h/b.git") {
		t.Fatalf("进第 2 步时地址应仍保留：%q", cfgLine(t, m, m.h-1))
	}
}

func TestConfigRemoteAddEmptyInputs(t *testing.T) {
	t.Run("名字为空", func(t *testing.T) {
		m, dir := newCfgRemoteRepo(t)
		m = key(cfgOpen(t, m), runes("a"))
		m = key(cfgClear(m), enter())
		last := cfgLine(t, m, m.h-1)
		if !strings.Contains(last, "新增远程 · 名字") || !strings.Contains(last, "✗ 名字不能为空") {
			t.Fatalf("应停在第 1 步并提示：%q", last)
		}
		if cfgRemotes(t, dir) != "" {
			t.Fatal("不应新增远程")
		}
	})
	t.Run("地址为空", func(t *testing.T) {
		m, dir := newCfgRemoteRepo(t)
		m = key(key(cfgOpen(t, m), runes("a")), enter())
		m = key(m, enter())
		last := cfgLine(t, m, m.h-1)
		if !strings.Contains(last, "新增远程 origin · 地址") || !strings.Contains(last, "✗ 地址不能为空") {
			t.Fatalf("应停在第 2 步并提示：%q", last)
		}
		if cfgRemotes(t, dir) != "" {
			t.Fatal("不应新增远程")
		}
	})
}

func TestConfigRemoteAddCancel(t *testing.T) {
	cancels := map[string]func(t *testing.T, m Model) Model{
		"Esc": func(t *testing.T, m Model) Model { return cfgEsc(m) },
		"点取消": func(t *testing.T, m Model) Model { return cfgClickText(t, m, m.h-2, "取消") },
	}
	for name, do := range cancels {
		for _, step := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/第%d步", name, step), func(t *testing.T) {
				m, dir := newCfgRemoteRepo(t)
				m = key(cfgOpen(t, m), runes("a"))
				if step == 2 {
					m = cfgType(key(m, enter()), "https://h/x.git")
				}
				if want := []string{"✓ 下一步", "✓ 新增远程"}[step-1]; !strings.Contains(cfgLine(t, m, m.h-2), want) {
					t.Fatalf("应处于第 %d 步（按钮含 %q）：%q", step, want, cfgLine(t, m, m.h-2))
				}
				m = do(t, m)
				v := cfgView(m)
				if strings.Contains(v, "✓ 下一步") || strings.Contains(v, "✓ 新增远程") || !strings.Contains(v, "git 配置") {
					t.Fatalf("应回到列表：\n%s", v)
				}
				if cfgRemotes(t, dir) != "" {
					t.Fatal("取消不应新增远程")
				}
			})
		}
	}
}

func TestConfigRemoteEditAddress(t *testing.T) {
	const old = "https://u:tok@example.com/r.git"
	t.Run("显示并预填原样地址", func(t *testing.T) {
		m, _ := newCfgRemoteRepo(t, "origin="+old)
		m = cfgDown(cfgOpen(t, m), 4)
		if !strings.Contains(cfgView(m), old) {
			t.Fatalf("地址应原样显示：\n%s", cfgView(m))
		}
		m = key(m, enter())
		last, btn := cfgLine(t, m, m.h-1), cfgLine(t, m, m.h-2)
		if !strings.Contains(last, "origin · 地址") || !strings.Contains(last, old) || !strings.Contains(btn, "✓ 保存地址") || !strings.Contains(btn, "取消") {
			t.Fatalf("改地址界面不对：%q / %q", last, btn)
		}
	})
	for _, byClick := range []bool{false, true} {
		t.Run(fmt.Sprintf("保存 点按钮进入=%v", byClick), func(t *testing.T) {
			m, dir := newCfgRemoteRepo(t, "origin="+old)
			m = cfgDown(cfgOpen(t, m), 4)
			if byClick {
				m = cfgClickText(t, m, m.h-2, "✎ 修改")
			} else {
				m = key(m, enter())
			}
			m = cfgType(cfgClear(m), "https://new/r.git")
			m = key(m, enter())
			if !strings.Contains(cfgLine(t, m, m.h-1), "已修改远程 origin 的地址") {
				t.Fatalf("消息不对：%q", cfgLine(t, m, m.h-1))
			}
			if got, _ := cfgGit(t, dir, "remote", "get-url", "origin"); got != "https://new/r.git" {
				t.Fatalf("地址应已更新，实际 %q", got)
			}
			if !strings.Contains(cfgView(m), "https://new/r.git") || strings.Contains(cfgView(m), "✓ 保存地址") {
				t.Fatalf("应回列表并显示新地址：\n%s", cfgView(m))
			}
		})
	}
	t.Run("清空不保存", func(t *testing.T) {
		m, dir := newCfgRemoteRepo(t, "origin="+old)
		m = key(cfgDown(cfgOpen(t, m), 4), enter())
		m = key(cfgClear(m), enter())
		if !strings.Contains(cfgLine(t, m, m.h-1), "✗ 地址不能为空；要删除远程，先按 Esc 再按 x") || !strings.Contains(cfgView(m), "✓ 保存地址") {
			t.Fatalf("应提示并仍在输入状态：\n%s", cfgView(m))
		}
		if got, _ := cfgGit(t, dir, "remote", "get-url", "origin"); got != old {
			t.Fatalf("地址应不变，实际 %q", got)
		}
	})
	t.Run("git 报错", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("目录权限在 Windows 和 root 下不生效")
		}
		m, dir := newCfgRemoteRepo(t, "origin="+old)
		m = key(cfgDown(cfgOpen(t, m), 4), enter())
		m = cfgType(m, "x")
		gitDir := filepath.Join(dir, ".git")
		if err := os.Chmod(gitDir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(gitDir, 0o755) })
		m = key(m, enter())
		if !strings.Contains(cfgLine(t, m, m.h-1), "could not lock config file") {
			t.Fatalf("最后一行应显示 git 报错：%q", cfgLine(t, m, m.h-1))
		}
		_ = os.Chmod(gitDir, 0o755)
		if got, _ := cfgGit(t, dir, "remote", "get-url", "origin"); got != old {
			t.Fatalf("地址应不变，实际 %q", got)
		}
	})
}

const confirmUpstream = "再按一次 x / 点「删除远程」确认删除 upstream（连同它的远程跟踪分支）"

func newCfgTwoRemotes(t *testing.T) (Model, string) {
	t.Helper()
	m, dir := newCfgRemoteRepo(t, "origin=https://h/o.git", "upstream=https://h/u.git")
	cfgGit(t, dir, "update-ref", "refs/remotes/upstream/main", "HEAD")
	return cfgDown(cfgOpen(t, m), 5), dir
}

func TestConfigRemoteDelete(t *testing.T) {
	t.Run("按两次 x", func(t *testing.T) {
		m, dir := newCfgTwoRemotes(t)
		m = key(m, runes("x"))
		if !strings.Contains(cfgLine(t, m, m.h-1), confirmUpstream) || !strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatalf("第一次应只提示：%q", cfgLine(t, m, m.h-1))
		}
		m = key(m, runes("x"))
		if !strings.Contains(cfgLine(t, m, m.h-1), "已删除远程 upstream") {
			t.Fatalf("第二次应删除：%q", cfgLine(t, m, m.h-1))
		}
		if strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatal("upstream 应已删除")
		}
		if out, _ := cfgGit(t, dir, "for-each-ref", "refs/remotes/upstream"); out != "" {
			t.Fatalf("远程跟踪分支应已删除：%q", out)
		}
		if !strings.Contains(cfgLine(t, m, 0), "1 个远程") {
			t.Fatalf("第 1 行应变「1 个远程」：%q", cfgLine(t, m, 0))
		}
	})
	t.Run("点两次按钮", func(t *testing.T) {
		m, dir := newCfgTwoRemotes(t)
		m = cfgClickText(t, m, m.h-2, "✕ 删除远程")
		if !strings.Contains(cfgLine(t, m, m.h-1), confirmUpstream) || !strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatalf("第一次应只提示：%q", cfgLine(t, m, m.h-1))
		}
		m = cfgClickText(t, m, m.h-2, "✕ 删除远程")
		if !strings.Contains(cfgLine(t, m, m.h-1), "已删除远程 upstream") || strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatalf("第二次应删除：%q", cfgLine(t, m, m.h-1))
		}
	})
	t.Run("超过 4 秒重新算第一次", func(t *testing.T) {
		m, dir := newCfgTwoRemotes(t)
		m = key(m, runes("x"))
		m.confirmAt = time.Now().Add(-5 * time.Second)
		m = key(m, runes("x"))
		if !strings.Contains(cfgLine(t, m, m.h-1), confirmUpstream) || !strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatalf("超时后应只重新提示：%q", cfgLine(t, m, m.h-1))
		}
	})
	t.Run("中间移动光标重新算第一次", func(t *testing.T) {
		m, dir := newCfgTwoRemotes(t)
		m = key(m, runes("x"))
		m = key(key(m, tea.KeyMsg{Type: tea.KeyUp}), tea.KeyMsg{Type: tea.KeyDown})
		m = key(m, runes("x"))
		if !strings.Contains(cfgLine(t, m, m.h-1), confirmUpstream) || !strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatalf("移动光标后应只重新提示：%q", cfgLine(t, m, m.h-1))
		}
	})
	t.Run("身份行按 x 无反应", func(t *testing.T) {
		m, dir := newCfgTwoRemotes(t)
		m = cfgOpen(t, key(m, tea.KeyMsg{Type: tea.KeyEsc}))
		before := cfgView(m)
		m = key(m, runes("x"))
		if got := cfgView(m); got != before || strings.Contains(got, "再按一次") {
			t.Fatalf("身份行按 x 画面应不变：\n%s", got)
		}
		if !strings.Contains(cfgRemotes(t, dir), "upstream") {
			t.Fatal("远程不应变")
		}
	})
	t.Run("全部删光", func(t *testing.T) {
		m, _ := newCfgRemoteRepo(t, "origin=https://h/o.git")
		m = cfgDown(cfgOpen(t, m), 4)
		m = key(key(m, runes("x")), runes("x"))
		if !strings.Contains(cfgLine(t, m, 0), "没有远程") || !strings.Contains(cfgView(m), "（没有远程，按 a 新增）") {
			t.Fatalf("应显示没有远程：\n%s", cfgView(m))
		}
	})
}

func TestConfigRemoteDeleteDropsTrackingBranchesFromViews(t *testing.T) {
	m, dir := newCfgTwoRemotes(t)
	m = cfgEsc(m)
	m = drain(m, m.refreshCmd())
	if !strings.Contains(cfgView(m), "upstream/main") {
		t.Skipf("测试前提：删除前图谱应显示 upstream/main：\n%s", cfgView(m))
	}
	m = cfgDown(cfgOpen(t, m), 5)
	m = key(key(m, runes("x")), runes("x"))
	m = cfgEsc(m)
	m = refresh(m)
	if strings.Contains(cfgView(m), "upstream/main") {
		t.Fatalf("删除后图谱不应再出现 upstream/main：\n%s", cfgView(m))
	}
	if out, _ := cfgGit(t, dir, "branch", "-r"); strings.Contains(out, "upstream") {
		t.Fatalf("远程分支应已删除：%q", out)
	}
}

func TestConfigRemoteEnglishHasNoChinese(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	m, _ := newCfgRemoteRepo(t)
	m2, dir2 := newCfgRemoteRepo(t, "origin=https://h/o.git", "upstream=https://h/u.git")
	cfgGit(t, dir2, "update-ref", "refs/remotes/upstream/main", "HEAD")
	i18n.Set(i18n.En)
	t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
	noHan := func(t *testing.T, m Model, what string) {
		t.Helper()
		if v := cfgView(m); reHan.MatchString(belowHeader(v)) {
			t.Fatalf("%s 有简体中文残留：\n%s", what, v)
		}
	}
	m = key(m, runes("C"))
	noHan(t, m, "没有远程列表")
	m = key(m, runes("a"))
	noHan(t, m, "新增第 1 步")
	m = cfgType(cfgClear(m), "bad name")
	m = key(m, enter())
	noHan(t, m, "新增第 2 步")
	m = key(cfgType(m, "https://h/b.git"), enter())
	noHan(t, m, "新增报错")
	if !strings.Contains(cfgLine(t, m, m.h-1), "'bad name' is not a valid remote name") {
		t.Fatalf("git 报错应保持原文：%q", cfgLine(t, m, m.h-1))
	}

	m2 = cfgDown(key(m2, runes("C")), 5)
	m2 = key(m2, runes("x"))
	noHan(t, m2, "删除确认")
	m2 = key(cfgEsc(m2), runes("C"))
	m2 = key(cfgDown(m2, 5), enter())
	noHan(t, m2, "改地址")
}

func cfgBranchViews(t *testing.T, m Model) (switchPanel, filterPanel string) {
	t.Helper()
	m = key(m, runes("1"))
	m = key(m, runes("b"))
	if !m.picking {
		t.Fatal("按 b 应打开切换分支面板")
	}
	switchPanel = cfgView(m)
	m = cfgEsc(m)
	y := cfgLineIdx(m, "全部分支")
	if y < 0 {
		t.Fatalf("图谱页应有「全部分支」入口：\n%s", cfgView(m))
	}
	m = cfgClickText(t, m, y, "全部分支")
	if !m.picking {
		t.Fatal("点「全部分支」应打开查看分支面板")
	}
	return switchPanel, cfgView(m)
}

func TestConfigRemoteDeleteDropsTrackingBranchesFromBranchPanels(t *testing.T) {
	m, _ := newCfgTwoRemotes(t)
	before := cfgEsc(m)
	sw, fl := cfgBranchViews(t, before)
	if !strings.Contains(sw, "upstream/main") || !strings.Contains(fl, "upstream/main") {
		t.Fatalf("测试前提：删除前两个分支面板都应列出 upstream/main：\n%s\n%s", sw, fl)
	}
	m = key(key(m, runes("x")), runes("x"))
	sw, fl = cfgBranchViews(t, cfgEsc(m))
	if strings.Contains(sw, "upstream/main") {
		t.Fatalf("切换分支面板不应再出现 upstream/main：\n%s", sw)
	}
	if strings.Contains(fl, "upstream/main") {
		t.Fatalf("查看分支面板不应再出现 upstream/main：\n%s", fl)
	}
}

func TestConfigRemoteDoubleSubmitRunsOnce(t *testing.T) {
	m, dir := newCfgRemoteRepo(t)
	m = key(key(cfgOpen(t, m), runes("a")), enter())
	m = cfgType(m, "https://h/o.git")
	nm, c1 := m.Update(enter())
	m = nm.(Model)
	nm, c2 := m.Update(enter())
	m = nm.(Model)
	m = drain(drain(m, c1), c2)
	v := cfgView(m)
	if !strings.Contains(cfgLine(t, m, m.h-1), "已新增远程 origin") || strings.Contains(v, "already exists") {
		t.Fatalf("应只新增一次：\n%s", v)
	}
	if got, _ := cfgGit(t, dir, "remote"); got != "origin" {
		t.Fatalf("远程应只有 origin：%q", got)
	}
}

func TestConfigRemoteLateResultDoesNotHijackEdit(t *testing.T) {
	tests := []struct {
		name, remote string
	}{
		{"失败的结果", "bad name"},
		{"成功的结果", "origin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newCfgRemoteRepo(t)
			m = key(cfgOpen(t, m), runes("a"))
			m = cfgType(cfgClear(m), tt.remote)
			m = key(m, enter())
			m = cfgType(m, "https://h/o.git")
			nm, c := m.Update(enter())
			m = nm.(Model)
			m = cfgEsc(m)
			m = key(m, enter())
			if !strings.Contains(cfgLine(t, m, m.h-1), "user.name · 仓库级") {
				t.Fatalf("测试前提：应在编辑用户名：\n%s", cfgView(m))
			}
			m = drain(m, c)
			last, btn := cfgLine(t, m, m.h-1), cfgLine(t, m, m.h-2)
			if !strings.Contains(last, "user.name · 仓库级") || !strings.Contains(btn, "✓ 保存到仓库级") || strings.Contains(last, "新增远程") {
				t.Fatalf("迟到的结果不应改掉正在编辑的输入框：\n%s", cfgView(m))
			}
		})
	}
}

func TestConfigRemoteDeleteIgnoresKeysWhilePending(t *testing.T) {
	m, dir := newCfgTwoRemotes(t)
	m = key(m, runes("x"))
	nm, c := m.Update(runes("x"))
	m = nm.(Model)
	nm, c3 := m.Update(runes("x"))
	m = nm.(Model)
	if strings.Contains(cfgLine(t, m, m.h-1), "再按一次") {
		t.Fatalf("执行中再按 x 不应重新开始确认：%q", cfgLine(t, m, m.h-1))
	}
	m = drain(drain(m, c), c3)
	if !strings.Contains(cfgLine(t, m, m.h-1), "已删除远程 upstream") {
		t.Fatalf("最终应显示已删除：%q", cfgLine(t, m, m.h-1))
	}
	if got, _ := cfgGit(t, dir, "remote"); got != "origin" {
		t.Fatalf("应只删除 upstream：%q", got)
	}
}

func TestConfigRemoteLateResultAfterReopenKeepsNewInput(t *testing.T) {
	tests := []struct {
		name, oldName string
		wantRemotes   string
	}{
		{"旧的成功", "origin", "origin\nother"},
		{"旧的失败", "bad name", "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRemoteRepo(t)
			m = key(cfgOpen(t, m), runes("a"))
			m = cfgType(cfgClear(m), tt.oldName)
			m = key(m, enter())
			m = cfgType(m, "https://h/old.git")
			nm, cmdA := m.Update(enter())
			m = nm.(Model)
			for i := 0; i < 3 && strings.Contains(cfgView(m), "git 配置"); i++ {
				m = cfgEsc(m)
			}
			m = cfgOpen(t, m)
			m = key(m, runes("a"))
			m = cfgType(cfgClear(m), "other")
			m = key(m, enter())
			m = cfgType(m, "https://h/par")
			m = drain(m, cmdA)
			last := cfgLine(t, m, m.h-1)
			if !strings.Contains(last, "新增远程 other · 地址") || !strings.Contains(last, "https://h/par") {
				t.Fatalf("迟到的结果不应改动新的输入：%q", last)
			}
			m = cfgType(m, "tial.git")
			nm, c1 := m.Update(enter())
			m = nm.(Model)
			nm, c2 := m.Update(enter())
			m = nm.(Model)
			m = drain(drain(m, c1), c2)
			v := cfgView(m)
			if !strings.Contains(cfgLine(t, m, m.h-1), "已新增远程 other") || strings.Contains(v, "already exists") {
				t.Fatalf("新的新增应正常执行一次：\n%s", v)
			}
			if got, _ := cfgGit(t, dir, "remote"); got != tt.wantRemotes {
				t.Fatalf("远程应为 %q，实际 %q", tt.wantRemotes, got)
			}
			if got, _ := cfgGit(t, dir, "remote", "get-url", "other"); got != "https://h/partial.git" {
				t.Fatalf("other 的地址不对：%q", got)
			}
		})
	}
}

// beforeLast 去掉最后一行：最后一行的消息本身可以含「读取失败」。
func beforeLast(view string) string {
	i := strings.LastIndex(strings.TrimRight(view, "\n"), "\n")
	if i < 0 {
		return ""
	}
	return view[:i]
}

func cfgLast(m Model) string { return cfgLines(m)[m.h-1] }

func TestConfigIdentityIncludeIfShowsOtherSource(t *testing.T) {
	m, dir := newCfgRepo(t)
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	inc := filepath.Join(t.TempDir(), "work.inc")
	if err := os.WriteFile(inc, []byte("[user]\n\temail = work@x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	global := "[user]\n\temail = personal@x\n[includeIf \"gitdir:" + filepath.ToSlash(real) + "/\"]\n\tpath = " + filepath.ToSlash(inc) + "\n"
	if err := os.WriteFile(os.Getenv("GIT_CONFIG_GLOBAL"), []byte(global), 0o644); err != nil {
		t.Fatal(err)
	}
	m = cfgOpen(t, m)
	title := cfgLineIdx(m, "邮箱  user.email")
	if l := cfgLine(t, m, title); !strings.Contains(l, "生效值来自其他配置：work@x") {
		t.Fatalf("标题行应写生效值来自其他配置：%q", l)
	}
	if l := cfgLine(t, m, title+2); !strings.Contains(l, "personal@x") || !strings.Contains(l, "已被其他配置覆盖") {
		t.Fatalf("全局行应含「已被其他配置覆盖」：%q", l)
	}
	for _, i := range []int{title + 1, title + 2} {
		if l := cfgLine(t, m, i); strings.Contains(l, "生效") || strings.Contains(l, "●") {
			t.Fatalf("两行都不应是生效行：%q", l)
		}
	}
}

func TestConfigEditBlockedWhileLoading(t *testing.T) {
	for _, byClick := range []bool{false, true} {
		t.Run(fmt.Sprintf("点按钮=%v", byClick), func(t *testing.T) {
			m, _ := newCfgRepo(t)
			nm, load := m.Update(runes("C"))
			m = nm.(Model)
			if byClick {
				m = cfgClickText(t, m, m.h-2, "✎ 修改")
			} else {
				m = cfgNoCmd(m, enter())
			}
			if v := cfgView(m); strings.Contains(v, "保存到") || !strings.Contains(cfgLast(m), "ℹ 还在读取配置，稍后再改") {
				t.Fatalf("读取中应提示且不进入修改：\n%s", v)
			}
			m = drain(m, load)
			m = key(m, enter())
			if !strings.Contains(cfgLast(m), "user.name · 仓库级") {
				t.Fatalf("读完后应能进入修改：%q", cfgLast(m))
			}
		})
	}
}

func TestConfigEditBlockedWhileSaving(t *testing.T) {
	m, dir := newCfgRepo(t)
	m = key(cfgOpen(t, m), enter())
	m = cfgType(m, "Gina")
	nm, save := m.Update(enter())
	m = nm.(Model)
	m = cfgNoCmd(m, enter())
	if v := cfgView(m); strings.Contains(v, "保存到") || !strings.Contains(cfgLast(m), "ℹ 还在读取配置，稍后再改") {
		t.Fatalf("保存和重新读取没完成时应提示且不进入修改：\n%s", v)
	}
	m = drain(m, save)
	if got, _ := cfgGit(t, dir, "config", "--local", "user.name"); got != "Gina" {
		t.Fatalf("保存应照常完成，实际 %q", got)
	}
	m = key(m, enter())
	if !strings.Contains(cfgLast(m), "user.name · 仓库级") {
		t.Fatalf("完成后应能进入修改：%q", cfgLast(m))
	}
}

func TestConfigLoadFailed(t *testing.T) {
	const bad = "[user\n"
	build := func(t *testing.T) (Model, string) {
		m, _ := newCfgRepo(t)
		global := os.Getenv("GIT_CONFIG_GLOBAL")
		if err := os.WriteFile(global, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		return key(m, runes("C")), global
	}
	t.Run("列表显示", func(t *testing.T) {
		m, _ := build(t)
		if !strings.Contains(cfgLine(t, m, 0), "读取失败") {
			t.Fatalf("第 1 行应写读取失败：%q", cfgLine(t, m, 0))
		}
		for _, k := range []string{"用户名  user.name", "邮箱  user.email", "远程  remote"} {
			if l := cfgLine(t, m, cfgLineIdx(m, k)); !strings.Contains(l, "读取失败") {
				t.Fatalf("%s 标题行应写读取失败：%q", k, l)
			}
		}
		for _, k := range []string{"用户名  user.name", "邮箱  user.email"} {
			title := cfgLineIdx(m, k)
			loc, glo := cfgLine(t, m, title+1), cfgLine(t, m, title+2)
			if !strings.Contains(loc, "仓库级") || !strings.Contains(glo, "全局") || strings.Contains(loc+glo, "（未设置）") || strings.Contains(loc+glo, "●") {
				t.Fatalf("各层只显示层名：%q / %q", loc, glo)
			}
		}
		if v := cfgView(m); strings.Contains(v, "没有远程") {
			t.Fatalf("远程组下面不应有「没有远程」：\n%s", v)
		}
		if !strings.Contains(cfgLast(m), "bad config") {
			t.Fatalf("最后一行应是 git 报错第一行：%q", cfgLast(m))
		}
	})
	for _, byClick := range []bool{false, true} {
		t.Run(fmt.Sprintf("不能修改 点按钮=%v", byClick), func(t *testing.T) {
			m, global := build(t)
			if byClick {
				m = cfgClickText(t, m, m.h-2, "✎ 修改")
			} else {
				m = key(m, enter())
			}
			last := cfgLast(m)
			if !strings.Contains(last, "✗ 读取配置失败，不能修改：") || !strings.Contains(last, "bad config") || strings.Contains(cfgView(m), "保存到") {
				t.Fatalf("应提示不能修改且没有输入框：\n%s", cfgView(m))
			}
			if got, _ := os.ReadFile(global); string(got) != bad {
				t.Fatalf("配置不应被改动：%q", got)
			}
		})
	}
}

// cfgBreakReads 在 PATH 最前放一个 git 包装脚本；返回的函数调用之后，带 --show-scope 的 git 调用（重新读取身份）都会失败，其他命令照常。
func cfgBreakReads(t *testing.T) (breakNow, restore func()) {
	t.Helper()
	return cfgBreakReadsWith(t, "fatal: bad config line 1")
}

func cfgBreakReadsWith(t *testing.T, errText string) (breakNow, restore func()) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("包装脚本在 Windows 下不可用")
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("没有 git")
	}
	bin, marker := t.TempDir(), filepath.Join(t.TempDir(), "break")
	script := "#!/bin/sh\n" +
		"if [ -e '" + marker + "' ]; then for a in \"$@\"; do if [ \"$a\" = --show-scope ]; then echo '" + errText + "' >&2; exit 128; fi; done; fi\n" +
		"exec '" + realGit + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() {
			if err := os.WriteFile(marker, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}, func() {
			if err := os.Remove(marker); err != nil {
				t.Fatal(err)
			}
		}
}

func TestConfigSavedButReloadFailed(t *testing.T) {
	m, dir := newCfgRepo(t)
	global := os.Getenv("GIT_CONFIG_GLOBAL")
	cfgGit(t, dir, "config", "--global", "user.email", "keep@x")
	breakNow, _ := cfgBreakReads(t)
	m = key(cfgDown(cfgOpen(t, m), 1), enter())
	m = cfgType(m, "Gina")
	breakNow()
	m = key(m, enter())
	if last := cfgLast(m); !strings.HasPrefix(strings.TrimSpace(last), "✗ 已保存，但重新读取失败：") || !strings.Contains(last, "bad config") {
		t.Fatalf("应提示已保存但重新读取失败：%q", last)
	}
	if got, _ := os.ReadFile(global); !strings.Contains(string(got), "Gina") {
		t.Fatalf("新值应已写进全局配置：%q", got)
	}
	if v := cfgView(m); !strings.Contains(v, "keep@x") || strings.Contains(beforeLast(v), "读取失败") {
		t.Fatalf("列表应保持保存前的样子：\n%s", v)
	}
}

const staleHint = "ℹ 列表可能不是最新的，关掉面板再打开后再改"

func TestConfigEditBlockedAfterReloadFailed(t *testing.T) {
	tests := []struct {
		name    string
		down    int
		byClick bool
		want    string
	}{
		{"用户名行回车", 1, false, "user.name · 全局"},
		{"用户名行点按钮", 1, true, "user.name · 全局"},
		{"邮箱行回车", 3, false, "user.email · 全局"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, dir := newCfgRepo(t)
			cfgGit(t, dir, "config", "--global", "user.email", "keep@x")
			breakNow, restore := cfgBreakReads(t)
			m = key(cfgDown(cfgOpen(t, m), 1), enter())
			m = cfgType(m, "Gina")
			breakNow()
			m = key(m, enter())
			m = cfgDown(m, tt.down-1)
			if tt.byClick {
				m = cfgClickText(t, m, m.h-2, "✎ 修改")
			} else {
				m = key(m, enter())
			}
			if v := cfgView(m); !strings.Contains(cfgLast(m), staleHint) || strings.Contains(v, "保存到") {
				t.Fatalf("应提示列表可能不是最新的且没有输入框：\n%s", v)
			}
			restore()
			m = cfgOpen(t, cfgEsc(m))
			m = cfgDown(m, tt.down)
			m = key(m, enter())
			if !strings.Contains(cfgLast(m), tt.want) {
				t.Fatalf("重开面板后应能进入修改：%q", cfgLast(m))
			}
		})
	}
}

func TestConfigRemoteDoneButReloadFailed(t *testing.T) {
	tests := []struct {
		name      string
		remote    []string
		start     func(m Model) Model
		submit    tea.KeyMsg
		want      string
		onRemote  bool
		wantRemot string
		check     func(t *testing.T, dir string)
	}{
		{"删除", []string{"origin=https://h/o.git", "upstream=https://h/u.git"}, func(m Model) Model {
			return key(cfgDown(m, 5), runes("x"))
		}, runes("x"), "✗ 已删除远程 upstream，但重新读取失败：", true, "origin", func(t *testing.T, dir string) {
			if strings.Contains(cfgRemotes(t, dir), "upstream") {
				t.Fatal("upstream 应已删除")
			}
		}},
		{"新增", nil, func(m Model) Model {
			return cfgType(key(key(m, runes("a")), enter()), "https://h/o.git")
		}, enter(), "✗ 已新增远程 origin，但重新读取失败：", false, "origin", func(t *testing.T, dir string) {
			if cfgRemotes(t, dir) != "origin" {
				t.Fatal("origin 应已新增")
			}
		}},
		{"改地址", []string{"origin=https://h/o.git"}, func(m Model) Model {
			return cfgType(cfgClear(key(cfgDown(m, 4), enter())), "https://h/new.git")
		}, enter(), "✗ 已修改远程 origin 的地址，但重新读取失败：", true, "origin", func(t *testing.T, dir string) {
			if got, _ := cfgGit(t, dir, "remote", "get-url", "origin"); got != "https://h/new.git" {
				t.Fatalf("地址应已更新：%q", got)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			breakNow, _ := cfgBreakReads(t)
			m, dir := newCfgRemoteRepo(t, tt.remote...)
			cfgGit(t, dir, "config", "--global", "user.name", "Gina")
			m = tt.start(cfgOpen(t, m))
			if !strings.Contains(cfgView(m), "Gina") {
				t.Fatalf("测试前提：应显示 Gina：\n%s", cfgView(m))
			}
			nm, c := m.Update(tt.submit)
			m = nm.(Model)
			breakNow()
			m = drain(m, c)
			last := cfgLast(m)
			if !strings.HasPrefix(strings.TrimSpace(last), tt.want) || !strings.Contains(last, "bad config") {
				t.Fatalf("最后一行应以 %q 开头并含报错：%q", tt.want, last)
			}
			if v := cfgView(m); !strings.Contains(v, "Gina") || strings.Contains(beforeLast(v), "读取失败") {
				t.Fatalf("列表里的值应仍在、不出现读取失败：\n%s", v)
			}
			tt.check(t, dir)
			remotes := cfgRemotes(t, dir)
			keys := []tea.KeyMsg{runes("a"), enter()}
			if tt.onRemote {
				keys = append(keys, runes("x"), runes("x"))
			}
			for _, k := range keys {
				m = key(m, k)
				if v := cfgView(m); !strings.Contains(cfgLast(m), staleHint) || strings.Contains(v, "保存") || strings.Contains(v, "再按一次") {
					t.Fatalf("按 %v 应只提示列表可能不是最新的：\n%s", k, v)
				}
				if cfgRemotes(t, dir) != remotes {
					t.Fatalf("远程不应变化：%q -> %q", remotes, cfgRemotes(t, dir))
				}
			}
		})
	}
}

func TestConfigRemoteMultiURLPrefillsFirst(t *testing.T) {
	m, dir := newCfgRemoteRepo(t, "origin=https://h/first.git")
	cfgGit(t, dir, "config", "--add", "remote.origin.url", "https://h/second.git")
	m = cfgDown(cfgOpen(t, m), 4)
	if !strings.Contains(cfgView(m), "https://h/first.git") {
		t.Fatalf("测试前提：列表应显示第一条：\n%s", cfgView(m))
	}
	m = key(m, enter())
	if last := cfgLast(m); !strings.Contains(last, "https://h/first.git") || strings.Contains(last, "second") {
		t.Fatalf("输入框应预填列表显示的第一条地址：%q", last)
	}
}

func TestConfigDeleteConfirmDoesNotSurviveInput(t *testing.T) {
	steps := []struct {
		name string
		do   func(t *testing.T, m Model) Model
	}{
		{"改地址后取消", func(t *testing.T, m Model) Model { return cfgEsc(key(m, enter())) }},
		{"改地址并保存", func(t *testing.T, m Model) Model {
			return key(cfgType(cfgClear(key(m, enter())), "https://h/new.git"), enter())
		}},
		{"按 a 新增后取消", func(t *testing.T, m Model) Model { return cfgEsc(key(m, runes("a"))) }},
		{"到身份行改用户名再回来", func(t *testing.T, m Model) Model {
			m = key(cfgDown(m, 0), tea.KeyMsg{Type: tea.KeyUp})
			m = cfgEsc(key(m, enter()))
			return key(m, tea.KeyMsg{Type: tea.KeyDown})
		}},
	}
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			m, dir := newCfgTwoRemotes(t)
			m = key(m, runes("x"))
			if !strings.Contains(cfgLast(m), confirmUpstream) {
				t.Fatalf("测试前提：第一次 x 应出现确认提示：%q", cfgLast(m))
			}
			m = s.do(t, m)
			if !strings.Contains(cfgView(m), "upstream") {
				t.Fatalf("测试前提：光标应回到远程列表：\n%s", cfgView(m))
			}
			m = key(m, runes("x"))
			if !strings.Contains(cfgLast(m), confirmUpstream) || !strings.Contains(cfgRemotes(t, dir), "upstream") {
				t.Fatalf("输入之后第一次 x 应只显示确认提示：%q", cfgLast(m))
			}
		})
	}
}

func TestConfigRemoteInsteadOfKeepsRawURL(t *testing.T) {
	m, dir := newCfgRemoteRepo(t, "origin=gh:team/repo")
	cfgGit(t, dir, "config", "--global", "url.git@github.com:.insteadOf", "gh:")
	m = cfgDown(cfgOpen(t, m), 4)
	if !strings.Contains(cfgView(m), "git@github.com:team/repo") {
		t.Fatalf("列表应显示展开后的地址：\n%s", cfgView(m))
	}
	m = key(m, enter())
	if last := cfgLast(m); !strings.Contains(last, "gh:team/repo") || strings.Contains(last, "git@github.com:") {
		t.Fatalf("输入框应预填原始地址：%q", last)
	}
	m = key(m, enter())
	if got, _ := cfgGit(t, dir, "config", "remote.origin.url"); got != "gh:team/repo" {
		t.Fatalf("原样回车后存储的地址应不变，实际 %q", got)
	}
}

func TestConfigRemoteEmptyURLHint(t *testing.T) {
	tests := []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.ZhCN, "✗ 地址不能为空；要删除远程，先按 Esc 再按 x"},
		{i18n.ZhTW, "✗ 位址不能為空；要刪除遠端，先按 Esc 再按 x"},
		{i18n.En, "✗ URL can't be empty; to delete the remote, press Esc, then x"},
		{i18n.Ja, "✗ URL を入力してください（リモート削除は Esc のあとに x）"},
		{i18n.Ko, "✗ 주소를 입력하세요 (원격을 삭제하려면 Esc 를 누른 뒤 x)"},
	}
	for _, tt := range tests {
		t.Run(string(tt.lang), func(t *testing.T) {
			m, _ := newCfgRemoteRepo(t, "origin=https://h/o.git")
			m = cfgDown(cfgOpen(t, m), 4)
			i18n.Set(tt.lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			m = key(m, enter())
			m = key(cfgClear(m), enter())
			if last := cfgLast(m); !strings.Contains(last, tt.want) {
				t.Fatalf("输入行应含 %q：%q", tt.want, last)
			}
		})
	}
}

func TestConfigRemoteDeleteConfirmFitsEightyColumns(t *testing.T) {
	tests := []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.En, "Delete %s and its remote-tracking branches? Press x again to confirm"},
		{i18n.Ja, "%s とそのリモート追跡ブランチを削除しますか？ もう一度 x で確定"},
		{i18n.Ko, "%s 및 원격 추적 브랜치를 삭제할까요? x 를 다시 눌러 확인"},
	}
	for _, tt := range tests {
		for _, name := range []string{"origin", "upstream"} {
			t.Run(string(tt.lang)+"/"+name, func(t *testing.T) {
				m, _ := newCfgTwoRemotes(t)
				m = send(m, tea.WindowSizeMsg{Width: 80, Height: 30})
				if name == "origin" {
					m = key(m, tea.KeyMsg{Type: tea.KeyUp})
				}
				i18n.Set(tt.lang)
				t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
				m = key(m, runes("x"))
				want := fmt.Sprintf(tt.want, name)
				if last := cfgLast(m); !strings.Contains(last, want) {
					t.Fatalf("80 列下最后一行应完整显示 %q：%q", want, last)
				}
			})
		}
	}
}

func TestConfigRemoteInputIgnoresTypingWhilePending(t *testing.T) {
	m, _ := newCfgRemoteRepo(t)
	m = key(key(cfgOpen(t, m), runes("a")), enter())
	m = cfgType(m, "https://h/o.git")
	nm, done := m.Update(enter())
	m = nm.(Model)
	before := cfgLast(m)
	m = cfgType(m, "zzz")
	if got := cfgLast(m); got != before {
		t.Fatalf("操作进行中输入框不应接受打字：%q -> %q", before, got)
	}
	m = cfgEsc(m)
	if strings.Contains(cfgView(m), "✓ 新增远程") {
		t.Fatalf("Esc 应仍可退出输入：\n%s", cfgView(m))
	}
	_ = drain(m, done)
}

func TestConfigRemoteLateResultAfterSwitchRepoNotShown(t *testing.T) {
	tests := []struct {
		name, remote, hidden string
	}{
		{"成功的结果", "origin", "已新增远程"},
		{"失败的结果", "bad name", "not a valid remote name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newCfgPicker(t)
			m = key(m, enter())
			m = key(cfgOpen(t, m), runes("a"))
			m = cfgType(cfgClear(m), tt.remote)
			m = key(m, enter())
			m = cfgType(m, "https://h/o.git")
			nm, done := m.Update(enter())
			m = nm.(Model)
			m = cfgEsc(cfgEsc(m))
			m = key(key(key(m, runes("o")), tea.KeyMsg{Type: tea.KeyDown}), enter())
			if m.repo == nil || filepath.Base(m.repo.Root) != "beta" {
				t.Fatalf("测试前提：应已切到 beta：%+v", m.repo)
			}
			m = drain(m, done)
			if v := cfgView(m); strings.Contains(v, tt.hidden) {
				t.Fatalf("切换仓库后不应显示上一个仓库的结果 %q：\n%s", tt.hidden, v)
			}
		})
	}
}

func TestConfigAddRemoteBlockedWhileLoading(t *testing.T) {
	m, dir := newCfgRepo(t)
	nm, load := m.Update(runes("C"))
	m = cfgNoCmd(nm.(Model), runes("a"))
	if v := cfgView(m); strings.Contains(v, "✓ 下一步") || !strings.Contains(cfgLast(m), "ℹ 还在读取配置，稍后再改") {
		t.Fatalf("读取中按 a 应提示且没有输入框：\n%s", v)
	}
	_ = drain(m, load)
	if cfgRemotes(t, dir) != "" {
		t.Fatal("不应有远程")
	}
}

func TestConfigAddRemoteBlockedAfterLoadFailed(t *testing.T) {
	m, dir := newCfgRepo(t)
	if err := os.WriteFile(os.Getenv("GIT_CONFIG_GLOBAL"), []byte("[user\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = key(key(m, runes("C")), runes("a"))
	last := cfgLast(m)
	if v := cfgView(m); strings.Contains(v, "✓ 下一步") || !strings.HasPrefix(strings.TrimSpace(last), "✗ 读取配置失败，不能修改：") {
		t.Fatalf("读取失败后按 a 应提示且没有输入框：\n%s", v)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, ".git", "config")); strings.Contains(string(got), "[remote") {
		t.Fatalf("远程不应变化：%q", got)
	}
}

func TestConfigThemeDoesNotChangeLayout(t *testing.T) {
	defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
	base, _ := newCfgRemoteRepo(t, "origin=https://h/o.git")
	screens := func(t *testing.T, dark bool) []string {
		lipgloss.SetHasDarkBackground(dark)
		m := cfgOpen(t, base)
		list := cfgView(m)
		m = key(m, enter())
		return []string{list, cfgView(m)}
	}
	dark, light := screens(t, true), screens(t, false)
	for i, name := range []string{"列表", "输入"} {
		if dark[i] != light[i] {
			t.Fatalf("%s状态：深浅主题的文字画面应完全相同\n深色：\n%s\n浅色：\n%s", name, dark[i], light[i])
		}
	}
}

func TestConfigRemoteKeysBlockedWhileReloading(t *testing.T) {
	prepare := func(t *testing.T) (Model, string) {
		m, dir := newCfgTwoRemotes(t)
		m = key(m, runes("x"))
		nm, c := m.Update(runes("x"))
		m = nm.(Model)
		nm, _ = m.Update(c())
		m = nm.(Model)
		if cfgRemotes(t, dir) != "origin" {
			t.Fatalf("测试前提：upstream 应已删除：%q", cfgRemotes(t, dir))
		}
		return m, dir
	}
	acts := []struct {
		name string
		do   func(t *testing.T, m Model) Model
	}{
		{"回车", func(t *testing.T, m Model) Model { return cfgNoCmd(m, enter()) }},
		{"x", func(t *testing.T, m Model) Model { return cfgNoCmd(m, runes("x")) }},
		{"点删除远程", func(t *testing.T, m Model) Model { return cfgClickText(t, m, m.h-2, "✕ 删除远程") }},
	}
	for _, a := range acts {
		t.Run(a.name, func(t *testing.T) {
			m, dir := prepare(t)
			m = a.do(t, m)
			v := cfgView(m)
			if !strings.Contains(cfgLast(m), "ℹ 还在读取配置，稍后再改") || strings.Contains(v, "保存地址") || strings.Contains(v, "再按一次") {
				t.Fatalf("读取中应只提示还在读取：\n%s", v)
			}
			if cfgRemotes(t, dir) != "origin" {
				t.Fatalf("远程不应变化：%q", cfgRemotes(t, dir))
			}
		})
	}
}

func TestConfigRemoteDoneReloadFailedLongErrorTruncated(t *testing.T) {
	breakNow, _ := cfgBreakReadsWith(t, "fatal: bad config "+strings.Repeat("x", 200))
	m, _ := newCfgTwoRemotes(t)
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 30})
	m = key(m, runes("x"))
	nm, c := m.Update(runes("x"))
	m = nm.(Model)
	breakNow()
	m = drain(m, c)
	last := strings.TrimRight(cfgLast(m), " ")
	const prefix = "✗ 已删除远程 upstream，但重新读取失败："
	if w := ansi.StringWidth(last); w > 80 || !strings.HasSuffix(last, "…") || !strings.HasPrefix(strings.TrimSpace(last), prefix) {
		t.Fatalf("最后一行应不超过 80 列、以…结尾、开头完整（宽 %d）：%q", w, last)
	}
}

func TestConfigListHintAndFooterFitEightyColumns(t *testing.T) {
	tests := []struct {
		name string
		lang i18n.Lang
		line int
		want string
	}{
		{"英文操作提示", i18n.En, 1, "↑↓ or click to select · Enter to edit · a add / x delete remote · Esc back"},
		{"日文操作提示", i18n.Ja, 1, "↑↓ かクリックで選択 · Enter で編集 · a リモート追加 / x 削除 · Esc 戻る"},
		{"英文最后一行说明", i18n.En, -1, "Local overrides global · save an empty value = delete this layer's setting"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newCfgRepo(t)
			m = cfgOpen(t, m)
			m = send(m, tea.WindowSizeMsg{Width: 80, Height: 30})
			i18n.Set(tt.lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			i := tt.line
			if i < 0 {
				i = m.h - 1
			}
			if got := strings.TrimSpace(cfgLine(t, m, i)); got != tt.want {
				t.Fatalf("80 列下应完整显示：\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}

// cfgSelectedRows 返回铺了选中底色的列表行下标，并且在 bold 里记下哪些行有加粗的格子。
func cfgSelectedRows(t *testing.T, m Model) (selected []int, bold map[int]bool) {
	t.Helper()
	wantBg := strings.SplitN(perChar(lipgloss.NewStyle().Background(cSel).Render("x"))[0], "=", 2)[1]
	has := func(style, p string) bool {
		for _, g := range strings.Split(style, ",") {
			if g == p {
				return true
			}
		}
		return false
	}
	bold = map[int]bool{}
	for i, line := range strings.Split(m.View(), "\n") {
		if i < 2 || i >= m.h-2 {
			continue
		}
		cells := perChar(line)
		if len(cells) == 0 {
			continue
		}
		all := true
		for _, c := range cells {
			st := strings.SplitN(c, "=", 2)[1]
			if has(st, "1") {
				bold[i] = true
			}
			for _, w := range strings.Split(wantBg, ",") {
				if !has(st, w) {
					all = false
				}
			}
		}
		if all {
			selected = append(selected, i)
		}
	}
	return selected, bold
}

func TestConfigSelectionBackgroundWhileInput(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)

	t.Run("新增远程时没有选中底色", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = cfgOpen(t, m)
		before, _ := cfgSelectedRows(t, m)
		if len(before) != 1 {
			t.Fatalf("测试前提：列表状态应恰有一行选中底色：%v", before)
		}
		m = key(m, runes("a"))
		if sel, _ := cfgSelectedRows(t, m); len(sel) != 0 {
			t.Fatalf("新增第 1 步不应有选中底色的行：%v", sel)
		}
		if _, bold := cfgSelectedRows(t, m); bold[before[0]] {
			t.Fatal("新增第 1 步原光标行不应加粗")
		}
		m = key(m, enter())
		if sel, _ := cfgSelectedRows(t, m); len(sel) != 0 {
			t.Fatalf("新增第 2 步不应有选中底色的行：%v", sel)
		}
		m = cfgEsc(m)
		if sel, _ := cfgSelectedRows(t, m); len(sel) != 1 || sel[0] != before[0] {
			t.Fatalf("取消后选中底色应回到原来那一行 %v：%v", before, sel)
		}
	})
	t.Run("改用户名时仍有选中底色", func(t *testing.T) {
		m, _ := newCfgRepo(t)
		m = key(cfgOpen(t, m), enter())
		if sel, _ := cfgSelectedRows(t, m); len(sel) != 1 {
			t.Fatalf("应有一行选中底色：%v", sel)
		}
	})
	t.Run("改远程地址时仍有选中底色", func(t *testing.T) {
		m, _ := newCfgRemoteRepo(t, "origin=https://h/o.git")
		m = key(cfgDown(cfgOpen(t, m), 4), enter())
		if sel, _ := cfgSelectedRows(t, m); len(sel) != 1 {
			t.Fatalf("应有一行选中底色：%v", sel)
		}
	})
}

func TestConfigValueColumnFollowsDrawnLayers(t *testing.T) {
	valueCol := func(t *testing.T, m Model, layer, val string) int {
		t.Helper()
		for _, line := range cfgLines(m) {
			if strings.Contains(line, layer) && strings.Contains(line, val) {
				return ansi.StringWidth(line[:strings.Index(line, val)])
			}
		}
		t.Fatalf("没有同时含 %q 和 %q 的行：\n%s", layer, val, cfgView(m))
		return 0
	}
	for _, lang := range []i18n.Lang{i18n.ZhCN, i18n.ZhTW, i18n.Ko} {
		t.Run("不在仓库/"+string(lang), func(t *testing.T) {
			m, _ := newCfgNoRepo(t)
			cfgGit(t, m.dir, "config", "--global", "user.name", "Gina")
			m = cfgOpen(t, m)
			i18n.Set(lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			label := i18n.T("全局")
			want := 3 + 2 + ansi.StringWidth(label) + 2
			if got := valueCol(t, m, label, "Gina"); got != want {
				t.Fatalf("值应隔 2 列直接接在「%s」后（第 %d 列起），实际 %d", label, want, got)
			}
		})
	}
	t.Run("在仓库里两层值对齐", func(t *testing.T) {
		m, dir := newCfgRepo(t)
		cfgGit(t, dir, "config", "--local", "user.name", "Lena")
		cfgGit(t, dir, "config", "--global", "user.name", "Gina")
		m = cfgOpen(t, m)
		loc, glo := valueCol(t, m, "仓库级", "Lena"), valueCol(t, m, "全局", "Gina")
		if loc != glo {
			t.Fatalf("两层的值应对齐：%d / %d", loc, glo)
		}
	})
}
