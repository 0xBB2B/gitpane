package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

func TestSwitchWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	base := t.TempDir()
	main := filepath.Join(base, "app")
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	_ = os.MkdirAll(main, 0o755)
	git(main, "init", "-q", "-b", "main")
	git(main, "commit", "-q", "--allow-empty", "-m", "init")
	feat := filepath.Join(base, "app-feat")
	git(main, "worktree", "add", "-q", "-b", "feat", feat)

	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := New(main, Options{})
	m.w, m.h = 120, 30
	m.tab = tabChanges
	repo := m.repo
	m.worktrees, _ = repo.Worktrees()

	if b, ok := m.worktreeButton(); !ok || b.id != "worktree" {
		t.Fatal("有两个工作树时，变更页应该显示工作树按钮")
	}
	// 图谱的状态应该在切换后保留
	m.graphRefs = []string{"feat"}
	m.cursor[tabGraph] = 3
	m.cursor[tabChanges] = 5
	m.collapsed["x"] = true

	m.openWorktreePicker()
	if !m.wtPicking || m.wtCursor != 0 {
		t.Fatalf("打开面板时光标应在当前工作树：picking=%v cursor=%d", m.wtPicking, m.wtCursor)
	}
	m.switchWorktree(1)
	if m.wtPicking || !samePath(m.repo.Root, m.worktrees[1].Path) {
		t.Fatalf("应该切到 feat 工作树：%s", m.repo.Root)
	}
	if m.cursor[tabChanges] != 0 || len(m.collapsed) != 0 || m.tab != tabChanges {
		t.Fatal("切换后变更页的状态应该清空，并停在变更页")
	}
	if len(m.graphRefs) != 1 || m.cursor[tabGraph] != 3 {
		t.Fatal("切换工作树不应该影响图谱的筛选和位置")
	}
	if m.currentWorktree() != 1 {
		t.Fatal("当前工作树应该是第二个")
	}
	// 只有一个工作树时不显示按钮、按 t 只给提示
	m.worktrees = m.worktrees[:1]
	if _, ok := m.worktreeButton(); ok {
		t.Fatal("只有一个工作树时不应显示按钮")
	}
	m.openWorktreePicker()
	if m.wtPicking {
		t.Fatal("只有一个工作树时不应打开面板")
	}
	_ = gitx.Worktree{}
}

type wtFilesFixture struct {
	m      Model
	main   string
	feat   string
	gitRun func(dir string, args ...string)
}

// newWTFilesFixture 建主仓库 app（含 order.go，另有只在主工作区磁盘上的 docs/draft.md 和 mainonly.txt）
// 和第二个工作区 app-feat（order.go 内容不同，没有 docs/draft.md）；single 时不建第二个工作区。
func newWTFilesFixture(t *testing.T, single bool) wtFilesFixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SSH_TTY", "test")
	base := t.TempDir()
	main := filepath.Join(base, "app")
	feat := filepath.Join(base, "app-feat")
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(root, rel, s string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	git(main, "init", "-q", "-b", "main")
	write(main, "internal/order/order.go", "package order // MAINCONTENT\n")
	git(main, "add", ".")
	git(main, "commit", "-q", "-m", "init")
	if !single {
		git(main, "worktree", "add", "-q", "-b", "feat", feat)
		write(feat, "internal/order/order.go", "package order // FEATCONTENT\n")
	}
	write(main, "docs/draft.md", "# draft\n")
	write(main, "mainonly.txt", "x\n")

	m := New(main, Options{})
	m.w, m.h = 120, 30
	m.tab = tabFiles
	m = drain(m, m.Init())
	m.worktrees, _ = m.repo.Worktrees()
	// git 列出的是解析过符号链接的真实路径（macOS 临时目录在 /private 下），断言用它
	main = m.worktrees[0].Path
	if !single {
		feat = m.worktrees[1].Path
	}
	return wtFilesFixture{m: m, main: main, feat: feat, gitRun: git}
}

func viewLine(m Model, i int) string {
	lines := strings.Split(m.View(), "\n")
	if i >= len(lines) {
		return ""
	}
	return ansi.Strip(lines[i])
}

// openFileInTree 在文件页逐级展开到 rel 并把光标停在文件上。
func openFileInTree(t *testing.T, m Model, labels ...string) Model {
	t.Helper()
	for i, l := range labels {
		m = moveTo(t, m, l)
		if i < len(labels)-1 {
			m = key(m, enter())
		}
	}
	return m
}

func TestWorktreeButtonInFilesTab(t *testing.T) {
	cases := []struct {
		name   string
		single bool
		tab    tab
		want   bool
	}{
		{"文件页两个工作区显示按钮", false, tabFiles, true},
		{"文件页一个工作区不显示按钮", true, tabFiles, false},
		{"变更页两个工作区照旧显示", false, tabChanges, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newWTFilesFixture(t, c.single)
			m := f.m
			m.tab = c.tab
			got := strings.Contains(viewLine(m, 1), "工作区：app ▾")
			if got != c.want {
				t.Fatalf("标签栏按钮显示=%v，应为 %v：%q", got, c.want, viewLine(m, 1))
			}
			if !c.want && strings.Contains(viewLine(m, 1), "工作区：") {
				t.Fatalf("不应出现工作区按钮：%q", viewLine(m, 1))
			}
			if !c.want && !strings.HasSuffix(strings.TrimRight(viewLine(m, 1), " "), "─") {
				t.Fatalf("没有按钮时横线应画到右端：%q", viewLine(m, 1))
			}
		})
	}
}

func TestFilesTabOpenPickerWithKeyAndClick(t *testing.T) {
	t.Run("按 t 打开面板并停在文件页", func(t *testing.T) {
		m := key(newWTFilesFixture(t, false).m, runes("t"))
		if !m.wtPicking || m.tab != tabFiles {
			t.Fatalf("应打开面板且仍在文件页：picking=%v tab=%d", m.wtPicking, m.tab)
		}
	})
	t.Run("点按钮打开面板", func(t *testing.T) {
		m := newWTFilesFixture(t, false).m
		line := viewLine(m, 1)
		idx := strings.Index(line, "工作区：")
		if idx < 0 {
			t.Fatalf("文件页标签栏没有工作区按钮：%q", line)
		}
		x := textWidth(line[:idx]) + 1
		m = click(m, x, 1, tea.MouseButtonLeft)
		if !m.wtPicking {
			t.Fatal("点按钮应打开工作区面板")
		}
	})
}

func TestFilesSwitchWorktree(t *testing.T) {
	cases := []struct {
		name    string
		select_ []string // 切换前在文件页逐级展开并选中的行
		viaKey  bool
		want    string // "keep" 同一文件被保留；"reset" 全部折叠
	}{
		{"看 order.go 且新工作区也有：展开到该文件（按键）", []string{"internal/", "order/", "order.go"}, true, "keep"},
		{"看 order.go 且新工作区也有：展开到该文件（直接切换）", []string{"internal/", "order/", "order.go"}, false, "keep"},
		{"看 docs/draft.md 而新工作区没有：全部折叠", []string{"docs/", "draft.md"}, true, "reset"},
		{"没在看文件：全部折叠", []string{"docs/"}, false, "reset"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newWTFilesFixture(t, false)
			m := openFileInTree(t, f.m, c.select_...)
			if last := c.select_[len(c.select_)-1]; strings.HasSuffix(last, ".go") || strings.HasSuffix(last, ".md") {
				if hdr, _ := detailPlain(m); !strings.Contains(hdr, last) {
					t.Fatalf("测试前提：右侧应显示 %s：%q", last, hdr)
				}
			}
			if c.viaKey {
				m = key(m, runes("t"))
				m = key(m, runes("j"))
				m = key(m, enter())
			} else {
				m = drain(m, (&m).switchWorktree(1))
			}
			if m.tab != tabFiles {
				t.Fatalf("应留在文件页，实际 tab=%d", m.tab)
			}
			if m.wtPicking || !samePath(m.repo.Root, f.feat) {
				t.Fatalf("应切到 app-feat：%s picking=%v", m.repo.Root, m.wtPicking)
			}
			if !strings.Contains(m.msg, "已切换到工作区 app-feat") {
				t.Fatalf("状态栏消息不对：%q", m.msg)
			}
			if h := viewLine(m, 0); !strings.Contains(h, "app-feat") || !strings.Contains(h, "feat") {
				t.Fatalf("头部应是新工作区的目录名和分支：%q", h)
			}
			if b := viewLine(m, 1); !strings.Contains(b, "工作区：app-feat ▾") {
				t.Fatalf("按钮应换成新工作区：%q", b)
			}
			hdr, rows := detailPlain(m)
			switch c.want {
			case "keep":
				for _, l := range []string{"internal/", "order/", "order.go"} {
					mustRow(t, m, l)
				}
				if got := cursorRow(m); !strings.HasSuffix(got, "order.go") {
					t.Fatalf("光标应停在 order.go：%q\n%s", got, plainJoined(m))
				}
				if !strings.Contains(hdr, "order.go") || !strings.Contains(strings.Join(rows, "\n"), "FEATCONTENT") {
					t.Fatalf("右侧应显示新工作区里的 order.go：%q\n%s", hdr, strings.Join(rows, "\n"))
				}
			case "reset":
				if m.cursor[tabFiles] != 0 {
					t.Fatalf("光标应回到第一行，实际 %d", m.cursor[tabFiles])
				}
				if rowIdx(m, "order/") >= 0 || rowIdx(m, "order.go") >= 0 || rowIdx(m, "draft.md") >= 0 {
					t.Fatalf("目录应全部折叠：\n%s", plainJoined(m))
				}
				if !strings.Contains(hdr, "选中文件查看内容") || !allBlank(rows) {
					t.Fatalf("右侧应提示选中文件查看内容：%q\n%s", hdr, strings.Join(rows, "\n"))
				}
			}
			if rowIdx(m, "mainonly.txt") >= 0 {
				t.Fatalf("文件树应是新工作区的，不应还有主工作区独有的文件：\n%s", plainJoined(m))
			}
		})
	}
}

func TestSwitchWorktreeFromOtherTabs(t *testing.T) {
	cases := []struct {
		name string
		tab  tab
	}{
		{"变更页切换后到变更页", tabChanges},
		{"图谱页切换后到变更页", tabGraph},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newWTFilesFixture(t, false)
			m := f.m
			m.tab = c.tab
			m = drain(m, (&m).switchWorktree(1))
			if m.tab != tabChanges || !samePath(m.repo.Root, f.feat) {
				t.Fatalf("应切到 app-feat 并停在变更页：tab=%d root=%s", m.tab, m.repo.Root)
			}
		})
	}
}

func TestFilesPressTWithSingleWorktree(t *testing.T) {
	m := newWTFilesFixture(t, true).m
	m = key(m, runes("t"))
	if want := "这个仓库只有一个工作区（可以用 git worktree add 新建）"; !strings.Contains(m.msg, want) {
		t.Fatalf("状态栏应是 %q，实际 %q", want, m.msg)
	}
	if m.tab != tabFiles || m.wtPicking {
		t.Fatalf("应停在文件页且不开面板：tab=%d picking=%v", m.tab, m.wtPicking)
	}
}

func TestFilesSwitchWorktreeWithRefreshInflight(t *testing.T) {
	for _, lateArrival := range []bool{false, true} {
		name := "上一轮读取始终没回来"
		if lateArrival {
			name = "上一轮读取在切换之后才回来"
		}
		t.Run(name, func(t *testing.T) {
			f := newWTFilesFixture(t, false)
			m := f.m
			nm, cmd := m.Update(tickMsg{})
			m = nm.(Model)
			if !m.files.inflight {
				t.Fatal("测试前提：文件页收到 tick 后应有一轮读取在途")
			}
			stale := collect(cmd)
			m = drain(m, (&m).switchWorktree(1))
			m.tab = tabFiles // 留在文件页由 TestFilesSwitchWorktree 判定；这里只看读取在途时刷新会不会卡住
			if lateArrival {
				m = feed(m, stale)
			}
			if rowIdx(m, "mainonly.txt") >= 0 {
				t.Fatalf("旧工作区迟到的读取不应污染新工作区的树：\n%s", plainJoined(m))
			}
			if err := os.WriteFile(filepath.Join(f.feat, "newfile.txt"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			m = refresh(m)
			if rowIdx(m, "newfile.txt") < 0 {
				t.Fatalf("切换后文件页应能继续刷新，新建的文件应出现：\n%s", plainJoined(m))
			}
		})
	}
}

func TestFilesGoneWorktreeFallsBackToMain(t *testing.T) {
	setup := func(t *testing.T) (wtFilesFixture, Model) {
		f := newWTFilesFixture(t, false)
		if err := os.WriteFile(filepath.Join(f.feat, "featonly.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		m := drain(f.m, (&f.m).switchWorktree(1))
		m.tab = tabFiles
		m = refresh(m)
		if !samePath(m.repo.Root, f.feat) {
			t.Fatalf("测试前提：应在 app-feat：root=%s", m.repo.Root)
		}
		if err := os.RemoveAll(f.feat); err != nil {
			t.Fatal(err)
		}
		return f, m
	}
	check := func(t *testing.T, f wtFilesFixture, m Model) {
		t.Helper()
		if !samePath(m.repo.Root, f.main) {
			t.Fatalf("应回到主工作区：%s", m.repo.Root)
		}
		if m.tab != tabFiles {
			t.Fatalf("应仍在文件页：tab=%d", m.tab)
		}
		if !strings.Contains(m.msg, "app-feat 已被删除") {
			t.Fatalf("状态栏应提示工作区被删除：%q", m.msg)
		}
		if rowIdx(m, "mainonly.txt") < 0 || rowIdx(m, "featonly.txt") >= 0 {
			t.Fatalf("文件页应显示主工作区的树：\n%s", plainJoined(m))
		}
		if err := os.WriteFile(filepath.Join(f.main, "after.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		m = refresh(m)
		if rowIdx(m, "after.txt") < 0 {
			t.Fatalf("回到主工作区后文件页应能继续刷新：\n%s", plainJoined(m))
		}
	}
	t.Run("定时刷新发现目录没了", func(t *testing.T) {
		f, m := setup(t)
		check(t, f, refresh(m))
	})
	t.Run("只有文件页读目录失败也触发回退", func(t *testing.T) {
		f, m := setup(t)
		msg, ok := dirListCmd(m.repo, []dirReq{{rel: ""}})().(dirListMsg)
		if !ok || msg.errs[""] == "" {
			t.Fatalf("测试前提：读已删除的目录应失败：%+v", msg)
		}
		nm, cmd := m.Update(msg)
		check(t, f, drain(nm.(Model), cmd))
	})
}

type tabBtnSpan struct {
	label  string
	x0, x1 int // 含左右内边距，列号从 0 起，x1 不含
}

func tabBarSpans(t *testing.T, line string, labels []string) []tabBtnSpan {
	t.Helper()
	var out []tabBtnSpan
	for _, l := range labels {
		i := strings.Index(line, l)
		if i < 0 {
			t.Fatalf("标签栏没有 %q：%q", l, line)
		}
		c := textWidth(line[:i])
		out = append(out, tabBtnSpan{l, c - 1, c + textWidth(l) + 1})
	}
	return out
}

func TestTabBarRightButtonsLayoutAndClick(t *testing.T) {
	cases := []struct {
		name    string
		tab     tab
		setup   func(m Model) Model
		labels  []string
		firedBy []func(before, after Model) bool // 与 labels 一一对应
	}{
		{
			name:   "文件页只有工作区按钮",
			tab:    tabFiles,
			labels: []string{"工作区：app ▾"},
			firedBy: []func(b, a Model) bool{
				func(b, a Model) bool { return a.wtPicking },
			},
		},
		{
			name:   "变更页工作区加全部折叠",
			tab:    tabChanges,
			labels: []string{"工作区：app ▾", icons.dirClosed + " 全部折叠"},
			firedBy: []func(b, a Model) bool{
				func(b, a Model) bool { return a.wtPicking },
				func(b, a Model) bool { return strings.Contains(viewLine(a, 1), icons.dirOpen+" 全部展开") },
			},
		},
		{
			name:   "图谱页筛选后的清除加分支按钮",
			tab:    tabGraph,
			setup:  func(m Model) Model { m.graphRefs = []string{"main"}; return m },
			labels: []string{"✕ 全部", "main ▾"},
			firedBy: []func(b, a Model) bool{
				func(b, a Model) bool { return len(a.graphRefs) == 0 },
				func(b, a Model) bool { return a.picking },
			},
		},
		{
			name:   "图谱页没筛选时只有全部分支",
			tab:    tabGraph,
			labels: []string{"全部分支 ▾"},
			firedBy: []func(b, a Model) bool{
				func(b, a Model) bool { return a.picking },
			},
		},
	}
	for _, c := range cases {
		for _, w := range []int{80, 120} {
			t.Run(fmt.Sprintf("%s/宽%d", c.name, w), func(t *testing.T) {
				f := newWTFilesFixture(t, false)
				m := f.m
				m.w, m.h = w, 30
				m.tab = c.tab
				if c.setup != nil {
					m = c.setup(m)
				}
				line := viewLine(m, 1)
				spans := tabBarSpans(t, line, c.labels)

				t.Run("布局", func(t *testing.T) {
					if got := textWidth(line); got != w {
						t.Fatalf("标签栏宽 %d，应为 %d：%q", got, w, line)
					}
					last := spans[len(spans)-1]
					if last.x1 != w-1 {
						t.Fatalf("最后一个按钮应在第 %d 列前结束（右边留 1 列空白），实际 %d：%q", w-1, last.x1, line)
					}
					if !strings.HasSuffix(line, last.label+"  ") {
						t.Fatalf("最后一个按钮右内边距后应恰好 1 列空白到行尾：%q", line)
					}
					for i := 1; i < len(spans); i++ {
						if gap := spans[i].x0 - spans[i-1].x1; gap != 1 {
							t.Fatalf("按钮 %q 和 %q 之间应隔 1 列空白，实际 %d", spans[i-1].label, spans[i].label, gap)
						}
					}
					first := spans[0]
					before := line[:strings.Index(line, first.label)]
					if !strings.HasSuffix(before, "─  ") {
						t.Fatalf("最后一根横线和第一个按钮的左内边距之间应恰好 1 列空白：%q", before)
					}
				})

				t.Run("点击", func(t *testing.T) {
					for i, s := range spans {
						for _, x := range []int{s.x0, s.x1 - 1} {
							after := click(m, x, 1, tea.MouseButtonLeft)
							if !c.firedBy[i](m, after) {
								t.Fatalf("单击 %q 的第 %d 列应触发它", s.label, x)
							}
						}
						after := click(m, s.x0-1, 1, tea.MouseButtonLeft)
						for j := range spans {
							if c.firedBy[j](m, after) {
								t.Fatalf("单击 %q 左边相邻的空白列 %d 不应触发 %q", s.label, s.x0-1, spans[j].label)
							}
						}
					}
				})
			})
		}
	}
}

func TestTabBarWithoutRightButtonsRuleEndsAtSecondLastColumn(t *testing.T) {
	for _, w := range []int{80, 120} {
		t.Run(fmt.Sprintf("宽%d", w), func(t *testing.T) {
			m := newWTFilesFixture(t, true).m
			m.w, m.h = w, 30
			m.tab = tabFiles
			line := viewLine(m, 1)
			if textWidth(line) != w || !strings.HasSuffix(line, "─ ") || strings.HasSuffix(line, "─  ") {
				t.Fatalf("没有右端按钮时横线应画到倒数第 2 列、最后一列空白：%q", line)
			}
		})
	}
}

func TestTabBarRightButtonsNeverOverlapTabs(t *testing.T) {
	cases := []struct {
		name  string
		files int
	}{
		{"变更数 5", 5},
		{"变更数 123", 123},
	}
	for _, c := range cases {
		for w := 40; w <= 90; w++ {
			t.Run(fmt.Sprintf("%s/宽%d", c.name, w), func(t *testing.T) {
				old := i18n.Current()
				t.Cleanup(func() { i18n.Set(old) })
				i18n.Set(i18n.En)
				f := newWTFilesFixture(t, false)
				m := f.m
				m.w, m.h = w, 30
				m.tab = tabChanges
				st := *m.status
				st.Files = make([]gitx.File, c.files)
				m.status = &st

				wt := i18n.Tf("工作区：%s", "app") + " ▾"
				fold := icons.dirClosed + i18n.T(" 全部折叠")
				line := viewLine(m, 1)
				tabs := m.tabButtons()
				last := tabs[len(tabs)-1]

				hasWT, hasFold := strings.Contains(line, wt), strings.Contains(line, fold)
				partial := !hasWT && strings.Contains(line, strings.Fields(wt)[0])
				if partial {
					t.Fatalf("按钮文字被截断：%q", line)
				}
				if strings.Contains(line, strings.Fields(fold)[1]) && !hasFold {
					t.Fatalf("折叠按钮文字被截断：%q", line)
				}
				if hasFold && !hasWT {
					t.Fatalf("工作区按钮不显示时折叠按钮也不该单独显示：%q", line)
				}
				if hasWT {
					spans := tabBarSpans(t, line, []string{wt})
					if gap := spans[0].x0 - last.x1; gap < 1 {
						t.Fatalf("最后一个标签末端（第 %d 列）和第一个按钮左内边距（第 %d 列）之间应至少隔 1 列空白：%q", last.x1, spans[0].x0, line)
					}
				}
				for x := last.x0; x < last.x1; x++ {
					after := click(m, x, 1, tea.MouseButtonLeft)
					if after.tab != tabGraph || after.wtPicking {
						t.Fatalf("单击最后一个标签的第 %d 列应切到图谱页且不打开工作区面板：tab=%v wtPicking=%v：%q", x, after.tab, after.wtPicking, line)
					}
				}
			})
		}
	}
}

func TestTabBarRightButtonsHideThresholds(t *testing.T) {
	btnW := func(label string) int { return textWidth(label) + 2 }

	t.Run("中文文件页第一个按钮左边界 28 列起显示", func(t *testing.T) {
		wt := i18n.Tf("工作区：%s", "app") + " ▾"
		base := 1 + btnW(wt) + 28
		cases := []struct {
			name string
			w    int
			want bool
		}{
			{"左边界恰好 28", base, true},
			{"左边界 27", base - 1, false},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				m := newWTFilesFixture(t, false).m
				m.w, m.h = c.w, 30
				m.tab = tabFiles
				if got := strings.Contains(viewLine(m, 1), wt); got != c.want {
					t.Fatalf("宽 %d 按钮显示=%v，应为 %v：%q", c.w, got, c.want, viewLine(m, 1))
				}
			})
		}
	})

	t.Run("英文变更页变更数 123 按钮显示与否只看 28 列门槛和与标签的间隔", func(t *testing.T) {
		old := i18n.Current()
		t.Cleanup(func() { i18n.Set(old) })
		i18n.Set(i18n.En)
		wt := i18n.Tf("工作区：%s", "app") + " ▾"
		fold := icons.dirClosed + i18n.T(" 全部折叠")
		sawGap1, sawGap0 := false, false
		for w := 40; w <= 90; w++ {
			t.Run(fmt.Sprintf("宽%d", w), func(t *testing.T) {
				m := newWTFilesFixture(t, false).m
				m.w, m.h = w, 30
				m.tab = tabChanges
				st := *m.status
				st.Files = make([]gitx.File, 123)
				m.status = &st

				tabs := m.tabButtons()
				lastEnd := tabs[len(tabs)-1].x1
				first := w - 1 - btnW(wt)
				if w-1-btnW(fold) >= 30 {
					first = w - 1 - btnW(fold) - 1 - btnW(wt)
				}
				want := first >= 28 && first-lastEnd >= 1
				if first >= 28 && first-lastEnd == 1 {
					sawGap1 = true
				}
				if first >= 28 && first-lastEnd == 0 {
					sawGap0 = true
				}
				line := viewLine(m, 1)
				if got := strings.Contains(line, wt); got != want {
					t.Fatalf("宽 %d 第一个按钮左边界 %d、标签末端 %d：按钮显示=%v，应为 %v：%q", w, first, lastEnd, got, want, line)
				}
			})
		}
		if !sawGap1 || !sawGap0 {
			t.Fatalf("扫描范围没有覆盖间隔 1 列(%v)和 0 列(%v)的宽度", sawGap1, sawGap0)
		}
	})

	t.Run("折叠按钮单独靠右放时左边界 30 列起出现", func(t *testing.T) {
		fold := icons.dirClosed + i18n.T(" 全部折叠")
		base := 1 + btnW(fold) + 30
		cases := []struct {
			name string
			w    int
			want bool
		}{
			{"左边界恰好 30", base, true},
			{"左边界 29", base - 1, false},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				m := newWTFilesFixture(t, true).m
				m.w, m.h = c.w, 30
				m.tab = tabChanges
				if got := strings.Contains(viewLine(m, 1), fold); got != c.want {
					t.Fatalf("宽 %d 折叠按钮显示=%v，应为 %v：%q", c.w, got, c.want, viewLine(m, 1))
				}
			})
		}
	})
}

func TestBrowseDirReadNotReissuedUntilResult(t *testing.T) {
	cases := []struct {
		name  string
		start func(t *testing.T, f wtFilesFixture) (Model, []tea.Msg)
	}{
		{"启动", func(t *testing.T, f wtFilesFixture) (Model, []tea.Msg) {
			m := New(f.main, Options{})
			m.w, m.h = 120, 30
			m.tab = tabFiles
			return m, collect(m.Init())
		}},
		{"按 r 手动刷新", func(t *testing.T, f wtFilesFixture) (Model, []tea.Msg) {
			nm, c := f.m.Update(runes("r"))
			return nm.(Model), collect(c)
		}},
		{"切换工作区", func(t *testing.T, f wtFilesFixture) (Model, []tea.Msg) {
			m := f.m
			cmd := (&m).switchWorktree(1)
			return m, collect(cmd)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newWTFilesFixture(t, false)
			m, pending := c.start(t, f)
			if countDirLists(pending) == 0 {
				t.Fatal("测试前提：该操作应发出目录读取")
			}
			if m.tab != tabFiles {
				t.Fatalf("测试前提：应在文件页：%d", m.tab)
			}

			nm, tc := m.Update(tickMsg{})
			m = nm.(Model)
			if n := countDirLists(collect(tc)); n != 0 {
				t.Fatalf("结果回来之前定时刷新不应再发目录读取，实际 %d 条", n)
			}

			m = feed(m, pending)
			_, tc = m.Update(tickMsg{})
			if n := countDirLists(collect(tc)); n == 0 {
				t.Fatal("结果回来后下一次定时刷新应照常发出目录读取")
			}
		})
	}
}

func TestBrowseTabSwitchWhileRevealPending(t *testing.T) {
	f := newWTFilesFixture(t, false)
	addFiles(t, f.feat, 60)
	m := openFileInTree(t, f.m, "internal/", "order/", "order.go")
	cmd := (&m).switchWorktree(1)
	var dirMsgs, others []tea.Msg
	for _, msg := range collect(cmd) {
		if _, ok := msg.(dirListMsg); ok {
			dirMsgs = append(dirMsgs, msg)
		} else {
			others = append(others, msg)
		}
	}
	if len(dirMsgs) == 0 {
		t.Fatal("测试前提：切换应发出目录读取")
	}
	m = feed(m, others)
	m = key(m, runes("2"))
	if m.tab != tabChanges {
		t.Fatalf("测试前提：应在变更页：%d", m.tab)
	}
	m = wheelDown(wheelDown(wheelDown(m)))
	off, cur := m.offset[tabChanges], m.cursor[tabChanges]
	if off == 0 {
		t.Fatalf("测试前提：变更页应已滚动（行数 %d）", len(m.rows))
	}

	for _, msg := range dirMsgs {
		m = send(m, msg)
	}
	if m.offset[tabChanges] != off || m.cursor[tabChanges] != cur {
		t.Fatalf("目录读取结果到达不应改变变更页的滚动位置/光标：offset %d→%d cursor %d→%d",
			off, m.offset[tabChanges], cur, m.cursor[tabChanges])
	}

	m = key(m, runes("1"))
	if got := cursorRow(m); !strings.HasSuffix(got, "order.go") {
		t.Fatalf("切回文件页后光标应在 order.go 上：%q\n%s", got, plainJoined(m))
	}
}
