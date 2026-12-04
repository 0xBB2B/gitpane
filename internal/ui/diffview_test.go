package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

type styledCell struct {
	r   rune
	sgr string
}

// cellsOf 按显示顺序列出每个字符生效的 SGR 序列（遇到重置序列清空）。
func cellsOf(raw string) []styledCell {
	var cells []styledCell
	cur := ""
	for len(raw) > 0 {
		if loc := sgrRe.FindStringIndex(raw); loc != nil && loc[0] == 0 {
			if raw[:loc[1]] == sgrReset {
				cur = ""
			} else {
				cur += raw[:loc[1]]
			}
			raw = raw[loc[1]:]
			continue
		}
		for i, r := range raw {
			if i == 0 {
				cells = append(cells, styledCell{r, cur})
				raw = raw[len(string(r)):]
				break
			}
		}
	}
	return cells
}

func TestPaintTruncation(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)

	plain := lipgloss.NewStyle()
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))
	green := lipgloss.NewStyle().Foreground(lipgloss.Color("#00ff00"))
	const (
		redSeq   = "38;2;255;0;0"
		greenSeq = "38;2;0;255;0"
		bgSeq    = "48;2;0;0;255"
	)
	blue := lipgloss.Color("#0000ff")

	tests := []struct {
		name     string
		w        int
		bg       lipgloss.TerminalColor
		segs     []seg
		want     string
		ellipsis bool
		fgSeq    string
		notFgSeq string
	}{
		{name: "两列宽字截断点落在中间", w: 4, segs: []seg{sg("中文", plain), sg("x", plain)}, want: "中 …", ellipsis: true},
		{name: "两列宽字在第 w 列跨界并带底色", w: 4, bg: blue, segs: []seg{sg("ab中", red), sg("x", plain)}, want: "ab …", ellipsis: true, fgSeq: redSeq},
		{name: "后一片段内两列宽字跨界", w: 4, segs: []seg{sg("ab", plain), sg("中x", plain)}, want: "ab …", ellipsis: true},
		{name: "片段刚好在第 w 列结束且后面还有字", w: 4, segs: []seg{sg("abcd", plain), sg("x", plain)}, want: "abc…", ellipsis: true},
		{name: "片段分界处截断沿用所在列片段的前景色", w: 4, segs: []seg{sg("ab", red), sg("cd", green), sg("x", plain)}, want: "abc…", ellipsis: true, fgSeq: greenSeq, notFgSeq: redSeq},
		{name: "片段跨过 w", w: 5, segs: []seg{sg("abc", plain), sg("defg", plain)}, want: "abcd…", ellipsis: true},
		{name: "片段跨过 w 沿用该片段前景色", w: 5, segs: []seg{sg("abc", red), sg("defg", green)}, want: "abcd…", ellipsis: true, fgSeq: greenSeq, notFgSeq: redSeq},
		{name: "单个片段超长", w: 3, segs: []seg{sg("abcd", plain)}, want: "ab…", ellipsis: true},
		{name: "后面只剩空片段", w: 4, segs: []seg{sg("abcd", plain), sg("", plain)}, want: "abcd"},
		{name: "后面只剩空格填充片段", w: 4, segs: []seg{sg(" │╲", plain), sg(" ", plain)}, want: " │╲ "},
		{name: "片段刚好在第 w 列结束后面只剩空格填充片段", w: 4, segs: []seg{sg("abcd", plain), sg(" ", plain)}, want: "abcd"},
		{name: "后面只剩空片段和空格填充片段", w: 4, segs: []seg{sg("abcd", plain), sg("", plain), sg(" ", plain)}, want: "abcd"},
		{name: "一行刚好放得下", w: 4, segs: []seg{sg("ab", plain), sg("cd", plain)}, want: "abcd"},
		{name: "放得下时补空格", w: 6, segs: []seg{sg("ab", plain)}, want: "ab    "},
		{name: "第一个片段 w-used-1 为 0", w: 1, segs: []seg{sg("a", plain), sg("x", plain)}, want: "…", ellipsis: true},
		{name: "后续片段 w-used-1 为 0", w: 3, segs: []seg{sg("ab", plain), sg("c", plain), sg("d", plain)}, want: "ab…", ellipsis: true},
		{name: "宽度为 1 的片段逐个累加", w: 3, segs: []seg{sg("a", plain), sg("b", plain), sg("c", plain), sg("d", plain)}, want: "ab…", ellipsis: true},
		{name: "宽度为 1 的片段刚好放满", w: 3, segs: []seg{sg("a", plain), sg("b", plain), sg("c", plain)}, want: "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := paint(tt.w, tt.bg, tt.segs...)
			got := ansi.Strip(raw)
			if got != tt.want {
				t.Fatalf("去掉 ANSI 后 = %q，期望 %q", got, tt.want)
			}
			if w := ansi.StringWidth(got); w != tt.w {
				t.Errorf("显示宽度 = %d，期望 %d", w, tt.w)
			}
			if tt.ellipsis && !strings.HasSuffix(got, "…") {
				t.Errorf("最右一列应为 …：%q", got)
			}
			cells := cellsOf(raw)
			last := cells[len(cells)-1]
			if tt.fgSeq != "" && !strings.Contains(last.sgr, tt.fgSeq) {
				t.Errorf("… 应带前景色 %s，实际样式 %q", tt.fgSeq, last.sgr)
			}
			if tt.notFgSeq != "" && strings.Contains(last.sgr, tt.notFgSeq) {
				t.Errorf("… 不应带前景色 %s，实际样式 %q", tt.notFgSeq, last.sgr)
			}
			if tt.bg != nil {
				for _, c := range cells {
					if !strings.Contains(c.sgr, bgSeq) {
						t.Errorf("字符 %q 缺少底色 %s，实际样式 %q", c.r, bgSeq, c.sgr)
					}
				}
			}
		})
	}
}

func fileTextLine(segs ...string) dline {
	syn := make([]synSeg, len(segs))
	for i, s := range segs {
		syn[i] = synSeg{text: s, role: synPlain}
	}
	return dline{kind: dFileText, new: 1, syn: &syn}
}

func TestRenderDLine_FileText_AllocIndependentOfOffscreenWhitespace(t *testing.T) {
	const w, digits = 40, 3
	allocPerOp := func(blankLen int) int64 {
		blank := strings.Repeat(" \t", blankLen/2)
		l := fileTextLine(strings.Repeat("a", 200), blank, "x")
		return testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				renderDLine(l, w, digits)
			}
		}).AllocedBytesPerOp()
	}
	small, large := allocPerOp(1<<10), allocPerOp(800<<10)
	if large > small*3 {
		t.Fatalf("空白 800KB 每次渲染分配 %d 字节，空白 1KB 为 %d 字节，随空白长度增长", large, small)
	}
}

func TestRenderDLine_FileText_EllipsisAtExactWidth(t *testing.T) {
	const w, digits = 20, 3
	body := strings.Repeat("a", w-(digits+3))
	cases := []struct {
		name     string
		segs     []string
		ellipsis bool
	}{
		{"空白后还有文字显示省略号", []string{body, " \t  ", "tail"}, true},
		{"后面只剩空白不显示省略号", []string{body, " \t  "}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ansi.Strip(renderDLine(fileTextLine(c.segs...), w, digits))
			if lipgloss.Width(got) != w {
				t.Fatalf("宽度 = %d，want %d：%q", lipgloss.Width(got), w, got)
			}
			trimmed := strings.TrimRight(got, " ")
			if c.ellipsis && !strings.HasSuffix(got, "…") {
				t.Fatalf("应以 … 结尾：%q", got)
			}
			if !c.ellipsis && (strings.Contains(got, "…") || !strings.HasSuffix(trimmed, "a")) {
				t.Fatalf("不应出现 …，且最后一个字应为 a：%q", got)
			}
		})
	}
}

func TestRenderDLine_FileText_AllocIndependentOfOffscreenText(t *testing.T) {
	const w, digits = 40, 3
	build := func(pairs int) dline {
		return fileTextLine(strings.Repeat("a", 200), `"`+strings.Repeat("Q\t", pairs)+`"`)
	}
	allocPerOp := func(pairs int) int64 {
		l := build(pairs)
		return testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				renderDLine(l, w, digits)
			}
		}).AllocedBytesPerOp()
	}
	small, large := allocPerOp(512), allocPerOp(400000)
	if large > small*3 {
		t.Fatalf("窗口外文字 800KB 每次渲染分配 %d 字节，1KB 为 %d 字节，随文字长度增长", large, small)
	}
	got := ansi.Strip(renderDLine(build(400000), w, digits))
	if lipgloss.Width(got) != w || !strings.HasSuffix(got, "…") {
		t.Fatalf("宽度 = %d，want %d，且应以 … 结尾：%q", lipgloss.Width(got), w, got)
	}
}
