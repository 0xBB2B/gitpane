package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

// tea.Tick 返回的闭包共用同一个代码地址，据此跳过定时器命令，免得每次都等满超时。
var tickCmdPtr = reflect.ValueOf(tick()).Pointer()

func runCmds(cmds []tea.Cmd) []tea.Msg {
	ch := make(chan tea.Msg, len(cmds))
	n := 0
	for _, c := range cmds {
		if c == nil || reflect.ValueOf(c).Pointer() == tickCmdPtr {
			continue
		}
		n++
		go func(c tea.Cmd) { ch <- c() }(c)
	}
	var out []tea.Msg
	deadline := time.After(2 * time.Second)
	for i := 0; i < n; i++ {
		select {
		case msg := <-ch:
			out = append(out, msg)
		case <-deadline:
			return out
		}
	}
	return out
}

// drain 执行 cmd 并把结果消息喂给 Update，直到没有新的加载消息；定时器和转圈动画不喂。
func drain(m Model, cmd tea.Cmd) Model {
	queue := []tea.Cmd{cmd}
	for i := 0; i < 50 && len(queue) > 0; i++ {
		msgs := runCmds(queue)
		queue = nil
		for _, msg := range msgs {
			switch v := msg.(type) {
			case nil, tickMsg, spinner.TickMsg:
			case tea.BatchMsg:
				queue = append(queue, v...)
			default:
				nm, c := m.Update(msg)
				m = nm.(Model)
				if c != nil {
					queue = append(queue, c)
				}
			}
		}
	}
	return m
}

func send(m Model, msg tea.Msg) Model {
	nm, c := m.Update(msg)
	return drain(nm.(Model), c)
}

func key(m Model, k tea.KeyMsg) Model { return send(m, k) }

func refresh(m Model) Model { return send(m, tickMsg{}) }

func click(m Model, x, y int, b tea.MouseButton) Model {
	return send(m, tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: b})
}

type filesFixture struct {
	m    Model
	root string
}

func newFilesModel(t *testing.T, withSecret bool) filesFixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SSH_TTY", "test")
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	write := func(rel, s string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", "node_modules/\n.env\n")
	write(".env", "A=1\n")
	write("internal/order/order.go", "package order\n")
	write("node_modules/x.js", "x\n")
	write("中文.txt", "x\n")
	if err := os.Mkdir(filepath.Join(dir, "tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if withSecret {
		sec := filepath.Join(dir, "secret")
		if err := os.Mkdir(sec, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(sec, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(sec, 0o755) })
	}
	m := New(dir, Options{})
	m.w, m.h = 120, 30
	m = drain(m, m.Init())
	return filesFixture{m: m, root: dir}
}

func listRows(m Model) (raw, plain []string) {
	g := m.geom()
	lines := strings.Split(m.View(), "\n")
	for y := g.listY; y < g.listY+g.listH && y < len(lines); y++ {
		l := ansi.Truncate(lines[y], g.listW, "")
		raw = append(raw, l)
		plain = append(plain, strings.TrimRight(ansi.Strip(l), " "))
	}
	return
}

func rowIdx(m Model, label string) int {
	_, plain := listRows(m)
	for i, p := range plain {
		if strings.HasSuffix(p, label) {
			return i
		}
	}
	return -1
}

func mustRow(t *testing.T, m Model, label string) int {
	t.Helper()
	i := rowIdx(m, label)
	if i < 0 {
		_, plain := listRows(m)
		t.Fatalf("列表里找不到 %q：\n%s", label, strings.Join(plain, "\n"))
	}
	return i
}

func moveTo(t *testing.T, m Model, label string) Model {
	t.Helper()
	i := mustRow(t, m, label)
	m = key(m, runes("g"))
	for ; i > 0; i-- {
		m = key(m, runes("j"))
	}
	return m
}

func cursorRow(m Model) string {
	_, plain := listRows(m)
	i := m.cursor[tabFiles] - m.offset[tabFiles]
	if i < 0 || i >= len(plain) {
		return ""
	}
	return plain[i]
}

func plainJoined(m Model) string {
	_, plain := listRows(m)
	return strings.Join(plain, "\n")
}

func enter() tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyEnter} }
func left() tea.KeyMsg  { return tea.KeyMsg{Type: tea.KeyLeft} }
func right() tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRight} }

func clickRow(m Model, label string, b tea.MouseButton) Model {
	g := m.geom()
	return click(m, g.listX+4, g.listY+rowIdx(m, label)-m.offset[tabFiles], b)
}

func TestFilesInitialRootOnly(t *testing.T) {
	f := newFilesModel(t, true)
	m := f.m
	if m.tab != tabFiles {
		t.Fatalf("启动应在文件页，实际 %d", m.tab)
	}
	_, plain := listRows(m)
	var names []string
	for _, p := range plain {
		if strings.TrimSpace(p) != "" {
			names = append(names, p)
		}
	}
	wantSuffix := []string{"internal/", "node_modules/", "secret/", "tmp/", ".env", ".gitignore", "中文.txt"}
	if len(names) != len(wantSuffix) {
		t.Fatalf("启动后应只有根目录一层 %d 行，实际：\n%s", len(wantSuffix), strings.Join(names, "\n"))
	}
	for i, s := range wantSuffix {
		if !strings.HasSuffix(names[i], s) {
			t.Fatalf("第 %d 行应以 %q 结尾：%q", i, s, names[i])
		}
		isDir := strings.HasSuffix(s, "/")
		if isDir && !strings.Contains(names[i], "▸") {
			t.Fatalf("折叠的目录应带 ▸：%q", names[i])
		}
		if !isDir && strings.ContainsAny(names[i], "▸▾") {
			t.Fatalf("文件行不应带目录箭头：%q", names[i])
		}
	}
	if rowIdx(m, ".git") >= 0 || rowIdx(m, ".git/") >= 0 {
		t.Fatal("不应列出 .git")
	}
	if !strings.HasPrefix(strings.TrimSpace(names[len(names)-2]), ".gitignore") {
		t.Fatalf("文件行不应带 git 状态字母或增删行数：%q", names[len(names)-2])
	}
}

func TestFilesUnexpandedDirNeverRead(t *testing.T) {
	f := newFilesModel(t, false)
	m := f.m
	for i := 0; i < 3; i++ {
		m = refresh(m)
	}
	if _, ok := m.files.children["node_modules"]; ok {
		t.Fatal("未展开的 node_modules 不应被读取")
	}
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	m = refresh(m)
	m = refresh(m)
	if _, ok := m.files.children["node_modules"]; ok {
		t.Fatal("展开别的目录并刷新后 node_modules 仍不应被读取")
	}
	if _, ok := m.files.children["internal"]; !ok {
		t.Fatal("展开的 internal 应已读取")
	}
	if _, ok := m.files.children["tmp"]; ok {
		t.Fatal("未展开的 tmp 不应被读取")
	}
}

func TestFilesExpandCollapse(t *testing.T) {
	cases := []struct {
		name             string
		expand, collapse func(Model) Model
	}{
		{"回车", func(m Model) Model { return key(m, enter()) }, func(m Model) Model { return key(m, enter()) }},
		{"右箭头展开左箭头折叠", func(m Model) Model { return key(m, right()) }, func(m Model) Model { return key(m, left()) }},
		{"单击", func(m Model) Model { return clickRow(m, "internal/", tea.MouseButtonLeft) }, func(m Model) Model { return clickRow(m, "internal/", tea.MouseButtonLeft) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newFilesModel(t, false).m
			m = moveTo(t, m, "internal/")
			m = c.expand(m)
			i := mustRow(t, m, "internal/")
			_, plain := listRows(m)
			if !strings.Contains(plain[i], "▾") {
				t.Fatalf("展开后应是 ▾：%q", plain[i])
			}
			j := mustRow(t, m, "order/")
			child := plain[j]
			if j != i+1 || !strings.Contains(child, "└") || strings.Index(child, "└") > strings.Index(child, "order/") {
				t.Fatalf("展开后下一行应是带连线的 order/：%q", child)
			}
			if strings.Contains(plainJoined(m), "internal/order/") {
				t.Fatal("目录不应压缩成 a/b")
			}
			m = c.collapse(m)
			if rowIdx(m, "order/") >= 0 {
				t.Fatalf("折叠后 order/ 应消失：\n%s", plainJoined(m))
			}
			_, plain = listRows(m)
			if !strings.Contains(plain[mustRow(t, m, "internal/")], "▸") {
				t.Fatal("折叠后应回到 ▸")
			}
		})
	}
}

func TestFilesLeftOnFileGoesToParentDir(t *testing.T) {
	m := newFilesModel(t, false).m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	m = moveTo(t, m, "order/")
	m = key(m, enter())
	m = moveTo(t, m, "order.go")
	m = key(m, left())
	if got := cursorRow(m); !strings.HasSuffix(got, "order/") {
		t.Fatalf("文件上按 ← 应回到 order/ 那一行，实际 %q", got)
	}
	if rowIdx(m, "order.go") < 0 {
		t.Fatal("文件上按 ← 不应折叠目录")
	}
}

func TestFilesCursorKeys(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.KeyMsg
		want int
	}{
		{"j 下移", []tea.KeyMsg{runes("g"), runes("j"), runes("j")}, 2},
		{"k 上移", []tea.KeyMsg{runes("g"), runes("j"), runes("j"), runes("k")}, 1},
		{"下箭头", []tea.KeyMsg{runes("g"), {Type: tea.KeyDown}}, 1},
		{"上箭头", []tea.KeyMsg{runes("g"), {Type: tea.KeyDown}, {Type: tea.KeyDown}, {Type: tea.KeyUp}}, 1},
		{"G 到底", []tea.KeyMsg{runes("G")}, -1},
		{"g 到顶", []tea.KeyMsg{runes("G"), runes("g")}, 0},
		{"顶部再按 k 不越界", []tea.KeyMsg{runes("g"), runes("k")}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newFilesModel(t, false).m
			for _, k := range c.keys {
				m = key(m, k)
			}
			want := c.want
			if want < 0 {
				want = m.itemCount() - 1
			}
			if m.cursor[tabFiles] != want {
				t.Fatalf("光标应在 %d，实际 %d", want, m.cursor[tabFiles])
			}
		})
	}
}

func TestFilesColors(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
	m := newFilesModel(t, false).m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)

	styleOf := func(c lipgloss.TerminalColor) string {
		return strings.SplitN(perChar(fg(c).Render("x"))[0], "=", 2)[1]
	}
	hasAll := func(got, want string) bool {
		have := map[string]bool{}
		for _, g := range strings.Split(got, ",") {
			have[g] = true
		}
		for _, w := range strings.Split(want, ",") {
			if !have[w] {
				return false
			}
		}
		return true
	}
	nameStyle := func(label, name string) string {
		raw, plain := listRows(m)
		i := mustRow(t, m, label)
		col := strings.Index(plain[i], name)
		if col < 0 {
			t.Fatalf("行 %q 里没有 %q", plain[i], name)
		}
		cells := perChar(raw[i])
		pos := len([]rune(plain[i][:col]))
		return strings.SplitN(cells[pos], "=", 2)[1]
	}
	cases := []struct {
		name, label, text string
		color             lipgloss.TerminalColor
	}{
		{"被忽略的目录用最淡的灰", "node_modules/", "node_modules", cFaint},
		{"被忽略的文件用最淡的灰", ".env", ".env", cFaint},
		{"普通文件用正文色", ".gitignore", ".gitignore", cText},
		{"普通目录用蓝色", "tmp/", "tmp", cAccent},
		{"子目录用蓝色", "order/", "order", cAccent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, want := nameStyle(c.label, c.text), styleOf(c.color); !hasAll(got, want) {
				t.Fatalf("%s 的颜色参数 %q 应包含 %q", c.text, got, want)
			}
		})
	}
	t.Run("忽略和正文颜色确实不同", func(t *testing.T) {
		if styleOf(cFaint) == styleOf(cText) {
			t.Fatal("测试前提不成立")
		}
	})
}

func TestFilesSelectedRowStyle(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
	m := newFilesModel(t, false).m
	m = moveTo(t, m, ".gitignore")
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	raw, plain := listRows(m)
	i := m.cursor[tabFiles] - m.offset[tabFiles]
	cells := perChar(raw[i])
	wantBg := strings.SplitN(perChar(lipgloss.NewStyle().Background(cSel).Render("x"))[0], "=", 2)[1]
	have := func(style, p string) bool {
		for _, g := range strings.Split(style, ",") {
			if g == p {
				return true
			}
		}
		return false
	}
	if len(cells) != m.geom().listW {
		t.Fatalf("选中行应铺满列表宽 %d，实际 %d 格", m.geom().listW, len(cells))
	}
	for k, c := range cells {
		st := strings.SplitN(c, "=", 2)[1]
		for _, w := range strings.Split(wantBg, ",") {
			if !have(st, w) {
				t.Fatalf("选中行第 %d 格缺少选中底色参数 %q：%q", k, w, c)
			}
		}
	}
	col := len([]rune(plain[i][:strings.Index(plain[i], ".gitignore")]))
	if st := strings.SplitN(cells[col], "=", 2)[1]; !have(st, "1") {
		t.Fatalf("选中行的名字应加粗：%q", cells[col])
	}
}

func TestFilesEmptyAndPermissionDir(t *testing.T) {
	t.Run("空目录", func(t *testing.T) {
		m := newFilesModel(t, false).m
		m = moveTo(t, m, "tmp/")
		m = key(m, enter())
		_, plain := listRows(m)
		i := mustRow(t, m, "tmp/")
		if !strings.Contains(plain[i+1], "（空）") {
			t.Fatalf("空目录下面应是（空）：%q", plain[i+1])
		}
	})
	t.Run("无权限目录", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Getuid() == 0 {
			t.Skip("root 或 Windows 下权限 000 读得了")
		}
		defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
		defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
		m := newFilesModel(t, true).m
		m = moveTo(t, m, "secret/")
		m = key(m, enter())
		lipgloss.SetColorProfile(termenv.TrueColor)
		lipgloss.SetHasDarkBackground(true)
		raw, plain := listRows(m)
		i := mustRow(t, m, "secret/")
		if !strings.Contains(plain[i+1], "✗ permission denied") {
			t.Fatalf("无权限目录下面应是 ✗ permission denied：%q", plain[i+1])
		}
		wantRed := strings.SplitN(perChar(fg(cRed).Render("x"))[0], "=", 2)[1]
		cells := perChar(raw[i+1])
		col := len([]rune(plain[i+1][:strings.Index(plain[i+1], "✗")]))
		if !strings.Contains(cells[col], wantRed) {
			t.Fatalf("错误行应是红色 %q：%q", wantRed, cells[col])
		}
	})
}

func TestFilesRefreshAddRemove(t *testing.T) {
	f := newFilesModel(t, false)
	m := f.m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	m = moveTo(t, m, "order/")
	m = key(m, enter())
	orderDir := filepath.Join(f.root, "internal", "order")

	extra := filepath.Join(orderDir, "extra.go")
	if err := os.WriteFile(extra, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = refresh(m)
	if rowIdx(m, "extra.go") < 0 {
		t.Fatalf("新文件刷新后应出现：\n%s", plainJoined(m))
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	m = refresh(m)
	if rowIdx(m, "extra.go") >= 0 {
		t.Fatalf("删掉的文件刷新后应消失：\n%s", plainJoined(m))
	}

	t.Run("光标按路径保持", func(t *testing.T) {
		m := moveTo(t, m, ".gitignore")
		if err := os.WriteFile(filepath.Join(f.root, "-a.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(filepath.Join(f.root, "-a.txt"))
		m = refresh(m)
		if rowIdx(m, "-a.txt") < 0 {
			t.Fatal("新文件应出现在列表里")
		}
		if got := cursorRow(m); !strings.HasSuffix(got, ".gitignore") {
			t.Fatalf("上方插入新行后光标应仍在 .gitignore，实际 %q", got)
		}
	})

	t.Run("光标所在文件被删后移到所在目录", func(t *testing.T) {
		m := moveTo(t, m, "order.go")
		if err := os.Remove(filepath.Join(orderDir, "order.go")); err != nil {
			t.Fatal(err)
		}
		m = refresh(m)
		if got := cursorRow(m); !strings.HasSuffix(got, "order/") {
			t.Fatalf("光标应移到 order/ 那一行，实际 %q", got)
		}
	})

	t.Run("根目录下的文件被删后光标到第一行", func(t *testing.T) {
		m := moveTo(t, f.m, ".env")
		if err := os.Remove(filepath.Join(f.root, ".env")); err != nil {
			t.Fatal(err)
		}
		m = refresh(m)
		if m.cursor[tabFiles] != 0 {
			t.Fatalf("光标应在第一行，实际 %d", m.cursor[tabFiles])
		}
	})
}

func menuLabels(m Model) []string {
	var out []string
	for _, it := range m.menu.items {
		if !it.sep {
			out = append(out, it.label)
		}
	}
	return out
}

func buttonX(t *testing.T, m Model, label string) (x, y int) {
	t.Helper()
	g := m.geom()
	line := ansi.Strip(strings.Split(m.View(), "\n")[g.buttonsY])
	i := strings.Index(line, label)
	if i < 0 {
		t.Fatalf("按钮栏没有 %q：%q", label, line)
	}
	return textWidth(line[:i]) + 1, g.buttonsY
}

func TestFilesMenu(t *testing.T) {
	openers := []struct {
		name string
		open func(*testing.T, Model, string) Model
	}{
		{"右键", func(t *testing.T, m Model, label string) Model { return clickRow(m, label, tea.MouseButtonRight) }},
		{"m 键", func(t *testing.T, m Model, label string) Model { return key(moveTo(t, m, label), runes("m")) }},
		{"底部更多按钮", func(t *testing.T, m Model, label string) Model {
			m = moveTo(t, m, label)
			x, y := buttonX(t, m, "⋯ 更多")
			return click(m, x, y, tea.MouseButtonLeft)
		}},
	}
	for _, o := range openers {
		for _, label := range []string{".gitignore", "internal/"} {
			t.Run(o.name+"/"+label, func(t *testing.T) {
				m := o.open(t, newFilesModel(t, false).m, label)
				if !m.menu.open {
					t.Fatal("菜单应该打开")
				}
				if got := strings.Join(menuLabels(m), "|"); got != "复制相对路径|复制绝对路径" {
					t.Fatalf("菜单只应有两项复制：%q", got)
				}
				if m.menu.cursor != 0 || m.menu.items[m.menu.cursor].label != "复制相对路径" {
					t.Fatalf("第一项应默认选中，cursor=%d", m.menu.cursor)
				}
			})
		}
	}
}

func TestFilesMenuCopy(t *testing.T) {
	f := newFilesModel(t, false)
	base := moveTo(t, f.m, "internal/")
	base = key(base, enter())
	base = moveTo(t, base, "order/")
	base = key(base, enter())
	base = moveTo(t, base, "order.go")
	abs := filepath.Join(f.m.repo.Root, "internal", "order", "order.go")
	cases := []struct {
		name string
		keys []tea.KeyMsg
		want string
	}{
		{"相对路径", []tea.KeyMsg{enter()}, "internal/order/order.go"},
		{"绝对路径", []tea.KeyMsg{{Type: tea.KeyDown}, enter()}, abs},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := key(base, runes("m"))
			var cmd tea.Cmd
			for _, k := range c.keys {
				var nm tea.Model
				nm, cmd = m.Update(k)
				m = nm.(Model)
			}
			if cmd == nil {
				t.Fatal("点复制项应返回复制命令")
			}
			stdout := os.Stdout
			tmp, err := os.CreateTemp(t.TempDir(), "stdout")
			if err != nil {
				t.Fatal(err)
			}
			os.Stdout = tmp
			msg := cmd()
			os.Stdout = stdout
			_ = tmp.Close()
			nm, _ := m.Update(msg)
			m = nm.(Model)
			status := strings.Split(ansi.Strip(m.View()), "\n")[m.geom().statusY]
			if !strings.Contains(status, "✓ 已复制") {
				t.Fatalf("状态栏应有「✓ 已复制」：%q", status)
			}
			if m.msg != "已复制 "+c.want {
				t.Fatalf("提示应为「已复制 %s」，实际 %q", c.want, m.msg)
			}
		})
	}
}

func TestFilesButtonsAndStatusBar(t *testing.T) {
	m := newFilesModel(t, false).m
	g := m.geom()
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	btn := strings.Join(strings.Fields(lines[g.buttonsY]), " ")
	if btn != "⋯ 更多 ↻" {
		t.Fatalf("文件页按钮栏只应有「⋯ 更多」「↻」：%q", btn)
	}

	keys := []string{"回车 展开目录", "w 自动换行", "右键 更多操作"}
	cases := []struct {
		name  string
		w     int
		shown int
	}{
		{"宽度够时全显示", 120, 3},
		{"不够时先去掉最后一条", 60, 2},
		{"更窄再去掉一条", 40, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := m
			m.w = c.w
			status := strings.Join(strings.Fields(strings.Split(ansi.Strip(m.View()), "\n")[m.geom().statusY]), " ")
			for i, k := range keys {
				if has := strings.Contains(status, k); has != (i < c.shown) {
					t.Fatalf("w=%d 「%s」应显示=%v：%q", c.w, k, i < c.shown, status)
				}
			}
			if !strings.Contains(status, "? 帮助") || !strings.Contains(status, "q 退出") {
				t.Fatalf("右边应有「? 帮助」「q 退出」：%q", status)
			}
		})
	}
}

func TestFilesLineWidthEqualsScreen(t *testing.T) {
	f := newFilesModel(t, true)
	check := func(t *testing.T, m Model) {
		t.Helper()
		for i, l := range strings.Split(m.View(), "\n") {
			if w := textWidth(ansi.Strip(l)); w != m.w {
				t.Fatalf("第 %d 行宽 %d，应为 %d：%q", i, w, m.w, ansi.Strip(l))
			}
		}
	}
	t.Run("初始", func(t *testing.T) { check(t, f.m) })
	t.Run("展开后", func(t *testing.T) {
		m := moveTo(t, f.m, "internal/")
		m = key(m, enter())
		m = moveTo(t, m, "tmp/")
		m = key(m, enter())
		check(t, m)
	})
	t.Run("选中中文名", func(t *testing.T) { check(t, moveTo(t, f.m, "中文.txt")) })
	t.Run("菜单打开", func(t *testing.T) { check(t, key(moveTo(t, f.m, ".env"), runes("m"))) })
	t.Run("窄屏", func(t *testing.T) {
		m := f.m
		m.w, m.h = 50, 20
		check(t, m)
	})
}

func TestFilesZHasNoEffect(t *testing.T) {
	m := newFilesModel(t, false).m
	m.collapsed["x"] = true
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	before := plainJoined(m)
	m = key(m, runes("z"))
	if len(m.collapsed) != 1 || !m.collapsed["x"] {
		t.Fatalf("文件页按 z 不应改变变更页的折叠状态：%v", m.collapsed)
	}
	if after := plainJoined(m); after != before {
		t.Fatalf("文件页按 z 不应改变树：\n%s\n---\n%s", before, after)
	}
}

func TestFilesTextsTranslated(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.Set(old) })
	for _, l := range []i18n.Lang{i18n.ZhTW, i18n.En, i18n.Ja, i18n.Ko} {
		t.Run(string(l), func(t *testing.T) {
			i18n.Set(i18n.ZhCN)
			m := newFilesModel(t, false).m
			i18n.Set(l)
			status := ansi.Strip(strings.Split(m.View(), "\n")[m.geom().statusY])
			if strings.Contains(status, "展开目录") {
				t.Fatalf("%s 下状态栏的「展开目录」应已翻译：%q", l, status)
			}
			if l == i18n.ZhTW || l == i18n.Ja {
				return
			}
			i18n.Set(i18n.ZhCN)
			m = moveTo(t, m, "tmp/")
			m = key(m, enter())
			i18n.Set(l)
			if strings.Contains(plainJoined(m), "（空）") {
				t.Fatalf("%s 下「（空）」应已翻译：\n%s", l, plainJoined(m))
			}
		})
	}
}

func addFiles(t *testing.T, root string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func wheelDown(m Model) Model {
	g := m.geom()
	return send(m, tea.MouseMsg{X: g.listX + 4, Y: g.listY, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
}

func collect(cmd tea.Cmd) []tea.Msg {
	var out []tea.Msg
	for _, msg := range runCmds([]tea.Cmd{cmd}) {
		if b, ok := msg.(tea.BatchMsg); ok {
			for _, c := range b {
				out = append(out, collect(c)...)
			}
			continue
		}
		switch msg.(type) {
		case nil, tickMsg, spinner.TickMsg:
		default:
			out = append(out, msg)
		}
	}
	return out
}

func feed(m Model, msgs []tea.Msg) Model {
	for _, msg := range msgs {
		nm, _ := m.Update(msg)
		m = nm.(Model)
	}
	return m
}

func TestFilesRefreshKeepsWheelOffset(t *testing.T) {
	f := newFilesModel(t, false)
	addFiles(t, f.root, 60)
	m := refresh(f.m)
	m = wheelDown(m)
	before := m.offset[tabFiles]
	if before == 0 {
		t.Fatal("滚轮后文件页 offset 应变大")
	}
	m = refresh(m)
	if m.offset[tabFiles] != before {
		t.Fatalf("自动刷新不应改变滚轮翻到的位置：%d -> %d", before, m.offset[tabFiles])
	}
}

func TestFilesDataRefreshLeavesChangesTabView(t *testing.T) {
	f := newFilesModel(t, false)
	addFiles(t, f.root, 60)
	m := refresh(f.m)
	m = key(m, runes("2"))
	for i := 0; i < 4; i++ {
		m = wheelDown(m)
	}
	cur, off := m.cursor[tabChanges], m.offset[tabChanges]
	if off <= cur {
		t.Fatalf("滚轮后变更页光标应翻出视口：cursor %d offset %d", cur, off)
	}
	msg, ok := dirListCmd(m.repo, []dirReq{{rel: ""}})().(dirListMsg)
	if !ok {
		t.Fatal("读取命令应返回 dirListMsg")
	}
	nm, _ := m.Update(msg)
	m = nm.(Model)
	if m.cursor[tabChanges] != cur || m.offset[tabChanges] != off {
		t.Fatalf("文件页数据刷新不应改动变更页：cursor %d -> %d，offset %d -> %d", cur, m.cursor[tabChanges], off, m.offset[tabChanges])
	}
}

func TestFilesCollapsedDirNotReadAndReopensFolded(t *testing.T) {
	m := newFilesModel(t, false).m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	m = moveTo(t, m, "order/")
	m = key(m, enter())
	m = moveTo(t, m, "internal/")
	m = key(m, enter())

	delete(m.files.children, "internal/order")
	nm, c := m.Update(tickMsg{})
	m = nm.(Model)
	for _, msg := range collect(c) {
		if l, ok := msg.(dirListMsg); ok {
			if _, read := l.lists["internal/order"]; read {
				t.Fatal("上级折叠后刷新不应读取 internal/order")
			}
			if _, read := l.errs["internal/order"]; read {
				t.Fatal("上级折叠后刷新不应读取 internal/order")
			}
		}
	}
	m = feed(m, collect(c))
	if _, ok := m.files.children["internal/order"]; ok {
		t.Fatal("上级折叠后刷新不应再读取 internal/order")
	}

	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	_, plain := listRows(m)
	if got := plain[mustRow(t, m, "order/")]; !strings.Contains(got, "▸") {
		t.Fatalf("重新展开 internal 后 order/ 应是折叠的 ▸：%q", got)
	}
}

func TestFilesCursorOnRemovedExpandedDirGoesToParent(t *testing.T) {
	f := newFilesModel(t, false)
	m := f.m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())
	m = moveTo(t, m, "order/")
	m = key(m, enter())
	if err := os.RemoveAll(filepath.Join(f.root, "internal", "order")); err != nil {
		t.Fatal(err)
	}
	m = refresh(m)
	if got := cursorRow(m); !strings.HasSuffix(got, "internal/") {
		t.Fatalf("光标应落在 internal/ 那一行，实际 %q", got)
	}
}

func TestFilesSwitchRepoClearsTree(t *testing.T) {
	f := newFilesModel(t, false)
	m := f.m
	m = moveTo(t, m, "internal/")
	m = key(m, enter())

	other := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = other
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	if err := os.MkdirAll(filepath.Join(other, "onlyhere"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.repos = []repoEntry{{path: f.root, rel: "a"}, {path: other, rel: "b"}}
	if c := m.switchRepo(1); c == nil {
		t.Fatal("切换仓库应返回加载命令")
	}
	if len(m.files.children) != 0 {
		t.Fatalf("切换后文件树缓存应为空：%v", m.files.children)
	}
	if got := plainJoined(m); strings.Contains(got, "internal/") || strings.Contains(got, "order") {
		t.Fatalf("新仓库读取结果返回前不应残留上一个仓库的目录：\n%s", got)
	}
}

func countDirLists(msgs []tea.Msg) int {
	n := 0
	for _, msg := range msgs {
		if _, ok := msg.(dirListMsg); ok {
			n++
		}
	}
	return n
}

func TestFilesStaleDirListDropped(t *testing.T) {
	f := newFilesModel(t, false)
	nm, c1 := f.m.Update(tickMsg{})
	m := feed(nm.(Model), collect(c1))

	if err := os.WriteFile(filepath.Join(f.root, "fresh.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, c2 := m.Update(tickMsg{})
	m = feed(nm.(Model), collect(c2))
	if rowIdx(m, "fresh.txt") < 0 {
		t.Fatalf("新结果应进入文件树：\n%s", plainJoined(m))
	}

	if m.files.gen < 2 {
		t.Fatalf("两轮刷新后代次应至少为 2：%d", m.files.gen)
	}
	stale := dirListMsg{
		gen:   m.files.gen - 1,
		root:  m.repo.Root,
		lists: map[string][]gitx.Entry{"": {{Name: "old.txt", Path: "old.txt"}}},
		errs:  map[string]string{},
	}
	m = feed(m, []tea.Msg{stale})
	if rowIdx(m, "fresh.txt") < 0 || rowIdx(m, "old.txt") >= 0 {
		t.Fatalf("较旧的读取结果应被丢弃、保留新结果：\n%s", plainJoined(m))
	}
}

func TestFilesRefreshNotReissuedWhileInFlight(t *testing.T) {
	f := newFilesModel(t, false)
	nm, c1 := f.m.Update(tickMsg{})
	m := nm.(Model)

	nm, c2 := m.Update(tickMsg{})
	m = nm.(Model)
	if n := countDirLists(collect(c2)); n != 0 {
		t.Fatalf("上一轮刷新结果未回来时不应再发目录读取，实际 %d 条", n)
	}

	m = feed(m, collect(c1))
	_, c3 := m.Update(tickMsg{})
	if n := countDirLists(collect(c3)); n == 0 {
		t.Fatal("上一轮结果回来后，下一次 tick 应重新发出目录读取")
	}
}

func TestFilesExpandNotBlockedByInFlightRefresh(t *testing.T) {
	f := newFilesModel(t, false)
	nm, _ := f.m.Update(tickMsg{})
	m := moveTo(t, nm.(Model), "internal/")
	m = key(m, enter())
	if rowIdx(m, "order/") < 0 {
		t.Fatalf("上一轮刷新未回来时展开目录仍应读取并显示子项：\n%s", plainJoined(m))
	}
}
