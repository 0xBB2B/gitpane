package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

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

// 语法高亮一定会返回，但慢机器上可能超过 2 秒，所以不受其他命令共用的 2 秒截止限制。
var highlightCmdPtr = reflect.ValueOf(highlightCmd("", "", "", new(atomic.Uint64), 0)).Pointer()

func runCmds(cmds []tea.Cmd) []tea.Msg {
	type result struct {
		msg tea.Msg
		hl  bool
	}
	ch := make(chan result, len(cmds))
	pendingOther, pendingHL := 0, 0
	for _, c := range cmds {
		ptr := reflect.ValueOf(c).Pointer()
		if c == nil || ptr == tickCmdPtr {
			continue
		}
		hl := ptr == highlightCmdPtr
		if hl {
			pendingHL++
		} else {
			pendingOther++
		}
		go func(c tea.Cmd) { ch <- result{c(), hl} }(c)
	}
	var out []tea.Msg
	soft := time.After(2 * time.Second)
	hard := time.After(60 * time.Second)
	otherDone := false
	for pendingHL > 0 || (!otherDone && pendingOther > 0) {
		var softCh <-chan time.Time
		if !otherDone {
			softCh = soft
		}
		select {
		case r := <-ch:
			switch {
			case r.hl:
				pendingHL--
				out = append(out, r.msg)
			case !otherDone:
				pendingOther--
				out = append(out, r.msg)
			}
		case <-softCh:
			otherDone = true
		case <-hard:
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
	isolateConfig(t)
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
	m = key(m, runes("3"))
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
	if !strings.HasPrefix(strings.TrimPrefix(strings.TrimPrefix(treeConnector(names[len(names)-2]), "├ "), "└ "), ".gitignore") {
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

func putFile(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func numberedLines(prefix string, n int) []byte {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "%s %d\n", prefix, i)
	}
	return []byte(b.String())
}

const orderLongLine = 5

func orderGoSource() []byte {
	lines := []string{
		"package order",
		`import "fmt"`,
		"func A() {",
		"\tfmt.Println(\"a\")",
		"// " + strings.Repeat("x", 297),
		"}",
	}
	for i := 0; i < 60; i++ {
		lines = append(lines, fmt.Sprintf("var v%d = %d", i, i))
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

func moveToLazy(t *testing.T, m Model, label string) (Model, tea.Cmd) {
	t.Helper()
	i := mustRow(t, m, label)
	m = key(m, runes("g"))
	for ; i > 1; i-- {
		m = key(m, runes("j"))
	}
	nm, cmd := m.Update(runes("j"))
	return nm.(Model), cmd
}

func openOrderGo(t *testing.T) Model {
	t.Helper()
	f := newFilesModel(t, false)
	putFile(t, f.root, "internal/order/order.go", orderGoSource())
	m := moveTo(t, f.m, "internal/")
	m = key(m, enter())
	m = moveTo(t, m, "order/")
	m = key(m, enter())
	return moveTo(t, m, "order.go")
}

func detailRaw(m Model) (hdr string, rows []string) {
	g := m.geom()
	lines := strings.Split(m.View(), "\n")
	cut := func(y int) string {
		if y >= len(lines) {
			return ""
		}
		return ansi.Cut(lines[y], g.detailX, g.detailX+g.detailW)
	}
	hdr = cut(g.detailHdrY)
	for y := g.detailY; y < g.detailY+g.detailH; y++ {
		rows = append(rows, cut(y))
	}
	return
}

func detailPlain(m Model) (hdr string, rows []string) {
	h, raws := detailRaw(m)
	hdr = strings.TrimRight(ansi.Strip(h), " ")
	for _, r := range raws {
		rows = append(rows, strings.TrimRight(ansi.Strip(r), " "))
	}
	return
}

func paneText(m Model) string {
	h, rows := detailPlain(m)
	return h + "\n" + strings.Join(rows, "\n")
}

func styleAt(t *testing.T, raw, sub string) string {
	t.Helper()
	plain := ansi.Strip(raw)
	i := strings.Index(plain, sub)
	if i < 0 {
		t.Fatalf("行里没有 %q：%q", sub, plain)
	}
	cells := perChar(raw)
	pos := len([]rune(plain[:i]))
	return strings.SplitN(cells[pos], "=", 2)[1]
}

func colorParams(c lipgloss.TerminalColor) string {
	return strings.SplitN(perChar(fg(c).Render("x"))[0], "=", 2)[1]
}

func hasParams(got, want string) bool {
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

func trueColor(t *testing.T) {
	t.Helper()
	oldP, oldD := lipgloss.ColorProfile(), lipgloss.HasDarkBackground()
	t.Cleanup(func() {
		lipgloss.SetColorProfile(oldP)
		lipgloss.SetHasDarkBackground(oldD)
	})
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
}

func allBlank(rows []string) bool {
	for _, r := range rows {
		if strings.TrimSpace(r) != "" {
			return false
		}
	}
	return true
}

func TestHumanSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{248 * 1024, "248 KB"},
		{1024 * 1024, "1.0 MB"},
		{3565158, "3.4 MB"},
		{1572864, "1.5 MB"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			if got := humanSize(c.n); got != c.want {
				t.Fatalf("humanSize(%d) = %q，应为 %q", c.n, got, c.want)
			}
		})
	}
}

func TestFileContentNoSelection(t *testing.T) {
	f := newFilesModel(t, false)
	cases := []struct {
		name string
		m    Model
	}{
		{"刚启动", f.m},
		{"光标在目录上", moveTo(t, f.m, "internal/")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hdr, rows := detailPlain(c.m)
			if !strings.Contains(hdr, "选中文件查看内容") {
				t.Fatalf("标题栏应提示选中文件查看内容：%q", hdr)
			}
			if strings.Contains(hdr, "加载中") || !allBlank(rows) {
				t.Fatalf("没选文件时内容区应为空：%q\n%s", hdr, strings.Join(rows, "\n"))
			}
		})
	}
}

func TestFileContentLoading(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "live.txt", []byte("hello\n"))
	m := refresh(f.m)
	m, cmd := moveToLazy(t, m, "live.txt")
	t.Run("读完之前", func(t *testing.T) {
		hdr, rows := detailPlain(m)
		if !strings.Contains(hdr, "加载中…") || !allBlank(rows) {
			t.Fatalf("内容没返回时应显示加载中且内容区为空：%q\n%s", hdr, strings.Join(rows, "\n"))
		}
	})
	t.Run("读完之后", func(t *testing.T) {
		m = feed(m, collect(cmd))
		hdr, rows := detailPlain(m)
		if strings.Contains(hdr, "加载中") || !strings.Contains(hdr, "live.txt") {
			t.Fatalf("读完后标题栏应是文件名：%q", hdr)
		}
		if !strings.Contains(rows[0], "hello") {
			t.Fatalf("读完后应显示内容：%q", rows[0])
		}
	})
}

func TestFileContentHeader(t *testing.T) {
	t.Run("子目录文件带所在目录", func(t *testing.T) {
		hdr, _ := detailPlain(openOrderGo(t))
		if !strings.Contains(hdr, "order.go  internal/order") {
			t.Fatalf("标题栏应为「order.go  internal/order」：%q", hdr)
		}
	})
	t.Run("根目录文件只有文件名", func(t *testing.T) {
		f := newFilesModel(t, false)
		putFile(t, f.root, "live.txt", []byte("hello\n"))
		m := moveTo(t, refresh(f.m), "live.txt")
		hdr, _ := detailPlain(m)
		if !strings.HasSuffix(strings.TrimSpace(hdr), "live.txt") {
			t.Fatalf("根目录文件标题栏应以文件名结尾：%q", hdr)
		}
	})
	t.Run("右端滚动百分比", func(t *testing.T) {
		m := openOrderGo(t)
		g := m.geom()
		n := len(m.visibleDetail())
		if n <= g.detailH {
			t.Fatalf("测试前提：内容应超过一屏，%d 行 / %d", n, g.detailH)
		}
		want := fmt.Sprintf("%d%%", min(100, 100*(m.detailOff+g.detailH)/n))
		if hdr, _ := detailPlain(m); !strings.Contains(hdr, want) {
			t.Fatalf("标题栏应含 %s：%q", want, hdr)
		}
	})
}

func TestFileContentLineNumbers(t *testing.T) {
	m := openOrderGo(t)
	_, rows := detailPlain(m)
	cases := []struct {
		name    string
		row     int
		prefix  string
		content string
	}{
		{"第 1 行右对齐两位", 0, "  1  ", "package order"},
		{"第 2 行", 1, "  2  ", `import "fmt"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !strings.HasPrefix(rows[c.row], c.prefix) {
				t.Fatalf("行首应是 %q：%q", c.prefix, rows[c.row])
			}
			if !strings.HasPrefix(strings.TrimPrefix(rows[c.row], c.prefix), c.content) {
				t.Fatalf("行号后应直接是 %q（没有 +/- 标记）：%q", c.content, rows[c.row])
			}
		})
	}
	t.Run("两位数行号仍右对齐", func(t *testing.T) {
		for _, r := range rows {
			if strings.HasPrefix(r, " 10  ") {
				return
			}
		}
		t.Fatalf("内容区应有一行行首是 \" 10  \"（第 10 行右对齐）\n%s", strings.Join(rows, "\n"))
	})
	t.Run("行号灰色", func(t *testing.T) {
		trueColor(t)
		_, raws := detailRaw(m)
		got := styleAt(t, raws[0], "1")
		if !hasParams(got, colorParams(cFaint)) && !hasParams(got, colorParams(cMuted)) {
			t.Fatalf("行号应是灰色，实际 %q", got)
		}
	})
	t.Run("正文 text 色", func(t *testing.T) {
		trueColor(t)
		_, raws := detailRaw(m)
		got := styleAt(t, raws[0], "order")
		if !hasParams(got, colorParams(cText)) {
			t.Fatalf("正文应是 text 色，实际 %q", got)
		}
	})
	t.Run("制表符按 4 个空格显示", func(t *testing.T) {
		f := newFilesModel(t, false)
		putFile(t, f.root, "tab.txt", []byte("\tx\n"))
		_, rows := detailPlain(moveTo(t, refresh(f.m), "tab.txt"))
		if want := " 1  " + "    x"; rows[0] != want {
			t.Fatalf("制表符应显示为 4 个空格：\n got %q\nwant %q", rows[0], want)
		}
	})
}

func TestFileContentWrap(t *testing.T) {
	m := openOrderGo(t)
	if !m.wrap {
		t.Fatal("测试前提：默认自动换行")
	}
	t.Run("默认折行且续行行号栏为空", func(t *testing.T) {
		_, rows := detailPlain(m)
		long := orderLongLine - 1
		if !strings.HasPrefix(rows[long], "  5  // ") {
			t.Fatalf("长行首行应带行号：%q", rows[long])
		}
		next := -1
		for i := long + 1; i < len(rows); i++ {
			if strings.HasPrefix(rows[i], "  6  ") {
				next = i
				break
			}
		}
		if next < long+3 {
			t.Fatalf("300 字符的长行应折成至少 3 个屏幕行，下一行号出现在第 %d 行（长行在第 %d 行）\n%s", next, long, strings.Join(rows, "\n"))
		}
		for i := long + 1; i < next; i++ {
			if !strings.HasPrefix(rows[i], "     ") || !strings.Contains(rows[i], "x") {
				t.Fatalf("续行行号栏应留空且有内容：%q", rows[i])
			}
		}
	})
	t.Run("w 切到截断", func(t *testing.T) {
		m := key(m, runes("w"))
		if m.wrap {
			t.Fatal("按 w 后应关闭自动换行")
		}
		_, rows := detailPlain(m)
		long := orderLongLine - 1
		if !strings.HasPrefix(rows[long], "  5  ") || !strings.HasSuffix(rows[long], "…") {
			t.Fatalf("截断的长行应以 … 结尾：%q", rows[long])
		}
		if !strings.HasPrefix(rows[long+1], "  6  ") {
			t.Fatalf("截断后下一行就是第 6 行：%q", rows[long+1])
		}
	})
}

func TestFileContentBinary(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "blob.bin", make([]byte, 248*1024))
	m := moveTo(t, refresh(f.m), "blob.bin")
	_, rows := detailPlain(m)
	if rows[0] != "" || rows[1] != "   二进制文件，不显示内容 · 248 KB" {
		t.Fatalf("第 1 行应空、第 2 行应是 3 列空白 + 二进制提示：%q / %q", rows[0], rows[1])
	}
	if !allBlank(rows[2:]) {
		t.Fatalf("二进制文件内容区只有一行：\n%s", strings.Join(rows, "\n"))
	}
}

func TestFileContentTruncated(t *testing.T) {
	f := newFilesModel(t, false)
	const size = 3565158
	data := []byte(strings.Repeat(strings.Repeat("a", 79)+"\n", size/80+1))[:size]
	putFile(t, f.root, "huge.txt", data)
	m := moveTo(t, refresh(f.m), "huge.txt")
	m.detailOff = 1 << 30
	m.clampOffset()
	_, rows := detailPlain(m)
	last, prev := rows[len(rows)-1], rows[len(rows)-2]
	if last != "   文件有 3.4 MB，只显示了前 1 MB" {
		t.Fatalf("最后一行应是截断提示：%q", last)
	}
	if strings.TrimSpace(prev) != "" {
		t.Fatalf("提示前应空一行：%q", prev)
	}
	t.Run("提示黄色", func(t *testing.T) {
		trueColor(t)
		_, raws := detailRaw(m)
		if got := styleAt(t, raws[len(raws)-1], "文件有"); !hasParams(got, colorParams(cYellow)) {
			t.Fatalf("提示应是黄色，实际 %q", got)
		}
	})
}

func TestFileContentPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("root 或 Windows 下 chmod 000 不影响读取")
	}
	f := newFilesModel(t, false)
	putFile(t, f.root, "noperm.txt", []byte("secret\n"))
	p := filepath.Join(f.root, "noperm.txt")
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
	m := moveTo(t, refresh(f.m), "noperm.txt")
	_, rows := detailPlain(m)
	if rows[0] != "" || rows[1] != "   ✗ 无法读取：permission denied" {
		t.Fatalf("第 1 行应空、第 2 行应是 3 列空白 + 读取失败原因：%q / %q", rows[0], rows[1])
	}
	if !allBlank(rows[2:]) {
		t.Fatalf("读取失败时内容区只有一条提示：\n%s", strings.Join(rows, "\n"))
	}
	t.Run("红色", func(t *testing.T) {
		trueColor(t)
		_, raws := detailRaw(m)
		if got := styleAt(t, raws[1], "无法读取"); !hasParams(got, colorParams(cRed)) {
			t.Fatalf("提示应是红色，实际 %q", got)
		}
	})
}

func TestFileContentDeletedWhileViewing(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "gone.txt", []byte("bye\n"))
	m := moveTo(t, refresh(f.m), "gone.txt")
	if err := os.Remove(filepath.Join(f.root, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	m = refresh(m)
	hdr, rows := detailPlain(m)
	if !strings.Contains(hdr, "gone.txt") {
		t.Fatalf("标题栏应仍是原文件名：%q", hdr)
	}
	if rows[0] != "" || rows[1] != "   文件已不存在" {
		t.Fatalf("第 1 行应空、第 2 行应是 3 列空白 + 文件已不存在：%q / %q", rows[0], rows[1])
	}
	if !allBlank(rows[2:]) {
		t.Fatalf("文件已不存在时内容区只有一条提示：\n%s", strings.Join(rows, "\n"))
	}
	t.Run("之后按键照常", func(t *testing.T) {
		m := key(key(m, runes("g")), runes("j"))
		if m.cursor[tabFiles] != 1 {
			t.Fatalf("按 g、j 后光标应在第 2 行：%d", m.cursor[tabFiles])
		}
		m = moveTo(t, m, ".gitignore")
		if hdr, _ := detailPlain(m); !strings.Contains(hdr, ".gitignore") {
			t.Fatalf("光标移到别的文件后标题栏应更新：%q", hdr)
		}
	})
}

func TestFileContentRefreshKeepsScroll(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "live.txt", numberedLines("line", 200))
	m := moveTo(t, refresh(f.m), "live.txt")
	g := m.geom()
	m.detailOff = 49
	t.Run("内容变了滚动位置不变", func(t *testing.T) {
		data := numberedLines("line", 200)
		data = []byte(strings.Replace(string(data), "line 50\n", "changed 50\n", 1))
		putFile(t, f.root, "live.txt", data)
		m := refresh(m)
		if m.detailOff != 49 {
			t.Fatalf("detailOff 应保持 49：%d", m.detailOff)
		}
		if _, rows := detailPlain(m); !strings.Contains(rows[0], "changed 50") {
			t.Fatalf("内容应更新为新的：%q", rows[0])
		}
	})
	t.Run("新内容变短时夹到末尾", func(t *testing.T) {
		putFile(t, f.root, "live.txt", numberedLines("line", 30))
		m := refresh(m)
		if want := 30 - g.detailH; m.detailOff != want {
			t.Fatalf("detailOff 应夹到 %d：%d", want, m.detailOff)
		}
		if _, rows := detailPlain(m); !strings.Contains(rows[len(rows)-1], "line 30") {
			t.Fatalf("最后一行应是 line 30：%q", rows[len(rows)-1])
		}
	})
}

func TestFileContentScroll(t *testing.T) {
	cases := []struct {
		name string
		act  func(Model) Model
		want func(off, half int) bool
	}{
		{"J 向下", func(m Model) Model { return key(m, runes("J")) }, func(off, half int) bool { return off == half }},
		{"滚轮向下", func(m Model) Model {
			g := m.geom()
			return send(m, tea.MouseMsg{X: g.detailX + 2, Y: g.detailY + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
		}, func(off, half int) bool { return off > 0 }},
		{"J J K 回退半屏", func(m Model) Model { return key(key(key(m, runes("J")), runes("J")), runes("K")) }, func(off, half int) bool { return off == half }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := openOrderGo(t)
			half := max(1, m.geom().detailH/2)
			m = c.act(m)
			if !c.want(m.detailOff, half) {
				t.Fatalf("detailOff = %d（半屏 %d）", m.detailOff, half)
			}
		})
	}
}

func TestFileContentSelectCopyWithoutLineNumbers(t *testing.T) {
	m := openOrderGo(t)
	g := m.geom()
	t.Run("从行号栏整行拖选两行", func(t *testing.T) {
		m, cmd := drag(m, g.detailX, g.detailY, g.detailX+g.detailW-1, g.detailY+1)
		if cmd == nil {
			t.Fatal("松开后应触发复制")
		}
		if got, want := m.selectedText(), "package order\nimport \"fmt\""; got != want {
			t.Fatalf("复制内容不应含行号：\n got %q\nwant %q", got, want)
		}
	})
	t.Run("单行内选一部分", func(t *testing.T) {
		_, rows := detailPlain(m)
		col := strings.Index(rows[0], "package")
		if col < 0 {
			t.Fatalf("第一行没有 package：%q", rows[0])
		}
		m, _ := drag(m, g.detailX+col+8, g.detailY, g.detailX+col+12, g.detailY)
		if got := m.selectedText(); got != "order" {
			t.Fatalf("应只复制选中的字：%q", got)
		}
	})
}

func TestFileContentCursorOnDirClearsPane(t *testing.T) {
	check := func(t *testing.T, m Model) {
		t.Helper()
		hdr, rows := detailPlain(m)
		if !strings.Contains(hdr, "选中文件查看内容") || strings.Contains(hdr, "order.go") || !allBlank(rows) {
			t.Fatalf("光标回到目录行后标题栏应是「选中文件查看内容」且内容区为空：%q\n%s", hdr, strings.Join(rows, "\n"))
		}
	}
	t.Run("按 ← 回到目录行", func(t *testing.T) {
		m := openOrderGo(t)
		if hdr, _ := detailPlain(m); !strings.Contains(hdr, "order.go") {
			t.Fatalf("测试前提：右侧应显示 order.go：%q", hdr)
		}
		m = key(m, left())
		if got := cursorRow(m); !strings.Contains(got, "order/") {
			t.Fatalf("测试前提：光标应在 order/ 行：%q", got)
		}
		check(t, m)
	})
	for _, label := range []string{"order/", "internal/"} {
		t.Run("鼠标单击"+label, func(t *testing.T) {
			m := clickRow(openOrderGo(t), label, tea.MouseButtonLeft)
			if got := cursorRow(m); !strings.Contains(got, label) {
				t.Fatalf("测试前提：光标应在 %s 行：%q", label, got)
			}
			check(t, m)
		})
	}
}

func TestFileContentUnchangedRefreshKeepsLines(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "live.txt", numberedLines("line", 50))
	m := moveTo(t, refresh(f.m), "live.txt")
	if len(m.detail.lines) == 0 {
		t.Fatal("测试前提：应已加载内容")
	}
	first := &m.detail.lines[0]
	t.Run("文件没改则不重建", func(t *testing.T) {
		m2 := refresh(m)
		if len(m2.detail.lines) != len(m.detail.lines) || &m2.detail.lines[0] != first {
			t.Fatal("内容没变的刷新应沿用原来的 lines，不应重建")
		}
	})
	t.Run("文件改了则重建并更新", func(t *testing.T) {
		putFile(t, f.root, "live.txt", []byte(strings.Replace(string(numberedLines("line", 50)), "line 1\n", "changed 1\n", 1)))
		m2 := refresh(m)
		if &m2.detail.lines[0] == first {
			t.Fatal("文件改了之后 lines 应重建")
		}
		if _, rows := detailPlain(m2); !strings.Contains(rows[0], "changed 1") {
			t.Fatalf("内容应更新：%q", rows[0])
		}
	})
}

func TestFileContentTextsTranslated(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.Set(old) })
	states := []struct{ name, orig string }{
		{"未选中", "选中文件查看内容"},
		{"加载中", "加载中"},
		{"二进制", "二进制文件"},
		{"超过 1 MB", "只显示了前"},
		{"已删除", "文件已不存在"},
		{"无权限", "无法读取"},
	}
	build := func(t *testing.T, l i18n.Lang) map[string]string {
		i18n.Set(l)
		f := newFilesModel(t, false)
		putFile(t, f.root, "blob.bin", make([]byte, 2048))
		putFile(t, f.root, "huge.txt", []byte(strings.Repeat(strings.Repeat("a", 79)+"\n", 1<<20/80+2000)))
		putFile(t, f.root, "gone.txt", []byte("x\n"))
		putFile(t, f.root, "live.txt", []byte("x\n"))
		canDeny := runtime.GOOS != "windows" && os.Geteuid() != 0
		if canDeny {
			putFile(t, f.root, "noperm.txt", []byte("x\n"))
			p := filepath.Join(f.root, "noperm.txt")
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		}
		m := refresh(f.m)
		out := map[string]string{"未选中": paneText(moveTo(t, m, "internal/"))}
		lazy, _ := moveToLazy(t, m, "live.txt")
		out["加载中"] = paneText(lazy)
		out["二进制"] = paneText(moveTo(t, m, "blob.bin"))
		huge := moveTo(t, m, "huge.txt")
		huge.detailOff = 1 << 30
		huge.clampOffset()
		out["超过 1 MB"] = paneText(huge)
		if canDeny {
			out["无权限"] = paneText(moveTo(t, m, "noperm.txt"))
		}
		gone := moveTo(t, m, "gone.txt")
		if err := os.Remove(filepath.Join(f.root, "gone.txt")); err != nil {
			t.Fatal(err)
		}
		out["已删除"] = paneText(refresh(gone))
		return out
	}
	base := build(t, i18n.ZhCN)
	for _, s := range states {
		if txt, ok := base[s.name]; ok && !strings.Contains(txt, s.orig) {
			t.Fatalf("简体中文下「%s」状态应含 %q：\n%s", s.name, s.orig, txt)
		}
	}
	for _, l := range []i18n.Lang{i18n.ZhTW, i18n.En, i18n.Ja, i18n.Ko} {
		t.Run(string(l), func(t *testing.T) {
			got := build(t, l)
			for _, s := range states {
				txt, ok := got[s.name]
				if !ok {
					continue
				}
				if strings.Contains(txt, s.orig) {
					t.Fatalf("%s 下「%s」状态应已翻译，仍含 %q：\n%s", l, s.name, s.orig, txt)
				}
			}
		})
	}
}

// treeConnector 取出行里从第一个连线字符开始的部分，忽略行首的光标和留白。
func treeConnector(row string) string {
	if i := strings.IndexAny(row, "├└│"); i >= 0 {
		return row[i:]
	}
	return row
}

func TestFilesTreeConnectors(t *testing.T) {
	t.Run("根下条目有连线且最后一行是 └", func(t *testing.T) {
		f := newFilesModel(t, false)
		_, plain := listRows(f.m)
		var names []string
		for _, p := range plain {
			if strings.TrimSpace(p) != "" {
				names = append(names, treeConnector(p))
			}
		}
		if len(names) < 2 {
			t.Fatalf("根下应有多行：%v", names)
		}
		for i, n := range names {
			want := "├ "
			if i == len(names)-1 {
				want = "└ "
			}
			if !strings.HasPrefix(n, want) {
				t.Fatalf("第 %d 行应以 %q 开头：%q", i, want, n)
			}
		}
		if !strings.HasSuffix(names[len(names)-1], "中文.txt") || !strings.HasPrefix(names[0], "├ ▸") {
			t.Fatalf("首行应是 ├ ▸ 目录，末行应是 └ 中文.txt：%q / %q", names[0], names[len(names)-1])
		}
	})
	t.Run("展开的目录下一层接上一层连线", func(t *testing.T) {
		f := newFilesModel(t, false)
		putFile(t, f.root, "internal/a.txt", []byte("a\n"))
		m := moveTo(t, refresh(f.m), "internal/")
		m = key(m, enter())
		m = moveTo(t, m, "order/")
		m = key(m, enter())
		_, plain := listRows(m)
		cases := []struct{ label, want string }{
			{"order/", "│ ├ ▾"},
			{"order.go", "│ │ └ "},
			{"a.txt", "│ └ "},
		}
		for _, c := range cases {
			got := treeConnector(plain[mustRow(t, m, c.label)])
			if !strings.HasPrefix(got, c.want) {
				t.Fatalf("%s 应以 %q 开头：%q", c.label, c.want, got)
			}
		}
	})
	t.Run("上一层是最后一项时接两个空格", func(t *testing.T) {
		m := openOrderGo(t)
		_, plain := listRows(m)
		got := treeConnector(plain[mustRow(t, m, "order.go")])
		if !strings.HasPrefix(got, "│   └ ") {
			t.Fatalf("order.go 应以 %q 开头：%q", "│   └ ", got)
		}
	})
}

func TestFileContentLineNumberWidth(t *testing.T) {
	cases := []struct {
		name   string
		lines  int
		prefix string
	}{
		{"9 行是 1 位", 9, " 1  "},
		{"28 行是 2 位", 28, "  1  "},
		{"100 行是 3 位", 100, "   1  "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFilesModel(t, false)
			putFile(t, f.root, "num.txt", numberedLines("L", c.lines))
			_, rows := detailPlain(moveTo(t, refresh(f.m), "num.txt"))
			if want := c.prefix + "L 1"; rows[0] != want {
				t.Fatalf("第 1 行应是 %q：%q", want, rows[0])
			}
		})
	}
	t.Run("折出来的续行行号栏留空且宽度同按位数", func(t *testing.T) {
		f := newFilesModel(t, false)
		body := string(numberedLines("L", 28))
		putFile(t, f.root, "wrap.txt", []byte(strings.Repeat("x", 300)+"\n"+body))
		_, rows := detailPlain(moveTo(t, refresh(f.m), "wrap.txt"))
		if !strings.HasPrefix(rows[0], "  1  xxx") {
			t.Fatalf("长行首行应是 2 位行号栏：%q", rows[0])
		}
		if !strings.HasPrefix(rows[1], "     x") {
			t.Fatalf("续行应是 5 列空白后接内容：%q", rows[1])
		}
	})
}

func TestFileContentEmptyFile(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "empty.txt", []byte{})
	hdr, rows := detailPlain(moveTo(t, refresh(f.m), "empty.txt"))
	if !strings.Contains(hdr, "empty.txt") {
		t.Fatalf("标题栏应有文件名：%q", hdr)
	}
	if !allBlank(rows) {
		t.Fatalf("空文件内容区不应有行号行：\n%s", strings.Join(rows, "\n"))
	}
}

func TestFileContentRefreshWidensLineNumbers(t *testing.T) {
	f := newFilesModel(t, false)
	putFile(t, f.root, "grow.txt", numberedLines("L", 9))
	m := moveTo(t, refresh(f.m), "grow.txt")
	if _, rows := detailPlain(m); rows[0] != " 1  L 1" {
		t.Fatalf("9 行时第 1 行应是 1 位行号栏：%q", rows[0])
	}
	putFile(t, f.root, "grow.txt", numberedLines("L", 10))
	_, rows := detailPlain(refresh(m))
	if want := "  1  L 1"; rows[0] != want {
		t.Fatalf("追加到 10 行后第 1 行应是 %q：%q", want, rows[0])
	}
	if want := " 10  L 10"; rows[9] != want {
		t.Fatalf("第 10 行应是 %q：%q", want, rows[9])
	}
}

func TestFileContentMemoryPerLine(t *testing.T) {
	const lines = 500000
	const maxBytesPerLine = 110
	const maxTotalBytesPerLine = 220
	f := newFilesModel(t, false)
	putFile(t, f.root, "short.txt", []byte(strings.Repeat("x\n", lines)))
	m := refresh(f.m)
	m, cmd := moveToLazy(t, m, "short.txt")

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	msgs := collect(cmd)
	runtime.GC()
	runtime.ReadMemStats(&after)
	delta := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	runtime.KeepAlive(msgs)

	m = feed(m, msgs)
	_ = m.View()
	msgs = nil
	runtime.GC()
	var total runtime.MemStats
	runtime.ReadMemStats(&total)
	totalDelta := int64(total.HeapAlloc) - int64(before.HeapAlloc)
	runtime.KeepAlive(m)

	if n := len(m.visibleDetail()); n != lines {
		t.Fatalf("应显示 %d 行，实际 %d", lines, n)
	}
	m.detailOff = lines
	m.clampOffset()
	_, rows := detailPlain(m)
	last := ""
	for _, r := range rows {
		if r != "" {
			last = r
		}
	}
	if want := fmt.Sprintf("%d  x", lines); !strings.Contains(last, want) {
		t.Fatalf("最后一行应含 %q：%q", want, last)
	}

	if per := float64(delta) / lines; per > maxBytesPerLine {
		t.Errorf("构建详情后每行占内存 %.1f 字节，应不超过 %d", per, maxBytesPerLine)
	}
	if per := float64(totalDelta) / lines; per > maxTotalBytesPerLine {
		t.Errorf("进模型并渲染后每行总占内存 %.1f 字节，应不超过 %d", per, maxTotalBytesPerLine)
	}
}

func newFlatModel(t *testing.T, files map[string]string) filesFixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	isolateConfig(t)
	t.Setenv("SSH_TTY", "test")
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	for rel, s := range files {
		putFile(t, dir, rel, []byte(s))
	}
	m := New(dir, Options{})
	m.w, m.h = 120, 30
	m = drain(m, m.Init())
	m = key(m, runes("3"))
	return filesFixture{m: m, root: dir}
}

func TestBrowseStartupSelection(t *testing.T) {
	t.Run("根目录只有文件时光标在第一行并显示内容", func(t *testing.T) {
		m := newFlatModel(t, map[string]string{"README.md": "# title\nsecond\n", "main.go": "package main\n"}).m
		if m.cursor[tabFiles] != 0 {
			t.Fatalf("光标应在第一行：%d", m.cursor[tabFiles])
		}
		if got := cursorRow(m); !strings.HasSuffix(got, "README.md") {
			t.Fatalf("光标应在第一个文件 README.md 上：%q", got)
		}
		hdr, rows := detailPlain(m)
		if !strings.Contains(hdr, "README.md") || strings.Contains(hdr, "选中文件查看内容") {
			t.Fatalf("标题栏应是文件名：%q", hdr)
		}
		if !strings.HasPrefix(strings.TrimSpace(rows[0]), "1") || !strings.Contains(rows[0], "# title") ||
			!strings.HasPrefix(strings.TrimSpace(rows[1]), "2") || !strings.Contains(rows[1], "second") {
			t.Fatalf("内容区应有带行号的文件内容：\n%s", strings.Join(rows, "\n"))
		}
	})
	t.Run("根目录有子目录时光标在目录上，右侧提示选中文件", func(t *testing.T) {
		m := newFlatModel(t, map[string]string{"pkg/a.go": "package pkg\n", "README.md": "x\n"}).m
		if got := cursorRow(m); !strings.HasSuffix(got, "pkg/") {
			t.Fatalf("光标应在 pkg/ 上：%q", got)
		}
		hdr, rows := detailPlain(m)
		if !strings.Contains(hdr, "选中文件查看内容") || !allBlank(rows) {
			t.Fatalf("光标在目录上时右侧应提示选中文件查看内容：%q\n%s", hdr, strings.Join(rows, "\n"))
		}
	})
}

func TestBrowseStaleExpandResultDropped(t *testing.T) {
	f := newFilesModel(t, false)
	m := moveTo(t, f.m, "internal/")
	nm, c := m.Update(enter())
	m = nm.(Model)
	staleExpand := collect(c)
	if countDirLists(staleExpand) == 0 {
		t.Fatal("测试前提：展开目录应发出目录读取")
	}

	putFile(t, f.root, "internal/fresh.go", []byte("package internal\n"))
	nm, c = m.Update(tickMsg{})
	m = feed(nm.(Model), collect(c))
	if rowIdx(m, "fresh.go") < 0 {
		t.Fatalf("测试前提：刷新结果应显示新增文件：\n%s", plainJoined(m))
	}

	m = feed(m, staleExpand)
	if rowIdx(m, "fresh.go") < 0 {
		t.Fatalf("旧的展开结果不应覆盖刷新结果，fresh.go 应仍可见：\n%s", plainJoined(m))
	}
	if rowIdx(m, "order/") < 0 {
		t.Fatalf("展开的目录应仍显示子项：\n%s", plainJoined(m))
	}
}

func TestBrowseOtherTabTickDoesNotStallFilesRefresh(t *testing.T) {
	cases := []struct {
		name string
		key  string
	}{
		{"变更页的定时刷新", "2"},
		{"图谱页的定时刷新", "1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFilesModel(t, false)
			m := key(f.m, runes(c.key))
			m = refresh(refresh(m))
			m = key(m, runes("3"))
			if m.tab != tabFiles {
				t.Fatalf("应切回文件页：%d", m.tab)
			}
			putFile(t, f.root, "later.txt", []byte("x"))
			m = refresh(m)
			if rowIdx(m, "later.txt") < 0 {
				t.Fatalf("切回文件页后刷新应能继续，later.txt 应出现：\n%s", plainJoined(m))
			}
		})
	}
}

func TestBrowseDeletedFileAfterCursorMovedToDir(t *testing.T) {
	m := openOrderGo(t)
	root := m.repo.Root
	if hdr, _ := detailPlain(m); !strings.Contains(hdr, "order.go") {
		t.Fatalf("测试前提：右侧应显示 order.go：%q", hdr)
	}
	if err := os.Remove(filepath.Join(root, "internal", "order", "order.go")); err != nil {
		t.Fatal(err)
	}
	dirMsg := dirRefreshCmd(m.repo, m.fileReqs())()
	nm, c := m.Update(dirMsg)
	m = drain(nm.(Model), c)
	if got := cursorRow(m); !strings.Contains(got, "order/") {
		t.Fatalf("测试前提：目录读取后光标应移到 order/ 上：%q\n%s", got, plainJoined(m))
	}

	m = refresh(m)
	hdr, rows := detailPlain(m)
	if !strings.Contains(hdr, "order.go") {
		t.Fatalf("标题栏应仍是原文件名：%q", hdr)
	}
	if rows[0] != "" || rows[1] != "   文件已不存在" {
		t.Fatalf("定时刷新后右侧应显示「文件已不存在」，而不是旧内容：\n%s", strings.Join(rows, "\n"))
	}
}

func TestBrowsePinnedFileFollowsOwnPath(t *testing.T) {
	m := newFlatModel(t, map[string]string{"a.txt": "AAA\n", "b.txt": "OLD\n", "c.txt": "CCC\n"}).m
	root := m.repo.Root
	m = moveTo(t, m, "b.txt")
	if hdr, rows := detailPlain(m); !strings.Contains(hdr, "b.txt") || !strings.Contains(rows[0], "OLD") {
		t.Fatalf("测试前提：右侧应显示 b.txt：%q %q", hdr, rows[0])
	}
	if err := os.Remove(filepath.Join(root, "b.txt")); err != nil {
		t.Fatal(err)
	}
	m = refresh(m)
	if got := cursorRow(m); !strings.HasSuffix(got, "a.txt") {
		t.Fatalf("测试前提：b.txt 被删后光标应被动落到 a.txt：%q", got)
	}

	putFile(t, root, "b.txt", []byte("NEW\n"))
	m = refresh(refresh(m))
	hdr, rows := detailPlain(m)
	if !strings.Contains(hdr, "b.txt") || !strings.Contains(rows[0], "NEW") {
		t.Fatalf("b.txt 重建后右侧应按自身路径刷新为新内容：%q\n%s", hdr, strings.Join(rows, "\n"))
	}

	m = moveTo(t, m, "c.txt")
	hdr, rows = detailPlain(m)
	if !strings.Contains(hdr, "c.txt") || !strings.Contains(rows[0], "CCC") {
		t.Fatalf("用户主动移到 c.txt 后右侧应切到 c.txt：%q\n%s", hdr, strings.Join(rows, "\n"))
	}
}

func TestBrowseSwitchRepoWhileFirstReadPending(t *testing.T) {
	for _, lateArrival := range []bool{false, true} {
		name := "旧仓库的首轮读取始终没回来"
		if lateArrival {
			name = "旧仓库的首轮读取在换仓库之后才回来"
		}
		t.Run(name, func(t *testing.T) {
			f := newFlatModel(t, map[string]string{"old.txt": "x\n"})
			m := New(f.root, Options{})
			m.w, m.h = 120, 30
			oldPending := collect(m.Init())
			nm, kc := m.Update(runes("3"))
			m = nm.(Model)
			oldPending = append(oldPending, collect(kc)...)
			if countDirLists(oldPending) == 0 {
				t.Fatal("测试前提：按 3 进文件页应发出目录读取")
			}

			other := t.TempDir()
			if out, err := exec.Command("git", "-C", other, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			putFile(t, other, "newrepo.txt", []byte("y\n"))
			m.repos = []repoEntry{{path: f.root, rel: "a"}, {path: other, rel: "b"}}
			cmd := m.switchRepo(1)
			if cmd == nil {
				t.Fatal("切换仓库应返回加载命令")
			}
			newPending := collect(cmd)
			if lateArrival {
				m = feed(m, oldPending)
			}
			m = feed(m, newPending)

			nm, tc := m.Update(tickMsg{})
			m = nm.(Model)
			msgs := collect(tc)
			if countDirLists(msgs) == 0 {
				t.Fatal("换仓库后定时刷新应能发出目录读取")
			}
			m = feed(m, msgs)
			if rowIdx(m, "newrepo.txt") < 0 || rowIdx(m, "old.txt") >= 0 {
				t.Fatalf("树应显示新仓库的内容：\n%s", plainJoined(m))
			}
		})
	}
}

func TestFilesLayoutWideVsStack(t *testing.T) {
	// 屏幕行里同时有树行和内容行 = 左右并排
	sideBySide := func(m Model) (both bool, sepOK bool) {
		for _, l := range strings.Split(ansi.Strip(m.View()), "\n") {
			if strings.Contains(l, "▾ order/") && strings.Contains(l, "package order") {
				return true, strings.Contains(l, "│")
			}
		}
		return false, false
	}
	// 同一屏里，树行和内容行各自所在的行号
	rowOf := func(m Model, sub string) int {
		for i, l := range strings.Split(ansi.Strip(m.View()), "\n") {
			if strings.Contains(l, sub) {
				return i
			}
		}
		return -1
	}

	t.Run("120 列左右并排", func(t *testing.T) {
		m := openOrderGo(t)
		m.w, m.h = 120, 30
		if !m.isWide() {
			t.Fatal("120 列应是左右布局")
		}
		both, sepOK := sideBySide(m)
		if !both {
			t.Fatalf("同一屏幕行里应同时有树和内容：\n%s", ansi.Strip(m.View()))
		}
		if !sepOK {
			t.Fatal("树和内容之间应有竖分隔线")
		}
		g := m.geom()
		if g.detailX <= g.listX || g.detailW <= 0 {
			t.Fatalf("内容区应在树的右边：%+v", g)
		}
	})

	t.Run("80 列上下排列", func(t *testing.T) {
		m := openOrderGo(t)
		m.w, m.h = 80, 30
		if m.isWide() {
			t.Fatal("80 列应是上下布局")
		}
		if both, _ := sideBySide(m); both {
			t.Fatalf("上下布局下同一屏幕行不应同时有树和内容：\n%s", ansi.Strip(m.View()))
		}
		tree, content := rowOf(m, "internal/"), rowOf(m, "package order")
		if tree < 0 || content < 0 || tree >= content {
			t.Fatalf("树应在上、内容在下：树行 %d，内容行 %d\n%s", tree, content, ansi.Strip(m.View()))
		}
		g := m.geom()
		if g.detailHdrY <= g.listY || content <= g.detailHdrY {
			t.Fatalf("详情标题栏应在树之下、内容之上：%+v hdr %d content %d", g, g.detailHdrY, content)
		}
	})
}

func TestFilesWrapSettingSharedWithChangesTab(t *testing.T) {
	longOf := func(m Model) (string, bool) {
		for _, l := range strings.Split(ansi.Strip(m.View()), "\n") {
			if strings.Contains(l, "xxxxxxxx") {
				return strings.TrimRight(l, " "), true
			}
		}
		return "", false
	}
	xRows := func(m Model) int {
		n := 0
		for _, l := range strings.Split(ansi.Strip(m.View()), "\n") {
			if strings.Contains(l, "xxxxxxxx") {
				n++
			}
		}
		return n
	}

	m := openOrderGo(t)
	if !m.wrap || xRows(m) < 3 {
		t.Fatalf("文件页默认应折行，300 字符的长行占至少 3 个屏幕行，实际 %d", xRows(m))
	}

	m = key(m, runes("w"))
	if m.wrap || xRows(m) != 1 {
		t.Fatalf("按 w 后应截断为 1 行，实际 wrap=%v 行数=%d", m.wrap, xRows(m))
	}
	if l, _ := longOf(m); !strings.HasSuffix(l, "…") {
		t.Fatalf("截断的长行末尾应是 …：%q", l)
	}

	m = key(m, runes("w"))
	if !m.wrap || xRows(m) < 3 {
		t.Fatalf("再按 w 应恢复折行，实际 wrap=%v 行数=%d", m.wrap, xRows(m))
	}

	m = key(m, runes("w"))
	cm := key(m, runes("2"))
	cm = drain(cm, nil)
	if cm.tab != tabChanges {
		t.Fatal("按 2 应切到变更页")
	}
	if cm.wrap {
		t.Fatal("变更页应沿用文件页的截断设置")
	}
	if n := xRows(cm); n != 1 {
		t.Fatalf("变更页 diff 的长行应截断为 1 行显示，实际占 %d 行\n%s", n, ansi.Strip(cm.View()))
	}

	back := key(cm, runes("3"))
	if back.tab != tabFiles || back.wrap {
		t.Fatalf("切回文件页仍应是截断：tab=%v wrap=%v", back.tab, back.wrap)
	}
	if n := xRows(back); n != 1 {
		t.Fatalf("切回文件页长行仍应截断为 1 行，实际 %d", n)
	}
}

const highlightViewSource = `package order

// Total 汇总订单金额
type Order struct {
	Name string
}

func Total(n int) string {
	return "total" + fmt.Sprint(50)
}
`

var syntaxRoles = []synRole{synKeyword, synString, synComment, synNumber, synType, synFunc}

// stepHeld 执行 cmd 并把结果送回 Update，但拦住 highlightMsg 不送。
func stepHeld(m Model, cmd tea.Cmd) (Model, []tea.Msg) {
	var held []tea.Msg
	queue := []tea.Cmd{cmd}
	for i := 0; i < 50 && len(queue) > 0; i++ {
		var next []tea.Cmd
		for _, q := range queue {
			for _, msg := range collect(q) {
				if _, ok := msg.(highlightMsg); ok {
					held = append(held, msg)
					continue
				}
				nm, c := m.Update(msg)
				m = nm.(Model)
				next = append(next, c)
			}
		}
		queue = next
	}
	return m, held
}

func openHeld(t *testing.T, m Model, label string) (Model, []tea.Msg) {
	t.Helper()
	m, cmd := moveToLazy(t, refresh(m), label)
	return stepHeld(m, cmd)
}

func openRootFileHeld(t *testing.T, name string, data []byte, setup func(Model) Model) (Model, []tea.Msg, filesFixture) {
	t.Helper()
	f := newFilesModel(t, false)
	putFile(t, f.root, name, data)
	m := f.m
	if setup != nil {
		m = setup(m)
	}
	m, held := openHeld(t, m, name)
	return m, held, f
}

func mustHeld(t *testing.T, held []tea.Msg) {
	t.Helper()
	if len(held) == 0 {
		t.Fatal("打开文件后应产生 highlightMsg")
	}
}

func rowWith(t *testing.T, rows []string, sub string) string {
	t.Helper()
	for _, r := range rows {
		if strings.Contains(ansi.Strip(r), sub) {
			return r
		}
	}
	t.Fatalf("内容区没有包含 %q 的行", sub)
	return ""
}

func hasRoleColor(t *testing.T, m Model, rowSub, sub string, role synRole) bool {
	t.Helper()
	_, raws := detailRaw(m)
	return hasParams(styleAt(t, rowWith(t, raws, rowSub), sub), colorParams(synColor(role)))
}

func anySyntaxColor(t *testing.T, m Model) bool {
	t.Helper()
	probes := []struct {
		row, sub string
		role     synRole
	}{
		{"func Total", "func", synKeyword},
		{`return "total"`, `"total"`, synString},
		{"// Total", "// Total", synComment},
		{`return "total"`, "50", synNumber},
		{"func Total", "string", synType},
		{"func Total", "Total", synFunc},
	}
	for _, p := range probes {
		if hasRoleColor(t, m, p.row, p.sub, p.role) {
			return true
		}
	}
	return false
}

func TestHighlightColorsByRole(t *testing.T) {
	for _, dark := range []bool{true, false} {
		name := "浅色"
		if dark {
			name = "深色"
		}
		t.Run(name, func(t *testing.T) {
			trueColor(t)
			lipgloss.SetHasDarkBackground(dark)
			m, held, _ := openRootFileHeld(t, "order.go", []byte(highlightViewSource), nil)
			mustHeld(t, held)
			m = feed(m, held)
			cases := []struct {
				name, row, sub string
				role           synRole
			}{
				{"关键字", "func Total", "func", synKeyword},
				{"字符串", `return "total"`, `"total"`, synString},
				{"注释", "// Total", "// Total", synComment},
				{"数字", `return "total"`, "50", synNumber},
				{"类型", "func Total", "string", synType},
				{"函数名", "func Total", "Total", synFunc},
				{"正文", `return "total"`, "fmt", synPlain},
			}
			_, raws := detailRaw(m)
			for _, c := range cases {
				got := styleAt(t, rowWith(t, raws, c.row), c.sub)
				if !hasParams(got, colorParams(synColor(c.role))) {
					t.Errorf("%s：%q 应是 %v 的颜色，实际样式 %q", c.name, c.sub, c.role, got)
				}
				for _, g := range strings.Split(got, ",") {
					if g == "1" || g == "3" || g == "4" || strings.HasPrefix(g, "48") {
						t.Errorf("%s：只能换文字颜色，却带了 %q（%q）", c.name, g, got)
					}
				}
			}
		})
	}
}

func TestHighlightPlainFirstThenColored(t *testing.T) {
	trueColor(t)
	m, held, _ := openRootFileHeld(t, "order.go", []byte(highlightViewSource), nil)
	mustHeld(t, held)
	hdrBefore, rowsBefore := detailPlain(m)
	if !strings.Contains(strings.Join(rowsBefore, "\n"), `return "total" + fmt.Sprint(50)`) {
		t.Fatalf("上色前应已显示全部文字：\n%s", strings.Join(rowsBefore, "\n"))
	}
	if anySyntaxColor(t, m) {
		t.Fatal("highlightMsg 送回前不应有语法色")
	}
	m = feed(m, held)
	if !anySyntaxColor(t, m) {
		t.Fatal("highlightMsg 送回后应有语法色")
	}
	hdrAfter, rowsAfter := detailPlain(m)
	if hdrBefore != hdrAfter || strings.Join(rowsBefore, "\n") != strings.Join(rowsAfter, "\n") {
		t.Fatalf("上色不应改变文字，也不应出现提示：\n%s\n--\n%s", hdrBefore+"\n"+strings.Join(rowsBefore, "\n"), hdrAfter+"\n"+strings.Join(rowsAfter, "\n"))
	}
}

func TestHighlightKeepsScrollSelectionAndWrap(t *testing.T) {
	trueColor(t)
	var src strings.Builder
	src.WriteString("package order\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&src, "var v%d = %d\n", i, i)
	}
	m, held, _ := openRootFileHeld(t, "order.go", []byte(src.String()), nil)
	mustHeld(t, held)
	m.detailOff = 49
	cursor, wrap := m.cursor[tabFiles], m.wrap
	m = feed(m, held)
	if m.detailOff != 49 || m.cursor[tabFiles] != cursor || m.wrap != wrap {
		t.Fatalf("上色后滚动位置、选中行、自动换行应不变：off=%d cursor=%d wrap=%v", m.detailOff, m.cursor[tabFiles], m.wrap)
	}
	_, rows := detailRaw(m)
	if !hasParams(styleAt(t, rowWith(t, rows, "v49"), "var"), colorParams(synColor(synKeyword))) {
		t.Fatal("滚到中间的位置上色后也应有语法色")
	}
}

func TestHighlightDoesNotChangeLayout(t *testing.T) {
	trueColor(t)
	long := "\tx := \"a\x01b\" // " + strings.Repeat("长x", 150)
	src := "package order\nfunc A() {\n" + long + "\n}\n"
	cases := []struct {
		name  string
		setup func(Model) Model
	}{
		{"自动换行", func(m Model) Model { m.w = 70; return m }},
		{"关闭自动换行", func(m Model) Model { m.w = 70; return key(m, runes("w")) }},
		{"宽窗口", func(m Model) Model { return m }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, held, _ := openRootFileHeld(t, "order.go", []byte(src), c.setup)
			mustHeld(t, held)
			hdrBefore, before := detailPlain(m)
			joined := strings.Join(before, "\n")
			if !strings.Contains(joined, "�") || !strings.Contains(joined, "    x :=") {
				t.Fatalf("前提：控制字符应显示为 �、制表符应是 4 个空格：\n%s", joined)
			}
			m = feed(m, held)
			hdrAfter, after := detailPlain(m)
			if hdrBefore != hdrAfter || len(before) != len(after) {
				t.Fatalf("标题栏或行数变了：%q -> %q，%d -> %d", hdrBefore, hdrAfter, len(before), len(after))
			}
			for i := range before {
				if before[i] != after[i] {
					t.Fatalf("第 %d 行上色前后不同：\n%q\n%q", i, before[i], after[i])
				}
			}
		})
	}
}

func TestHighlightUnknownFormatStaysPlain(t *testing.T) {
	trueColor(t)
	for _, name := range []string{"LICENSE", "data.unknownext"} {
		t.Run(name, func(t *testing.T) {
			m, held, _ := openRootFileHeld(t, name, []byte("func \"a\" 50 // x\n"), nil)
			_, before := detailPlain(m)
			m = feed(m, held)
			_, after := detailPlain(m)
			if strings.Join(before, "\n") != strings.Join(after, "\n") {
				t.Fatal("认不出格式的文件上色前后画面应相同")
			}
			_, raws := detailRaw(m)
			row := rowWith(t, raws, "func")
			for _, sub := range []string{"func", `"a"`, "50", "// x"} {
				got := styleAt(t, row, sub)
				for _, r := range syntaxRoles {
					if hasParams(got, colorParams(synColor(r))) {
						t.Fatalf("%q 不应有语法色 %v：%q", sub, r, got)
					}
				}
			}
		})
	}
}

func TestHighlightStaleResultDropped(t *testing.T) {
	trueColor(t)
	var big strings.Builder
	for big.Len() < 1000*1024 {
		fmt.Fprintf(&big, "var v%d = %d\n", big.Len(), big.Len())
	}
	f := newFilesModel(t, false)
	putFile(t, f.root, "a_big.go", []byte(big.String()))
	putFile(t, f.root, "b_small.txt", []byte("func plain 50\n"))
	m, cmd := moveToLazy(t, refresh(f.m), "a_big.go")
	m, heldBig := stepHeld(m, cmd)
	mustHeld(t, heldBig)
	nm, cmd := m.Update(runes("j"))
	m, _ = stepHeld(nm.(Model), cmd)
	if hdr, _ := detailPlain(m); !strings.Contains(hdr, "b_small.txt") {
		t.Fatalf("前提：应已切到另一个文件：%q", hdr)
	}
	before := m.View()
	m = feed(m, heldBig)
	if after := m.View(); after != before {
		t.Fatal("旧文件的高亮结果不应影响新文件的画面")
	}
}

func TestHighlightRefreshSameContentKeepsColor(t *testing.T) {
	trueColor(t)
	m, held, _ := openRootFileHeld(t, "order.go", []byte(highlightViewSource), nil)
	mustHeld(t, held)
	m = feed(m, held)
	nm, cmd := m.Update(tickMsg{})
	m, _ = stepHeld(nm.(Model), cmd)
	if !anySyntaxColor(t, m) {
		t.Fatal("内容没变的自动刷新读回后，在高亮结果回来之前也不应闪回纯文本")
	}
}

func TestHighlightNotAppliedToNonTextStates(t *testing.T) {
	trueColor(t)
	t.Run("二进制", func(t *testing.T) {
		m, held, _ := openRootFileHeld(t, "blob.go", make([]byte, 248*1024), nil)
		m = feed(m, held)
		_, rows := detailPlain(m)
		if rows[1] != "   二进制文件，不显示内容 · 248 KB" {
			t.Fatalf("二进制提示不变：%q", rows[1])
		}
	})
	t.Run("空文件", func(t *testing.T) {
		m, held, _ := openRootFileHeld(t, "empty.go", []byte{}, nil)
		m = feed(m, held)
		if _, rows := detailPlain(m); !allBlank(rows) {
			t.Fatalf("空文件内容区应为空：\n%s", strings.Join(rows, "\n"))
		}
	})
	t.Run("已不存在", func(t *testing.T) {
		m, held, f := openRootFileHeld(t, "gone.go", []byte(highlightViewSource), nil)
		m = feed(m, held)
		if err := os.Remove(filepath.Join(f.root, "gone.go")); err != nil {
			t.Fatal(err)
		}
		m = refresh(m)
		if _, rows := detailPlain(m); rows[1] != "   文件已不存在" {
			t.Fatalf("已不存在提示不变：%q", rows[1])
		}
	})
	t.Run("读不出来", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("root 或 Windows 下 chmod 000 不影响读取")
		}
		m, held, f := openRootFileHeld(t, "noperm.go", []byte(highlightViewSource), func(m Model) Model { return m })
		m = feed(m, held)
		p := filepath.Join(f.root, "noperm.go")
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		m = refresh(m)
		if _, rows := detailPlain(m); rows[1] != "   ✗ 无法读取：permission denied" {
			t.Fatalf("读取失败提示不变：%q", rows[1])
		}
	})
}

func TestDiffRenderingHasNoSyntaxColor(t *testing.T) {
	trueColor(t)
	m := selModel(t)
	m.detail.lines = []dline{
		{kind: dCtx, old: 1, new: 1, text: `func main() { x := "a" + 50 }`},
		{kind: dCtx, old: 2, new: 2, text: "var s string"},
	}
	_, raws := detailRaw(m)
	row := rowWith(t, raws, "func main")
	for _, sub := range []string{"func", `"a"`, "50"} {
		got := styleAt(t, row, sub)
		for _, r := range []synRole{synKeyword, synString, synNumber, synFunc} {
			if hasParams(got, colorParams(synColor(r))) {
				t.Fatalf("diff 里的 %q 不应有语法色 %v：%q", sub, r, got)
			}
		}
	}
	if got := styleAt(t, rowWith(t, raws, "var s string"), "string"); hasParams(got, colorParams(synColor(synType))) {
		t.Fatalf("diff 里的类型名不应有语法色：%q", got)
	}
}

func TestHighlightInvalidUTF8KeepsLayout(t *testing.T) {
	trueColor(t)
	src := "int main() {\n\t/* \xb0\xa1\xb0\xa2 " + strings.Repeat("长x", 150) + " */\n\treturn 0;\n}\n"
	cases := []struct {
		name  string
		setup func(Model) Model
	}{
		{"自动换行窄窗口", func(m Model) Model { m.w = 70; return m }},
		{"关闭自动换行", func(m Model) Model { m.w = 70; return key(m, runes("w")) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, held, _ := openRootFileHeld(t, "gbk.c", []byte(src), c.setup)
			hdrBefore, before := detailPlain(m)
			m = feed(m, held)
			hdrAfter, after := detailPlain(m)
			if hdrBefore != hdrAfter || len(before) != len(after) {
				t.Fatalf("标题栏或行数变了：%q -> %q，%d -> %d", hdrBefore, hdrAfter, len(before), len(after))
			}
			for i := range before {
				if before[i] != after[i] {
					t.Fatalf("第 %d 行上色前后不同：\n%q\n%q", i, before[i], after[i])
				}
			}
		})
	}
}

func TestHighlightOnlyForegroundColor(t *testing.T) {
	for _, dark := range []bool{true, false} {
		name := "浅色"
		if dark {
			name = "深色"
		}
		t.Run(name, func(t *testing.T) {
			trueColor(t)
			lipgloss.SetHasDarkBackground(dark)
			m, held, _ := openRootFileHeld(t, "order.go", []byte(highlightViewSource), nil)
			mustHeld(t, held)
			m = feed(m, held)
			_, raws := detailRaw(m)
			colored := 0
			for _, raw := range raws {
				for _, cell := range perChar(raw) {
					params := strings.SplitN(cell, "=", 2)[1]
					isSyntax := false
					for _, r := range append([]synRole{synPlain}, syntaxRoles...) {
						if hasParams(params, colorParams(synColor(r))) {
							isSyntax = true
						}
					}
					for _, g := range strings.Split(params, ",") {
						if g == "1" || g == "3" || strings.HasPrefix(g, "48") {
							t.Fatalf("画面里不应有粗体、斜体或底色：%q（%q）", cell, params)
						}
					}
					if isSyntax {
						colored++
					}
				}
			}
			if colored == 0 {
				t.Fatal("前提：画面里应有语法色的字符")
			}
		})
	}
}

// pendingHighlight 把 cmd 产生的消息送回 Update，返回 detailMsg 处理后发起的高亮命令（不执行）。
func pendingHighlight(m Model, cmd tea.Cmd) (Model, []tea.Cmd) {
	var pending []tea.Cmd
	for _, msg := range collect(cmd) {
		nm, c := m.Update(msg)
		m = nm.(Model)
		if _, ok := msg.(detailMsg); ok && c != nil {
			pending = append(pending, c)
		}
	}
	return m, pending
}

func runHighlight(t *testing.T, cmds []tea.Cmd) highlightMsg {
	t.Helper()
	for _, msg := range collect(tea.Batch(cmds...)) {
		if h, ok := msg.(highlightMsg); ok {
			return h
		}
	}
	t.Fatal("运行高亮命令应产出 highlightMsg")
	return highlightMsg{}
}

func TestHighlightSupersededTaskSkipsWork(t *testing.T) {
	t.Run("切到另一个文件", func(t *testing.T) {
		f := newFilesModel(t, false)
		putFile(t, f.root, "a.go", []byte(highlightViewSource))
		putFile(t, f.root, "b.go", []byte(highlightViewSource))
		m, cmd := moveToLazy(t, refresh(f.m), "a.go")
		m, pendA := pendingHighlight(m, cmd)
		if len(pendA) == 0 {
			t.Fatal("打开 a.go 应发起高亮命令")
		}
		nm, cmd := m.Update(runes("j"))
		_, pendB := pendingHighlight(nm.(Model), cmd)
		if len(pendB) == 0 {
			t.Fatal("切到 b.go 应发起高亮命令")
		}
		if got := runHighlight(t, pendA); got.lines != nil {
			t.Fatal("已被 b.go 取代的 a.go 高亮任务应提前放弃，lines 应为 nil")
		}
		if got := runHighlight(t, pendB); got.lines == nil {
			t.Fatal("b.go 的高亮任务应正常产出片段")
		}
	})
	t.Run("同一文件内容变了", func(t *testing.T) {
		f := newFilesModel(t, false)
		putFile(t, f.root, "a.go", []byte(highlightViewSource))
		m, cmd := moveToLazy(t, refresh(f.m), "a.go")
		m, pendOld := pendingHighlight(m, cmd)
		if len(pendOld) == 0 {
			t.Fatal("打开 a.go 应发起高亮命令")
		}
		putFile(t, f.root, "a.go", []byte(highlightViewSource+"var z = 1\n"))
		nm, cmd := m.Update(tickMsg{})
		_, pendNew := pendingHighlight(nm.(Model), cmd)
		if len(pendNew) == 0 {
			t.Fatal("内容变了的刷新应发起新的高亮命令")
		}
		if got := runHighlight(t, pendOld); got.lines != nil {
			t.Fatal("被新内容取代的旧高亮任务应提前放弃，lines 应为 nil")
		}
		if got := runHighlight(t, pendNew); got.lines == nil {
			t.Fatal("新内容的高亮任务应正常产出片段")
		}
	})
}

// truncatedBigGo 是超过 1 MiB 的 .go 文件，1 MiB 处的截断点落在汉字中间。
func truncatedBigGo() []byte {
	const limit = 1 << 20
	var b strings.Builder
	for i := 0; b.Len() < limit-100; i++ {
		fmt.Fprintf(&b, "var v%d = %d\n", i, i)
	}
	b.WriteString("// " + strings.Repeat("x", limit-2-b.Len()-3))
	b.WriteString(strings.Repeat("汉", 10))
	return []byte(b.String())
}

func TestHighlightTruncatedMidCharacterStillColored(t *testing.T) {
	trueColor(t)
	data := truncatedBigGo()
	if !utf8.Valid(data) || len(data) <= 1<<20 {
		t.Fatal("前提：文件应是合法 UTF-8 且超过 1 MiB")
	}
	m, held, _ := openRootFileHeld(t, "big.go", data, nil)
	mustHeld(t, held)
	hdrBefore, before := detailPlain(m)
	m = feed(m, held)
	_, raws := detailRaw(m)
	if !hasParams(styleAt(t, rowWith(t, raws, "var v"), "var"), colorParams(synColor(synKeyword))) {
		t.Fatal("截断点切在汉字中间的文件也应有语法色")
	}
	hdrAfter, after := detailPlain(m)
	if hdrBefore != hdrAfter || len(before) != len(after) {
		t.Fatalf("标题栏或行数变了：%q -> %q，%d -> %d", hdrBefore, hdrAfter, len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("第 %d 行上色前后不同：\n%q\n%q", i, before[i], after[i])
		}
	}
}

func TestHighlightTaskAbandonedWhenSwitchingToNonText(t *testing.T) {
	cases := []struct {
		name  string
		label string
		setup func(t *testing.T, f filesFixture)
	}{
		{"目录行", "internal/", func(*testing.T, filesFixture) {}},
		{"二进制文件", "a_blob.bin", func(t *testing.T, f filesFixture) {
			putFile(t, f.root, "a_blob.bin", make([]byte, 248*1024))
		}},
		{"读不出来的文件", "a_noperm.txt", func(t *testing.T, f filesFixture) {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("root 或 Windows 下 chmod 000 不影响读取")
			}
			putFile(t, f.root, "a_noperm.txt", []byte("x\n"))
			p := filepath.Join(f.root, "a_noperm.txt")
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFilesModel(t, false)
			c.setup(t, f)
			putFile(t, f.root, "z_big.go", []byte(highlightViewSource))
			m, cmd := moveToLazy(t, refresh(f.m), "z_big.go")
			m, pendBig := pendingHighlight(m, cmd)
			if len(pendBig) == 0 {
				t.Fatal("打开 z_big.go 应发起高亮命令")
			}
			m, cmd = moveToLazy(t, m, c.label)
			pendingHighlight(m, cmd)
			if got := runHighlight(t, pendBig); got.lines != nil {
				t.Fatal("切到不需要高亮的详情后，旧高亮任务应提前放弃，lines 应为 nil")
			}
		})
	}
}

func TestFilesTabLoadsRootWhenReachedFromGraphStart(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{"启动后直接按 3", []string{"3"}},
		{"先按 2 再按 3", []string{"2", "3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := exec.LookPath("git"); err != nil {
				t.Skip("没有 git")
			}
			isolateConfig(t)
			t.Setenv("SSH_TTY", "test")
			dir := t.TempDir()
			if out, err := exec.Command("git", "-C", dir, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			putFile(t, dir, "readme.txt", []byte("x\n"))
			putFile(t, dir, "docs/a.md", []byte("# a\n"))
			m := New(dir, Options{})
			m.w, m.h = 120, 30
			m = drain(m, m.Init())
			if m.tab != tabGraph {
				t.Fatalf("启动应在图谱页，实际 %d", m.tab)
			}
			for _, k := range tt.keys {
				m = key(m, runes(k))
			}
			if m.tab != tabFiles {
				t.Fatalf("应在文件页，实际 %d", m.tab)
			}
			if rowIdx(m, "readme.txt") < 0 || rowIdx(m, "docs/") < 0 {
				t.Fatalf("文件页应列出仓库根下的 readme.txt 和 docs/：\n%s", plainJoined(m))
			}
		})
	}
}
