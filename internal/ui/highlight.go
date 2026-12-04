package ui

import (
	"path"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	tea "github.com/charmbracelet/bubbletea"
)

type synRole int

const (
	synPlain synRole = iota
	synKeyword
	synString
	synComment
	synNumber
	synType
	synFunc
)

type synSeg struct {
	text string
	role synRole
}

func roleOf(t chroma.TokenType) synRole {
	switch {
	case t.InCategory(chroma.Comment):
		return synComment
	case t.InSubCategory(chroma.LiteralString):
		return synString
	case t.InSubCategory(chroma.LiteralNumber):
		return synNumber
	case t == chroma.KeywordType, t == chroma.NameClass, t == chroma.NameBuiltin:
		return synType
	case t.InCategory(chroma.Keyword):
		return synKeyword
	case t == chroma.NameFunction:
		return synFunc
	}
	return synPlain
}

// highlightLines 按文件名认格式并切成每行的片段；认不出格式时返回 nil。
func highlightLines(name, text string) [][]synSeg {
	return highlightUntil(name, text, nil)
}

// highlightUntil 同 highlightLines，但 superseded 返回真时提前放弃并返回 nil。
func highlightUntil(name, text string, superseded func() bool) [][]synSeg {
	// 非 UTF-8 文本（GBK、Latin-1 等）chroma 会改写非法字节，片段拼起来就不等于原文。
	// 只有末尾不完整（文件按字节截断切在多字节字符中间）时，前面照常高亮，残缺字节原样接在最后一行。
	tail := ""
	if !utf8.ValidString(text) {
		for k := 1; k <= 3 && k < len(text); k++ {
			head, rest := text[:len(text)-k], text[len(text)-k:]
			if utf8.ValidString(head) && !utf8.FullRuneInString(rest) {
				text, tail = head, rest
				break
			}
		}
		if tail == "" {
			return nil
		}
	}
	lexer := lexers.Match(path.Base(name))
	if lexer == nil || (superseded != nil && superseded()) {
		return nil
	}
	// EnsureLF 关掉：开着会把 \r\n 改成 \n，片段拼起来就不等于原文了
	it, err := chroma.Coalesce(lexer).Tokenise(&chroma.TokeniseOptions{State: "root"}, text)
	if err != nil {
		return nil
	}
	want := strings.Count(text, "\n") + 1
	lines := make([][]synSeg, 1, want)
	for n := 0; ; n++ {
		tok := it()
		if tok == chroma.EOF {
			break
		}
		if n%256 == 0 && superseded != nil && superseded() {
			return nil
		}
		role := roleOf(tok.Type)
		for i, part := range strings.Split(tok.Value, "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], synSeg{text: part, role: role})
			}
		}
	}
	// 部分 lexer 会在末尾补一个换行，多出来的空行丢掉
	if len(lines) > want {
		lines = lines[:want]
	}
	if tail != "" {
		last := len(lines) - 1
		lines[last] = append(lines[last], synSeg{text: tail, role: synPlain})
	}
	return lines
}

type highlightMsg struct {
	key   string
	text  string
	lines [][]synSeg
}

// highlightCmd 的 id 是发起时从 gen 领到的编号；gen 里的值变大说明有更新的任务，这个就不用算了。
func highlightCmd(key, name, text string, gen *atomic.Uint64, id uint64) tea.Cmd {
	return func() tea.Msg {
		lines := highlightUntil(name, text, func() bool { return gen.Load() != id })
		return highlightMsg{key: key, text: text, lines: lines}
	}
}

// splitSegs 把一行片段按折行后各段的字符数切开。片段先过 clean，和折行用的文字保持一致。
func splitSegs(segs []synSeg, parts []string) [][]synSeg {
	out := make([][]synSeg, len(parts))
	si, off := 0, []rune(nil)
	for pi, p := range parts {
		need := utf8.RuneCountInString(p)
		for need > 0 && si < len(segs) {
			if off == nil {
				off = []rune(clean(segs[si].text))
			}
			n := min(need, len(off))
			out[pi] = append(out[pi], synSeg{text: string(off[:n]), role: segs[si].role})
			off = off[n:]
			need -= n
			if len(off) == 0 {
				si, off = si+1, nil
			}
		}
	}
	return out
}
