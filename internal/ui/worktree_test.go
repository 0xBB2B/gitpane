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
