package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const highlightGoSource = `package order

// Total 汇总订单金额
type Order struct {
	Name string
}

func Total(n int) string {
	return "total" + fmt.Sprint(50)
}`

func segRole(t *testing.T, lines [][]synSeg, line int, text string) synRole {
	t.Helper()
	for _, s := range lines[line] {
		if strings.TrimSpace(s.text) == text {
			return s.role
		}
	}
	t.Fatalf("第 %d 行没有恰为 %q 的片段：%+v", line, text, lines[line])
	return synPlain
}

func TestHighlightLinesGoRoles(t *testing.T) {
	lines := highlightLines("order.go", highlightGoSource)
	if lines == nil {
		t.Fatal("认得 .go，不应返回 nil")
	}
	cases := []struct {
		name string
		line int
		text string
		want synRole
	}{
		{"func 是关键字", 7, "func", synKeyword},
		{"type 是关键字", 3, "type", synKeyword},
		{"字符串", 8, `"total"`, synString},
		{"注释", 2, "// Total 汇总订单金额", synComment},
		{"数字", 8, "50", synNumber},
		{"内建类型 string", 7, "string", synType},
		{"内建类型 int", 7, "int", synType},
		{"定义处的函数名", 7, "Total", synFunc},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := segRole(t, lines, c.line, c.text); got != c.want {
				t.Fatalf("%q 的角色应为 %v，实际 %v", c.text, c.want, got)
			}
		})
	}
}

func TestHighlightLinesJoinEqualsOriginal(t *testing.T) {
	src := highlightGoSource + "\n\n\t// 带制表符\x01和控制字符\n"
	src = strings.TrimSuffix(src, "\n")
	lines := highlightLines("order.go", src)
	want := strings.Split(src, "\n")
	if len(lines) != len(want) {
		t.Fatalf("行数应为 %d，实际 %d", len(want), len(lines))
	}
	for i, segs := range lines {
		var b strings.Builder
		for _, s := range segs {
			b.WriteString(s.text)
		}
		if b.String() != want[i] {
			t.Fatalf("第 %d 行片段拼起来应等于原文：\n got %q\nwant %q", i, b.String(), want[i])
		}
	}
}

func TestHighlightLinesUnknownFormat(t *testing.T) {
	for _, name := range []string{"LICENSE", "data.unknownext", "noext"} {
		t.Run(name, func(t *testing.T) {
			if got := highlightLines(name, "MIT License\nCopyright 2026\n"); got != nil {
				t.Fatalf("认不出格式应返回 nil：%+v", got)
			}
		})
	}
}

func TestHighlightLinesSupportedFormats(t *testing.T) {
	cases := []struct{ name, src string }{
		{"main.go", "package main\n\nfunc main() {}\n"},
		{"app.js", "const a = 1; // c\n"},
		{"app.ts", "let a: number = 1; // c\n"},
		{"app.py", "def f():\n    return 1  # c\n"},
		{"lib.rs", "fn main() { let x = 1; } // c\n"},
		{"Main.java", "public class Main { int a = 1; } // c\n"},
		{"a.c", "int main(void) { return 0; } /* c */\n"},
		{"a.cpp", "#include <iostream>\nint main() { return 0; } // c\n"},
		{"run.sh", "if [ -f a ]; then echo \"hi\"; fi # c\n"},
		{"a.json", "{\"a\": 1, \"b\": true}\n"},
		{"a.yaml", "# c\nname: test\nn: 1\n"},
		{"a.toml", "# c\n[pkg]\nname = \"x\"\nn = 1\n"},
		{"a.md", "# T\n\nuse `code` here\n\n```go\nfunc a() {}\n```\n"},
		{"a.html", "<!-- c -->\n<html><body class=\"a\">hi</body></html>\n"},
		{"a.css", "/* c */\na { margin: 0; }\n"},
		{"a.sql", "SELECT * FROM t WHERE id = 1; -- c\n"},
		{"Dockerfile", "FROM golang:1.22\nRUN echo hi # c\n"},
		{"Makefile", "# build\nall: main.o\n\t$(CC) -o all main.o\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lines := highlightLines(c.name, c.src)
			if lines == nil {
				t.Fatalf("应认得 %s", c.name)
			}
			for _, segs := range lines {
				for _, s := range segs {
					if s.role != synPlain {
						return
					}
				}
			}
			t.Fatalf("%s 至少应有一个非正文色的片段：%+v", c.name, lines)
		})
	}
}

func TestSynColor(t *testing.T) {
	cases := []struct {
		name        string
		role        synRole
		dark, light string
	}{
		{"关键字", synKeyword, "#e06c75", "#a626a4"},
		{"字符串", synString, "#e5c07b", "#50a14f"},
		{"注释", synComment, "#7f848e", "#696c77"},
		{"数字", synNumber, "#c678dd", "#986801"},
		{"类型", synType, "#56b6c2", "#0184bc"},
		{"函数名", synFunc, "#98c379", "#4078f2"},
		{"正文", synPlain, "#d7dae0", "#383a42"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := synColor(c.role)
			if !strings.EqualFold(got.Dark, c.dark) || !strings.EqualFold(got.Light, c.light) {
				t.Fatalf("深色/浅色应为 %s / %s，实际 %s / %s", c.dark, c.light, got.Dark, got.Light)
			}
		})
	}
}

func TestHighlightLinesInvalidUTF8(t *testing.T) {
	cases := []struct{ name, file, src string }{
		{"GBK 注释", "a.c", "int main() { /* \xb0\xa1\xb0\xa2 */ }\n"},
		{"Latin-1 字符串", "a.sql", "SELECT 'caf\xe9' FROM t;\n"},
		{"多字节字符被截断后还有正常内容", "a.go", "var s = \"\xe4\xb8\"\nvar x = 1\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := highlightLines(c.file, c.src); got != nil {
				t.Fatalf("含非法 UTF-8 应返回 nil：%+v", got)
			}
		})
	}
}

func TestHighlightLinesTruncatedTail(t *testing.T) {
	cases := []struct{ name, tail string }{
		{"汉字缺 1 字节", "汉"[:2]},
		{"汉字只剩首字节", "汉"[:1]},
		{"四字节字符缺 1 字节", "😀"[:3]},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := "package a\n\nfunc f() int { return 1 }\nvar x = 1 // 汉字 " + c.tail
			lines := highlightLines("a.go", src)
			if lines == nil {
				t.Fatal("只有末尾是不完整字符时仍应上色")
			}
			want := strings.Split(src, "\n")
			if len(lines) != len(want) {
				t.Fatalf("行数应为 %d，实际 %d", len(want), len(lines))
			}
			for i, segs := range lines {
				var b strings.Builder
				for _, s := range segs {
					b.WriteString(s.text)
				}
				if b.String() != want[i] {
					t.Fatalf("第 %d 行片段拼起来应等于原文：\n got %q\nwant %q", i, b.String(), want[i])
				}
			}
			if segRole(t, lines, 0, "package") != synKeyword {
				t.Fatal("前面的行应有语法片段")
			}
			last := lines[len(lines)-1]
			if tail := last[len(last)-1]; tail.text != c.tail || tail.role != synPlain {
				t.Fatalf("末尾不完整字节应是最后一个“其余”片段：%+v", tail)
			}
		})
	}
	t.Run("中间夹非法字节仍返回 nil", func(t *testing.T) {
		if got := highlightLines("a.go", "var s = \"\xe6\xb1\"\nvar x = 1 // 汉\xe6"); got != nil {
			t.Fatalf("应返回 nil：%+v", got)
		}
	})
}

func refreshHeld(m Model) (Model, []tea.Msg) {
	nm, cmd := m.Update(tickMsg{})
	return stepHeld(nm.(Model), cmd)
}

func openColoredBigGo(t *testing.T) (Model, filesFixture, []byte) {
	t.Helper()
	trueColor(t)
	data := truncatedBigGo()
	m, held, f := openRootFileHeld(t, "big.go", data, nil)
	mustHeld(t, held)
	m = feed(m, held)
	if !hasRoleColor(t, m, "var v", "var", synKeyword) {
		t.Fatal("前提：打开大文件并等高亮结果后应有语法色")
	}
	return m, f, data
}

func TestHighlightTruncatedFileAppendedKeepsColor(t *testing.T) {
	m, f, data := openColoredBigGo(t)
	oldSize := m.detail.fc.Size
	putFile(t, f.root, "big.go", append(append([]byte{}, data...), "\nvar tail = 1\n"...))
	m, held := refreshHeld(m)
	m = feed(m, held)
	if m.detail.fc == nil || m.detail.fc.Size == oldSize || !m.detail.fc.Truncated {
		t.Fatalf("前提：刷新后应读到更大的、仍被截断的文件：%+v", m.detail.fc)
	}
	if !hasRoleColor(t, m, "var v", "var", synKeyword) {
		t.Fatal("文件被追加写入、前 1 MB 不变，刷新后内容区应仍有语法色")
	}
}

func TestHighlightChangedTextRecolors(t *testing.T) {
	m, f, data := openColoredBigGo(t)
	changed := append([]byte{}, data...)
	copy(changed, "func Zed() {}")
	putFile(t, f.root, "big.go", changed)
	m, held := refreshHeld(m)
	m = feed(m, held)
	if !strings.Contains(paneText(m), "func Zed()") {
		t.Fatalf("前提：刷新后应显示新内容：\n%s", paneText(m))
	}
	if !hasRoleColor(t, m, "func Zed", "func", synKeyword) {
		t.Fatal("文字变了，新内容最终也应有语法色")
	}
}

func jsonOneLine(size int) string {
	var b strings.Builder
	b.WriteString("[")
	for b.Len() < size {
		b.WriteString(`1,"ab",`)
	}
	b.WriteString("0]")
	return b.String()
}

func longLineModel(t *testing.T, size int) Model {
	t.Helper()
	trueColor(t)
	m, held, _ := openRootFileHeld(t, "one.json", []byte(jsonOneLine(size)), nil)
	mustHeld(t, held)
	m = feed(m, held)
	m = key(m, runes("w"))
	if m.wrap {
		t.Fatal("前提：应已关闭自动换行")
	}
	return m
}

func TestHighlightLongLineRenderAllocsDoNotGrowWithLength(t *testing.T) {
	small := longLineModel(t, 1<<10)
	big := longLineModel(t, 900<<10)
	for name, m := range map[string]Model{"1 KB": small, "900 KB": big} {
		_, rows := detailPlain(m)
		if !strings.HasSuffix(rows[0], "…") {
			t.Fatalf("%s 一行：截断处应有省略号：%q", name, rows[0])
		}
		if !hasRoleColor(t, m, `[1,"ab"`, `"ab"`, synString) || !hasRoleColor(t, m, `[1,"ab"`, `1,"ab"`, synNumber) {
			t.Fatalf("%s 一行：可见部分的字符串和数字应有各自的语法色", name)
		}
	}
	allocs := func(m Model) float64 {
		return testing.AllocsPerRun(5, func() { _ = m.View() })
	}
	a, b := allocs(small), allocs(big)
	if b > a*3 {
		t.Fatalf("渲染一屏的分配次数不应随行长增长：1 KB 一行 %.0f 次，900 KB 一行 %.0f 次", a, b)
	}
}

func exactSizeGo(size int) []byte {
	var b strings.Builder
	for i := 0; b.Len() < size-1000; i++ {
		fmt.Fprintf(&b, "var v%d = %d\n", i, i)
	}
	rem := size - b.Len()
	for ; rem >= 160; rem -= 80 {
		b.WriteString("// " + strings.Repeat("x", 76) + "\n")
	}
	b.WriteString("//" + strings.Repeat("x", rem-2))
	return []byte(b.String())
}

func lastNote(m Model) string {
	m.detailOff = 1 << 30
	m.clampOffset()
	_, rows := detailPlain(m)
	return rows[len(rows)-1]
}

func requireKeywordColor(t *testing.T, m Model, msg string) {
	t.Helper()
	if !hasRoleColor(t, m, "var v", "var", synKeyword) {
		t.Fatal(msg)
	}
}

func openColoredGo(t *testing.T, data []byte) (Model, filesFixture) {
	t.Helper()
	trueColor(t)
	m, held, f := openRootFileHeld(t, "big.go", data, nil)
	mustHeld(t, held)
	m = feed(m, held)
	requireKeywordColor(t, m, "前提：打开文件并等高亮结果后应有语法色")
	return m, f
}

func truncNote(size int) string {
	return fmt.Sprintf("   文件有 %.1f MB，只显示了前 1 MB", float64(size)/(1<<20))
}

func TestHighlightTruncatedAppendedUpdatesNoteSize(t *testing.T) {
	m, f, data := openColoredBigGo(t)
	if got := lastNote(m); got != truncNote(len(data)) {
		t.Fatalf("前提：打开时提示应写明实际大小 %q，实际 %q", truncNote(len(data)), got)
	}
	grown := append(append([]byte{}, data...), strings.Repeat("var tail = 1\n", 46000)...)
	putFile(t, f.root, "big.go", grown)
	m, held := refreshHeld(m)
	m = feed(m, held)
	requireKeywordColor(t, m, "追加写入、前 1 MB 不变，语法色应保留")
	want := truncNote(len(grown))
	if want == truncNote(len(data)) {
		t.Fatal("前提：追加后显示的大小应与原来不同")
	}
	if got := lastNote(m); got != want {
		t.Fatalf("提示里的大小应更新为新的实际大小：\n got %q\nwant %q", got, want)
	}
}

func TestHighlightExactlyOneMiBNoNoteThenAppendedShowsNote(t *testing.T) {
	data := exactSizeGo(1 << 20)
	m, f := openColoredGo(t, data)
	if strings.Contains(paneText(m), "只显示了前 1 MB") || strings.Contains(lastNote(m), "只显示了前") {
		t.Fatal("正好 1 MiB 没有被截断，不应有提示行")
	}
	putFile(t, f.root, "big.go", append(append([]byte{}, data...), "\nvar tail = 1\n"...))
	m, held := refreshHeld(m)
	m = feed(m, held)
	requireKeywordColor(t, m, "追加后变成截断，前 1 MB 不变，语法色应保留")
	if got := lastNote(m); !strings.HasSuffix(got, "只显示了前 1 MB") || !strings.Contains(got, "文件有 ") {
		t.Fatalf("变成截断后末尾应出现提示行：%q", got)
	}
}

func TestHighlightTruncatedShrunkToSameTextRemovesNote(t *testing.T) {
	cut := exactSizeGo(1 << 20)
	data := append(append([]byte{}, cut...), "\nvar tail = 1\n"...)
	m, f := openColoredGo(t, data)
	if !strings.HasSuffix(lastNote(m), "只显示了前 1 MB") {
		t.Fatal("前提：打开时应有截断提示")
	}
	before := m.detail.fc.Text
	putFile(t, f.root, "big.go", cut)
	m, held := refreshHeld(m)
	m = feed(m, held)
	if m.detail.fc == nil || m.detail.fc.Truncated {
		t.Fatalf("前提：刷新后应读到未截断的文件：%+v", m.detail.fc)
	}
	if m.detail.fc.Text != before {
		t.Fatal("前提：缩短前后显示的文字应完全相同")
	}
	requireKeywordColor(t, m, "显示的文字没变，语法色应保留")
	if strings.Contains(paneText(m), "只显示了前") || strings.Contains(lastNote(m), "只显示了前") {
		t.Fatal("文件缩短到不再截断，提示行应消失")
	}
}

func noWrapModel(t *testing.T, name, line string) Model {
	t.Helper()
	trueColor(t)
	m, held, _ := openRootFileHeld(t, name, []byte(line+"\n"), nil)
	mustHeld(t, held)
	m = feed(m, held)
	m = key(m, runes("w"))
	if m.wrap {
		t.Fatal("前提：应已关闭自动换行")
	}
	return m
}

func contentCol(t *testing.T, name, probe string) int {
	t.Helper()
	m := noWrapModel(t, name, probe)
	_, rows := detailPlain(m)
	return strings.Index(rowWith(t, rows, probe), probe)
}

func rawRowWith(t *testing.T, m Model, sub string) string {
	t.Helper()
	_, raws := detailRaw(m)
	return ansi.Strip(rowWith(t, raws, sub))
}

func TestEllipsisWhenColoredSegmentEndsAtLastColumn(t *testing.T) {
	col := contentCol(t, "edge.go", "func Foo() {}")
	w := noWrapModel(t, "edge.go", "x").geom().detailW
	line := strings.Repeat(" ", w-col-len("func")) + "func Foo() {}"
	m := noWrapModel(t, "edge.go", line)
	if !hasRoleColor(t, m, "fun", "fun", synKeyword) {
		t.Fatal("「…」前面的 fun 应保留关键字颜色")
	}
	row := rawRowWith(t, m, "fun")
	if ansi.StringWidth(row) != w || !strings.HasSuffix(row, "…") {
		t.Fatalf("上色片段正好在最后一列结束且后面还有内容：应宽 %d 并以 … 结尾：%q", w, row)
	}
}

func TestEllipsisWhenPlainLineTooLong(t *testing.T) {
	col := contentCol(t, "edge.txt", "word")
	w := noWrapModel(t, "edge.txt", "x").geom().detailW
	m := noWrapModel(t, "edge.txt", "word"+strings.Repeat("a", w))
	row := rawRowWith(t, m, "word")
	if ansi.StringWidth(row) != w || !strings.HasSuffix(row, "…") || col < 0 {
		t.Fatalf("纯文本长行应宽 %d 并以 … 结尾：%q", w, row)
	}
}

func TestNoEllipsisWhenLineFitsExactly(t *testing.T) {
	for _, name := range []string{"fit.go", "fit.txt"} {
		col := contentCol(t, name, "func Foo() {}")
		w := noWrapModel(t, name, "x").geom().detailW
		line := "func Foo() {}" + strings.Repeat(" ", w-col-len("func Foo() {}")-1) + "z"
		m := noWrapModel(t, name, line)
		row := rawRowWith(t, m, "fun")
		if ansi.StringWidth(row) != w || !strings.HasSuffix(row, "z") || strings.Contains(row, "…") {
			t.Fatalf("%s：刚好放得下时应以 z 结尾且没有 …：%q", name, row)
		}
	}
}
