package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/0xBB2B/gitpane/internal/gitx"
)

func TestTagFlow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	dir := filepath.Join(t.TempDir(), "app")
	git := func(args ...string) string {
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
	_ = os.MkdirAll(dir, 0o755)
	git("init", "-q", "-b", "main")
	git("config", "user.name", "t") // 附注标签要记录打标签的人；CI 机器上没有全局身份
	git("config", "user.email", "t@t")
	git("commit", "-q", "--allow-empty", "-m", "one")
	git("tag", "-a", "v0.6.0", "-m", "v0.6.0")

	isolateConfig(t)
	m := New(dir, Options{})
	m.w, m.h = 120, 30

	// 不在图谱页：只给提示
	m.beginTag()
	if m.tagging {
		t.Fatal("不在图谱页时不应打开标签输入框")
	}

	m.tab = tabGraph
	m.graph, _ = m.repo.Graph(50, nil)
	m.cursor[tabGraph] = 0
	m.beginTag()
	if !m.tagging || m.tagSuggest != "v0.6.1" {
		t.Fatalf("应该打开输入框并建议 v0.6.1：tagging=%v suggest=%s", m.tagging, m.tagSuggest)
	}
	// 重名：报错，输入框保持打开
	m.input.SetValue("v0.6.0")
	if cmd := m.doTag(false); cmd != nil || !m.tagging || m.msgLevel != lvErr {
		t.Fatal("重名时应报错并保持输入框打开")
	}
	// 空输入回车 = 用建议的版本号
	m.input.SetValue("")
	cmd := m.doTag(false)
	if cmd == nil || m.tagging {
		t.Fatal("合法的标签名应该开始创建并关闭输入框")
	}
	// 执行这个操作（startOp 返回的批量命令里有真正干活的那个）
	for _, c := range flattenCmds(cmd) {
		if msg, ok := c().(opDoneMsg); ok && msg.err != nil {
			t.Fatal(msg.err)
		}
	}
	if !strings.Contains(git("tag", "--list"), "v0.6.1") {
		t.Fatal("v0.6.1 应该已经创建")
	}
	_ = gitx.SuggestTag
}

// flattenCmds 展开 tea.Batch，返回其中的各个命令（跳过 spinner 的 Tick 等不返回 opDoneMsg 的）。
func flattenCmds(cmd tea.Cmd) []tea.Cmd {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Cmd
		for _, c := range b {
			out = append(out, flattenCmds(c)...)
		}
		return out
	}
	return []tea.Cmd{func() tea.Msg { return msg }}
}

func newNoRemoteModel(t *testing.T) (Model, func(args ...string) string) {
	t.Helper()
	m := newRepoModel(t)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = m.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("config", "user.name", "t")
	git("config", "user.email", "t@t")
	git("commit", "-q", "--allow-empty", "-m", "one")
	m = New(m.dir, Options{})
	m.w, m.h = 120, 30
	return refresh(m), git
}

func runCmd(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for _, c := range flattenCmds(cmd) {
		if msg, ok := c().(opDoneMsg); ok {
			nm, _ := m.Update(msg)
			m = nm.(Model)
		}
	}
	return m
}

func TestNoRemote_PushAndPullShowHint(t *testing.T) {
	for _, k := range []string{"P", "p"} {
		t.Run(k, func(t *testing.T) {
			m, _ := newNoRemoteModel(t)
			nm, cmd := m.Update(runes(k))
			m = runCmd(t, nm.(Model), cmd)
			if !strings.Contains(ansi.Strip(m.View()), "没有配置远程仓库，按 C 添加") {
				t.Fatalf("状态栏应提示按 C 添加远程：\n%s", ansi.Strip(m.View()))
			}
			if m.msgLevel != lvErr {
				t.Fatalf("应是错误级别，实际 %v", m.msgLevel)
			}
		})
	}
}

func TestNoRemote_TagAndPushKeepsLocalTag(t *testing.T) {
	m, git := newNoRemoteModel(t)
	m.tab = tabGraph
	m.graph, _ = m.repo.Graph(50, nil)
	m.cursor[tabGraph] = 0
	m.beginTag()
	m.input.SetValue("v0.1.0")
	m = runCmd(t, m, m.doTag(true))
	want := "标签 v0.1.0 已在本地创建，但推送失败：没有配置远程仓库，按 C 添加"
	if !strings.Contains(ansi.Strip(m.View()), want) {
		t.Fatalf("画面应含 %q：\n%s", want, ansi.Strip(m.View()))
	}
	if !strings.Contains(git("tag", "--list"), "v0.1.0") {
		t.Fatal("标签应该已在本地创建")
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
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

const commitPlaceholder = "写点什么…  回车提交 · Esc 取消"

func TestTagInputClosedWhenSwitchingRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	isolateConfig(t)
	root, err := filepath.EvalSymlinks(t.TempDir()) // macOS 临时目录在 /private 下，不解析的话仓库相对路径会变成绝对路径
	if err != nil {
		t.Fatal(err)
	}
	dirs := map[string]string{}
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, name)
		if out, err := exec.Command("git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		gitIn(t, dir, "config", "user.name", "t")
		gitIn(t, dir, "config", "user.email", "t@t")
		gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "one")
		dirs[name] = dir
	}
	m := New(root, Options{Depth: 2})
	m.w, m.h = 120, 30
	m = drain(m, m.Init())
	m = key(m, enter())
	if m.repo == nil || filepath.Base(m.repo.Root) != "alpha" {
		t.Fatalf("测试前提：应先打开 alpha：%+v", m.repo)
	}
	m = key(m, runes("1"))
	m = key(m, runes("T"))
	if !m.tagging {
		t.Fatal("测试前提：图谱页选中提交按 T 应打开打标签输入框")
	}

	b, ok := m.headerRepoButton()
	if !ok {
		t.Fatal("测试前提：头部应有仓库名按钮")
	}
	m = click(m, b.x0+1, m.geom().headerY, tea.MouseButtonLeft)
	if !m.repoPicking {
		t.Fatal("测试前提：点仓库名应打开选择仓库面板")
	}
	m = click(m, 5, 3, tea.MouseButtonLeft) // 第二行：beta
	if m.repo == nil || filepath.Base(m.repo.Root) != "beta" {
		t.Fatalf("测试前提：应切换到 beta：%+v", m.repo)
	}

	if m.tagging {
		t.Fatal("切换仓库后打标签输入框应关闭")
	}
	status := ansi.Strip(m.viewStatus())
	if strings.Contains(status, "标签") {
		t.Fatalf("状态栏不应再显示打标签输入框：%q", status)
	}
	if !strings.Contains(status, "已打开") {
		t.Fatalf("状态栏应显示「已打开 …」：%q", status)
	}
	m = key(m, runes("2"))
	if m.tab != tabChanges {
		t.Fatalf("按 2 应切到变更页，实际 tab=%d", m.tab)
	}
	m = key(m, enter())
	for name, dir := range dirs {
		if out := strings.TrimSpace(gitIn(t, dir, "tag", "--list")); out != "" {
			t.Fatalf("%s 不应有新标签：%q", name, out)
		}
	}

	putFile(t, dirs["beta"], "new.txt", []byte("x\n"))
	gitIn(t, dirs["beta"], "add", "new.txt")
	m = refresh(m)
	m = key(m, runes("c"))
	if !m.committing {
		t.Fatalf("按 c 应打开提交输入框：msg=%q", m.msg)
	}
	if m.input.Placeholder != commitPlaceholder {
		t.Fatalf("提交输入框的占位文字应是提交提示，实际 %q", m.input.Placeholder)
	}
}

func TestTagInputClosedWhenSwitchingWorktree(t *testing.T) {
	f := newWTFilesFixture(t, false)
	m := f.m
	gitIn(t, f.main, "config", "user.name", "t")
	gitIn(t, f.main, "config", "user.email", "t@t")
	m = key(m, runes("1"))
	m = key(m, runes("T"))
	if !m.tagging {
		t.Fatal("测试前提：图谱页选中提交按 T 应打开打标签输入框")
	}

	// 打标签时输入框吃掉键盘，只能用鼠标：先点「变更」标签页，再点「工作区」按钮
	line := viewLine(m, 1)
	m = click(m, textWidth(line[:strings.Index(line, "变更")])+1, 1, tea.MouseButtonLeft)
	if m.tab != tabChanges {
		t.Fatalf("测试前提：点标签栏应切到变更页，实际 tab=%d", m.tab)
	}
	line = viewLine(m, 1)
	idx := strings.Index(line, "工作区：")
	if idx < 0 {
		t.Fatalf("测试前提：变更页标签栏应有工作区按钮：%q", line)
	}
	m = click(m, textWidth(line[:idx])+1, 1, tea.MouseButtonLeft)
	if !m.wtPicking {
		t.Fatal("测试前提：点按钮应打开工作区面板")
	}
	m = click(m, 5, 3, tea.MouseButtonLeft) // 第二行：app-feat
	if !samePath(m.repo.Root, f.feat) {
		t.Fatalf("测试前提：应切到 app-feat：%s", m.repo.Root)
	}

	if m.tagging {
		t.Fatal("切换工作区后打标签输入框应关闭")
	}
	if status := ansi.Strip(m.viewStatus()); strings.Contains(status, "标签") {
		t.Fatalf("状态栏不应再显示打标签输入框：%q", status)
	}
	m = key(m, runes("3"))
	if m.tab != tabFiles {
		t.Fatalf("按 3 应切到文件页，实际 tab=%d", m.tab)
	}
	m = key(m, enter())
	for _, dir := range []string{f.main, f.feat} {
		if out := strings.TrimSpace(gitIn(t, dir, "tag", "--list")); out != "" {
			t.Fatalf("%s 不应有新标签：%q", dir, out)
		}
	}

	putFile(t, f.feat, "new.txt", []byte("x\n"))
	gitIn(t, f.feat, "add", "new.txt")
	m = refresh(m)
	m = key(m, runes("2"))
	m = key(m, runes("c"))
	if !m.committing {
		t.Fatalf("按 c 应打开提交输入框：msg=%q", m.msg)
	}
	if m.input.Placeholder != commitPlaceholder {
		t.Fatalf("提交输入框的占位文字应是提交提示，实际 %q", m.input.Placeholder)
	}
}
