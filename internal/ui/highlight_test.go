package ui

import (
	"strings"
	"testing"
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
