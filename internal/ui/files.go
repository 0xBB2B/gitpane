package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

type fileKind int

const (
	fileDir fileKind = iota
	fileFile
	fileEmpty // 展开的空目录下的提示行
	fileErr   // 展开读不了的目录下的提示行
)

type fileRow struct {
	kind    fileKind
	name    string // 提示行里是错误原因
	path    string // 提示行里是所在目录的路径
	ignored bool
	open    bool
	guide   string
}

// fileTree 的键都是相对工作区根的路径，根目录是 ""。
type fileTree struct {
	gen      uint64                  // 已应用的最新刷新读取代次
	inflight bool                    // 有一轮刷新读取已发出、结果还没处理
	children map[string][]gitx.Entry // 只有读过的目录才有键
	errs     map[string]string
	expanded map[string]bool
	rows     []fileRow
	reveal   string // 目录读完后要把光标落到的文件路径
}

type dirReq struct {
	rel     string
	ignored bool
}

type dirListMsg struct {
	gen    uint64 // 读取发出时的编号，用来判断结果是否过期
	expand bool   // 用户展开目录的读取：不清 inflight，也不推进已应用编号
	root   string
	lists  map[string][]gitx.Entry
	errs   map[string]string
}

func buildFileRows(t fileTree) []fileRow {
	return t.appendDir(nil, "", "")
}

func (t fileTree) appendDir(rows []fileRow, dir, prefix string) []fileRow {
	if e := t.errs[dir]; e != "" {
		return append(rows, fileRow{kind: fileErr, name: e, path: dir, guide: prefix + "└ "})
	}
	kids, ok := t.children[dir]
	if !ok {
		return rows
	}
	if len(kids) == 0 && dir != "" {
		return append(rows, fileRow{kind: fileEmpty, path: dir, guide: prefix + "└ "})
	}
	for i, e := range kids {
		self, child := prefix+"├ ", prefix+"│ "
		if i == len(kids)-1 {
			self, child = prefix+"└ ", prefix+"  "
		}
		r := fileRow{kind: fileFile, name: e.Name, path: e.Path, ignored: e.Ignored, guide: self}
		if e.IsDir {
			r.kind, r.open = fileDir, t.expanded[e.Path]
		}
		rows = append(rows, r)
		if r.open {
			rows = t.appendDir(rows, e.Path, child)
		}
	}
	return rows
}

func dirOf(p string) string {
	if d := path.Dir(p); d != "." {
		return d
	}
	return ""
}

func (t fileTree) entry(p string) (gitx.Entry, bool) {
	for _, e := range t.children[dirOf(p)] {
		if e.Path == p {
			return e, true
		}
	}
	return gitx.Entry{}, false
}

var dirGen atomic.Uint64

func dirListCmd(repo *gitx.Repo, reqs []dirReq) tea.Cmd {
	return dirListGenCmd(repo, reqs, dirGen.Add(1), true)
}

func dirRefreshCmd(repo *gitx.Repo, reqs []dirReq) tea.Cmd {
	return dirListGenCmd(repo, reqs, dirGen.Add(1), false)
}

func dirListGenCmd(repo *gitx.Repo, reqs []dirReq, gen uint64, expand bool) tea.Cmd {
	return func() tea.Msg {
		msg := dirListMsg{gen: gen, expand: expand, root: repo.Root, lists: map[string][]gitx.Entry{}, errs: map[string]string{}}
		for _, r := range reqs {
			es, err := repo.ListDir(r.rel, r.ignored)
			if err != nil {
				var pe *fs.PathError
				if errors.As(err, &pe) {
					err = pe.Err
				}
				msg.errs[r.rel] = err.Error()
				continue
			}
			msg.lists[r.rel] = es
		}
		return msg
	}
}

func (m Model) fileReqs() []dirReq {
	reqs := []dirReq{{rel: ""}}
	for p := range m.files.expanded {
		e, _ := m.files.entry(p)
		reqs = append(reqs, dirReq{rel: p, ignored: e.Ignored})
	}
	return reqs
}

func (m *Model) applyDirList(msg dirListMsg) {
	if m.repo == nil || msg.root != m.repo.Root {
		return
	}
	t := &m.files
	if msg.expand {
		if msg.gen < t.gen {
			return
		}
	} else {
		t.inflight = false
		if msg.gen < t.gen {
			return
		}
		t.gen = msg.gen
	}
	if t.children == nil {
		t.children, t.errs = map[string][]gitx.Entry{}, map[string]string{}
	}
	for p, es := range msg.lists {
		t.children[p] = es
		delete(t.errs, p)
	}
	for p, e := range msg.errs {
		delete(t.children, p)
		t.errs[p] = e
	}
	// 按路径长短从浅到深清理：目录已不存在，或上一级已被清掉，它的展开状态和缓存都作废
	var open []string
	for p := range t.expanded {
		open = append(open, p)
	}
	sort.Slice(open, func(i, j int) bool { return len(open[i]) < len(open[j]) })
	for _, p := range open {
		parent := dirOf(p)
		if e, ok := t.entry(p); !ok || !e.IsDir || (parent != "" && !t.expanded[parent]) {
			delete(t.expanded, p)
			delete(t.children, p)
			delete(t.errs, p)
		}
	}
	m.setFileRows(buildFileRows(*t))
	if t.reveal != "" {
		for i, r := range t.rows {
			if r.kind == fileFile && r.path == t.reveal {
				m.cursor[tabFiles] = i
				if m.tab == tabFiles {
					m.ensureVisible()
				}
				break
			}
		}
		t.reveal = ""
	}
}

// reopenFile 在新工作区里展开到 rel 并等目录读完后定位；rel 在新工作区不是普通文件时保持全部折叠。
func (m *Model) reopenFile(rel string) {
	if rel == "" {
		return
	}
	if fi, err := os.Stat(filepath.Join(m.repo.Root, filepath.FromSlash(rel))); err != nil || !fi.Mode().IsRegular() {
		return
	}
	m.files.expanded = map[string]bool{}
	for d := dirOf(rel); d != ""; d = dirOf(d) {
		m.files.expanded[d] = true
	}
	m.files.reveal = rel
}

// setFileRows 换上新的行，光标按路径跟回原来那一行；那一行没了就落到所在目录，再没有就到第一行。
func (m *Model) setFileRows(rows []fileRow) {
	old, cur := m.files.rows, m.cursor[tabFiles]
	m.files.rows = rows
	gone := false
	if cur >= 0 && cur < len(old) {
		want := old[cur]
		cur = m.findFileRow(want.kind, want.path)
		gone = cur >= len(rows) || rows[cur].kind != want.kind || rows[cur].path != want.path
	}
	m.cursor[tabFiles] = max(0, min(cur, len(rows)-1))
	m.offset[tabFiles] = max(0, min(m.offset[tabFiles], len(rows)-m.geom().listH))
	if gone && m.tab == tabFiles {
		m.ensureVisible()
	}
}

func (m Model) findFileRow(kind fileKind, p string) int {
	for i, r := range m.files.rows {
		if r.kind == kind && r.path == p {
			return i
		}
	}
	for ; p != ""; p = dirOf(p) {
		for i, r := range m.files.rows {
			if r.kind <= fileFile && r.path == p {
				return i
			}
		}
	}
	return 0
}

func (m Model) filesDetailEmpty() bool {
	r, ok := m.currentFileRow()
	return ok && r.kind == fileFile && !strings.HasPrefix(m.detailKey, "p\x00")
}

func (m Model) currentFileRow() (fileRow, bool) {
	i := m.cursor[tabFiles]
	if m.tab != tabFiles || i < 0 || i >= len(m.files.rows) {
		return fileRow{}, false
	}
	return m.files.rows[i], true
}

// 展开时立刻读取目录；折叠时子目录的展开状态一并清掉，刷新就不会再读它们。
func (m *Model) toggleFileDir(open bool) tea.Cmd {
	r, ok := m.currentFileRow()
	if !ok || r.kind != fileDir || r.open == open {
		return nil
	}
	if m.files.expanded == nil {
		m.files.expanded = map[string]bool{}
	}
	var cmd tea.Cmd
	if open {
		m.files.expanded[r.path] = true
		cmd = dirListCmd(m.repo, []dirReq{{rel: r.path, ignored: r.ignored}})
	} else {
		for p := range m.files.expanded {
			if p == r.path || strings.HasPrefix(p, r.path+"/") {
				delete(m.files.expanded, p)
			}
		}
	}
	m.setFileRows(buildFileRows(m.files))
	m.ensureVisible()
	return cmd
}

func (m *Model) fileLeft() tea.Cmd {
	r, ok := m.currentFileRow()
	if !ok {
		return nil
	}
	if r.kind == fileDir && r.open {
		return m.toggleFileDir(false)
	}
	target := dirOf(r.path)
	if r.kind == fileEmpty || r.kind == fileErr {
		target = r.path
	}
	if target != "" {
		m.cursor[tabFiles] = m.findFileRow(fileDir, target)
	}
	m.ensureVisible()
	return m.syncDetail()
}

func humanSize(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}

func fileDetail(key, p string, fc gitx.FileContent, err error, prev detailView) detailView {
	if err == nil && prev.key == key && prev.fc != nil && *prev.fc == fc {
		return prev
	}
	dir, name := path.Split(p)
	v := detailView{key: key, head: detailHead{icon: fileIcon(name), name: name, dir: strings.TrimSuffix(dir, "/")}}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		v.lines = []dline{{kind: dBlank}, {kind: dNote, text: i18n.T("文件已不存在")}}
	case err != nil:
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		v.lines = []dline{{kind: dBlank}, {kind: dNoteErr, text: i18n.Tf("无法读取：%s", err.Error())}}
	case fc.Binary:
		v.lines = []dline{{kind: dBlank}, {kind: dNote, text: i18n.Tf("二进制文件，不显示内容 · %s", humanSize(fc.Size))}}
	default:
		v.fc = &fc
		text := strings.TrimSuffix(fc.Text, "\n")
		if fc.Text != "" {
			parts := strings.Split(text, "\n")
			v.lines = make([]dline, 0, len(parts)+2)
			for i, s := range parts {
				v.lines = append(v.lines, dline{kind: dFileText, new: i + 1, text: s})
			}
		}
		v.digits = len(strconv.Itoa(len(v.lines)))
		if fc.Truncated {
			v.lines = append(v.lines, dline{kind: dBlank}, dline{kind: dNoteWarn, text: i18n.Tf("文件有 %s，只显示了前 1 MB", humanSize(fc.Size))})
		}
	}
	return v
}
