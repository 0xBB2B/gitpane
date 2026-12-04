// Package ui 是 gitpane 的界面：变更树 / 提交图谱 / 分支，支持鼠标。
package ui

import (
	"fmt"
	"os"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

const refreshEvery = 2 * time.Second

type tab int

const (
	tabGraph tab = iota
	tabChanges
	tabFiles
	numTabs
)

// 图谱一次加载的提交数；滚到底时再加载这么多。
const graphPage = 500

type msgLevel int

const (
	lvInfo msgLevel = iota
	lvOK
	lvErr
)

// Options 控制运行方式。
type Options struct {
	// Embed 表示嵌入在别的分屏工具里当面板运行：q 不退出，Ctrl+C 要按两次。
	Embed  bool
	Layout Layout
	// Depth 是启动目录不是 Git 仓库时向下探测子仓库的层数；0 表示不探测。
	Depth int
}

// Model 是面板的全部状态。
type Model struct {
	dir      string
	opts     Options
	repo     *gitx.Repo
	w, h     int
	tab      tab
	showHelp bool

	// 列表 / 详情分隔线：每个标签页的比例，以及是否正在拖动
	split [numTabs]splitPref
	drag  dragKind
	// 上下拖动时按住的是分隔线（0）还是它下面的详情标题栏（1）
	dragGrab int

	// 子仓库探测（启动目录不是仓库时）：workspace 是扫描根目录，为空表示没有启用
	workspace     string
	repos         []repoEntry
	scanning      bool
	scanTrunc     bool
	scanGen       int
	repoPicking   bool
	repoCursor    int
	repoOffset    int
	repoFilter    string
	repoFiltering bool

	files fileTree

	status    *gitx.Status
	statusErr string
	stats     [3]map[string]gitx.Stat // 按分组的每文件增删行数
	rows      []row
	collapsed map[string]bool

	graph      []gitx.GraphLine
	graphLimit int
	graphRefs  []string // 图谱只显示这些分支；空表示全部
	branches   []gitx.Branch

	// 分支选择面板
	picking    bool
	pickCursor int
	pickOffset int
	// 分支面板的「切换模式」（b / 底部「⇄ 切换分支」）：单击即切换，可用 / 筛选
	pickSwitchMode bool
	pickFilter     string
	pickFiltering  bool
	pickAtCurrent  bool // 分支列表到了之后把光标放到当前分支上

	// 工作树（git worktree）：随状态一起刷新，多于一个时变更页可以切换
	worktrees []gitx.Worktree
	wtPicking bool
	wtCursor  int
	wtOffset  int
	wtSums    map[string]gitx.Summary
	wtGen     int

	// 提交详情里各文件的折叠状态（key: 详情 key + 路径）；没记录时按默认
	fileFold map[string]bool

	// 每个标签页各自的光标与滚动位置
	cursor [numTabs]int
	offset [numTabs]int

	detail    detailView
	detailKey string
	hlGen     *atomic.Uint64 // 高亮任务的代数，指针让模型复制后仍共享
	hlKey     string         // 已为哪个详情（key）和内容（hlText）发过高亮任务
	hlText    string
	detailOff int        // 详情区滚动位置（按屏幕行算，开启换行时一行代码可能占多行）
	wrap      bool       // 详情区长行自动换行（默认开启）；关闭时截断显示
	vcache    *rowsCache // visibleDetail 的缓存（指针，模型复制后仍共享）
	foldGen   int        // 提交详情里文件折叠状态的版本号，变了就让缓存失效

	busy     string
	spin     spinner.Model
	msg      string
	msgLevel msgLevel
	msgAt    time.Time

	committing bool

	// 打标签（图谱里选中的提交）
	tagging    bool
	tagRev     string
	tagShort   string
	tagSuggest string
	input      textinput.Model

	confirmKey string
	confirmAt  time.Time

	menu menuState // 右键菜单

	sel selState // 鼠标拖动选中的文字

	quitArmedAt time.Time
}

// New 创建界面。dir 可以是仓库内任意目录。
func New(dir string, opts Options) Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = i18n.T("写点什么…  回车提交 · Esc 取消")
	ti.CharLimit = 0
	ti.TextStyle = fg(cText)
	ti.PlaceholderStyle = fg(cFaint)
	ti.Cursor.Style = fg(cAccent)

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = fg(cAccent)

	m := Model{dir: dir, opts: opts, collapsed: map[string]bool{}, fileFold: map[string]bool{}, vcache: &rowsCache{}, hlGen: &atomic.Uint64{},
		graphLimit: graphPage, input: ti, spin: sp}
	var dp detailPrefs
	m.split, dp = loadLayout()
	m.wrap = dp.wrapOn()
	m.repo, _ = gitx.Open(dir)
	if m.repo == nil && opts.Depth > 0 {
		m.workspace, m.scanning = dir, true
	}
	m.files.inflight = m.repo != nil // 默认在文件页，Init 会发出首轮目录读取
	return m
}

func (m Model) Init() tea.Cmd {
	m.files.inflight = false // New 已预先标记首轮读取在途，这里要真正发出它
	cmds := []tea.Cmd{m.refreshCmd(), tick()}
	if m.scanning {
		cmds = append(cmds, scanCmd(m.workspace, m.opts.Depth))
	}
	return tea.Batch(cmds...)
}

// ---------------------------------------------------------------- 消息

type tickMsg struct{}

type statusMsg struct {
	wts   []gitx.Worktree
	st    *gitx.Status
	stats [3]map[string]gitx.Stat
	err   error
}

type graphMsg struct {
	lines []gitx.GraphLine
	err   error
	limit int
	refs  string // 发起请求时的筛选，用来丢弃过期结果
}

func branchesCmd(repo *gitx.Repo) tea.Cmd {
	return func() tea.Msg {
		bs, err := repo.Branches()
		return branchesMsg{bs, err}
	}
}

type branchesMsg struct {
	bs  []gitx.Branch
	err error
}

type detailMsg struct {
	view detailView
}

type opDoneMsg struct {
	ok  string
	err error
}

type repoMsg struct{ repo *gitx.Repo }

func tick() tea.Cmd {
	return tea.Tick(refreshEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

// refreshCmd 刷新当前标签页需要的数据。
func (m *Model) refreshCmd() tea.Cmd {
	if m.repo == nil {
		dir := m.dir
		return func() tea.Msg {
			r, _ := gitx.Open(dir)
			return repoMsg{r}
		}
	}
	repo := m.repo
	cmds := []tea.Cmd{func() tea.Msg {
		wts, _ := repo.Worktrees()
		st, err := repo.Status()
		if err != nil {
			return statusMsg{wts: wts, err: err}
		}
		var stats [3]map[string]gitx.Stat
		stats[secChanges], stats[secStaged] = repo.NumStat()
		stats[secConflict] = map[string]gitx.Stat{}
		n := 0
		for _, f := range st.Files {
			if f.Untracked() && n < 200 {
				n++
				if c := repo.UntrackedLines(f.Path); c >= 0 {
					stats[secChanges][f.Path] = gitx.Stat{Add: c}
				}
			}
		}
		return statusMsg{wts: wts, st: st, stats: stats}
	}}
	if m.tab == tabFiles && !m.files.inflight {
		m.files.inflight = true
		cmds = append(cmds, dirRefreshCmd(repo, m.fileReqs()))
	}
	if m.tab == tabGraph {
		limit, refs := m.graphLimit, append([]string(nil), m.graphRefs...)
		cmds = append(cmds, func() tea.Msg {
			lines, err := repo.Graph(limit, refs)
			return graphMsg{lines: lines, err: err, limit: limit, refs: strings.Join(refs, "\x00")}
		})
	}
	if m.tab == tabGraph || m.picking {
		cmds = append(cmds, branchesCmd(repo))
	}
	if c := m.detailCmd(); c != nil {
		cmds = append(cmds, c)
	}
	return tea.Batch(cmds...)
}

// detailTarget 根据当前光标决定下方详情区显示什么。
func (m Model) detailTarget() (string, func() detailView) {
	if m.repo == nil {
		return "", nil
	}
	repo := m.repo
	switch m.tab {
	case tabChanges:
		r, ok := m.currentRow()
		if !ok || r.kind != rowFile {
			return "", nil
		}
		f, sec := r.file, r.sec
		code := statusCode(f, sec)
		where, col := i18n.T("工作区"), cYellow
		switch {
		case sec == secStaged:
			where, col = i18n.T("已暂存"), cGreen
		case sec == secConflict:
			where, col = i18n.T("冲突"), cRed
		case f.Untracked():
			where, col = i18n.T("新文件"), cGreen
		}
		dir, name := path.Split(f.Path)
		head := detailHead{icon: fileIcon(name), name: name, dir: strings.TrimSuffix(dir, "/"), badge: where + " · " + statusWord(code), badgeCol: col}
		if f.OrigPath != "" {
			head.dir = f.OrigPath + " →"
		}
		if st, ok := m.stats[sec][f.Path]; ok {
			head.add, head.del = st.Add, st.Del
		}
		key := "f\x00" + r.key()
		return key, func() detailView {
			raw, err := repo.Diff(f, sec == secStaged)
			v := detailView{key: key, head: head}
			if err != nil && raw == "" {
				v.lines = []dline{{kind: dErr, text: gitx.Describe(err)}}
				return v
			}
			v.lines, v.digits = parseDiff(raw, false)
			if len(v.lines) == 0 {
				v.lines = []dline{{kind: dText, text: i18n.T("没有文本差异（可能只是权限或空文件）")}}
			}
			return v
		}
	case tabGraph:
		i := m.cursor[tabGraph]
		if i < 0 || i >= len(m.graph) || m.graph[i].Hash == "" {
			return "", nil
		}
		g := m.graph[i]
		key := "c\x00" + g.Hash
		return key, func() detailView {
			v := detailView{key: key, head: detailHead{icon: icons.commit + " ", name: g.Hash, dir: g.Author + " · " + g.When}}
			ci, patch, err := repo.Show(g.Hash)
			if err != nil || ci == nil {
				v.lines = []dline{{kind: dErr, text: gitx.Describe(err)}}
				return v
			}
			lines, digits := parseDiff(patch, true)
			for _, l := range lines {
				if l.kind == dFile {
					v.head.add += l.add
					v.head.del += l.del
				}
			}
			v.lines, v.digits = append(commitLines(ci), lines...), digits
			v.files = indexFiles(v.lines)
			return v
		}
	case tabFiles:
		r, ok := m.currentFileRow()
		if !ok || r.kind != fileFile {
			return "", nil
		}
		key := "p\x00" + repo.Root + "\x00" + r.path
		prev := m.detail
		return key, func() detailView {
			fc, err := repo.ReadFile(r.path)
			return fileDetail(key, r.path, fc, err, prev)
		}
	}
	return "", nil
}

// pinnedFileTarget 在光标被动移开后，仍按右侧固定显示的文件路径重读，让它被删或改动时能刷新。
func (m Model) pinnedFileTarget() (string, func() detailView) {
	root, rel, ok := strings.Cut(strings.TrimPrefix(m.detailKey, "p\x00"), "\x00")
	if m.repo == nil || !strings.HasPrefix(m.detailKey, "p\x00") || !ok || root != m.repo.Root {
		return "", nil
	}
	repo, key, prev := m.repo, m.detailKey, m.detail
	return key, func() detailView {
		fc, err := repo.ReadFile(rel)
		return fileDetail(key, rel, fc, err, prev)
	}
}

func (m Model) detailCmd() tea.Cmd {
	key, load := m.detailTarget()
	if m.tab == tabFiles && (load == nil || key != m.detailKey) {
		key, load = m.pinnedFileTarget()
	}
	if load == nil || key != m.detailKey {
		return nil
	}
	return func() tea.Msg { return detailMsg{view: load()} }
}

// ---------------------------------------------------------------- 工具

func (m Model) itemCount() int {
	switch m.tab {
	case tabGraph:
		return len(m.graph)
	case tabChanges:
		return len(m.rows)
	case tabFiles:
		return len(m.files.rows)
	}
	return 0
}

func (m Model) currentRow() (row, bool) {
	i := m.cursor[tabChanges]
	if m.tab != tabChanges || i < 0 || i >= len(m.rows) {
		return row{}, false
	}
	return m.rows[i], true
}

func (m *Model) setMsg(level msgLevel, s string) {
	m.msg, m.msgLevel, m.msgAt = s, level, time.Now()
}

func (m *Model) clampCursor() {
	n := m.itemCount()
	t := m.tab
	if m.cursor[t] >= n {
		m.cursor[t] = n - 1
	}
	if m.cursor[t] < 0 {
		m.cursor[t] = 0
	}
	// 只夹住范围，不把视口拉回光标：自动刷新时用户可能正在用滚轮翻看
	m.clampOffset()
}

func (m *Model) ensureVisible() {
	g := m.geom()
	t := m.tab
	if m.cursor[t] < m.offset[t] {
		m.offset[t] = m.cursor[t]
	}
	if m.cursor[t] >= m.offset[t]+g.listH {
		m.offset[t] = m.cursor[t] - g.listH + 1
	}
	m.clampOffset()
}

func (m *Model) clampOffset() {
	g := m.geom()
	t := m.tab
	if mx := max(0, m.itemCount()-g.listH); m.offset[t] > mx {
		m.offset[t] = mx
	}
	if m.offset[t] < 0 {
		m.offset[t] = 0
	}
	if dmax := max(0, len(m.visibleDetail())-g.detailH); m.detailOff > dmax {
		m.detailOff = dmax
	}
	if m.detailOff < 0 {
		m.detailOff = 0
	}
}

// moveCursor 移动光标并在目标变化时加载详情。
func (m *Model) moveCursor(to int) tea.Cmd {
	m.cursor[m.tab] = to
	m.clampCursor()
	m.ensureVisible()
	return tea.Batch(m.syncDetail(), m.maybeLoadMore())
}

// maybeLoadMore 在图谱看到接近底部、且上次加载已满额时，加载更多提交。
func (m *Model) maybeLoadMore() tea.Cmd {
	if m.tab != tabGraph || m.repo == nil || len(m.graph) < m.graphLimit {
		return nil
	}
	g := m.geom()
	if m.offset[tabGraph]+g.listH < len(m.graph)-10 && m.cursor[tabGraph] < len(m.graph)-10 {
		return nil
	}
	m.graphLimit += graphPage
	m.setMsg(lvInfo, fmt.Sprintf(i18n.T("加载更多历史…（%d 条）"), m.graphLimit))
	return m.refreshCmd()
}

// foldedDetail 返回去掉折叠文件内容后的行：折叠的文件只留标题行。
func (m Model) foldedDetail() []dline {
	lines := m.detail.lines
	if m.detail.files == 0 {
		return lines
	}
	out := make([]dline, 0, len(lines))
	for _, l := range lines {
		if l.file >= 0 {
			hdr := lines[l.file]
			folded := m.fileFolded(hdr.path)
			if l.kind == dFile {
				l.collapsed = folded
			} else if folded {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// rowsCache 缓存 visibleDetail 的结果。大 diff 开着自动换行时，重新折行一次要几十毫秒，
// 而滚一下滚轮就要重绘好几次，不缓存的话快速滚动会排起长队、像卡死一样。
// 内容（行切片换了一份）、宽度、换行开关、文件折叠状态任何一个变了才重新计算。
type rowsCache struct {
	ok    bool
	first *dline // 行切片的第一个元素：每次加载详情都是新的切片，地址不同就说明内容换了
	n     int
	width int // 不换行时为 0
	fold  int
	rows  []dline
}

// visibleDetail 返回详情区按屏幕行排好的内容：在 foldedDetail 的基础上，
// 开启换行时把超宽的行折成多行（后续行 cont = true，src 指回原行）。
// 返回的切片是共享的缓存，调用方不要修改。
func (m Model) visibleDetail() []dline {
	w := 0
	if m.wrap {
		w = m.geom().detailW
	}
	var first *dline
	if len(m.detail.lines) > 0 {
		first = &m.detail.lines[0]
	}
	c := m.vcache
	if c != nil && c.ok && c.first == first && c.n == len(m.detail.lines) && c.width == w && c.fold == m.foldGen {
		return c.rows
	}
	rows := m.buildVisibleDetail(w)
	if c != nil {
		*c = rowsCache{ok: true, first: first, n: len(m.detail.lines), width: w, fold: m.foldGen, rows: rows}
	}
	return rows
}

func (m Model) buildVisibleDetail(w int) []dline {
	lines := m.foldedDetail()
	if w == 0 {
		return lines
	}
	out := make([]dline, 0, len(lines))
	for i, l := range lines {
		l.src = i
		parts := wrapDLine(l, w, m.detail.digits)
		if parts == nil {
			out = append(out, l)
			continue
		}
		var syns [][]synSeg
		if l.syn != nil {
			syns = splitSegs(*l.syn, parts)
		}
		for j, p := range parts {
			c := l
			c.text, c.cont = p, j > 0
			if syns != nil {
				c.syn = &syns[j]
			}
			out = append(out, c)
		}
	}
	return out
}

// toggleWrap 切换自动换行，并尽量让详情区顶部还停在同一行代码上。
func (m *Model) toggleWrap() {
	top := m.detailOff
	if m.wrap {
		if vis := m.visibleDetail(); top < len(vis) {
			top = vis[top].src
		}
	}
	m.wrap = !m.wrap
	m.detailOff = top
	if m.wrap {
		for i, l := range m.visibleDetail() {
			if l.src >= top {
				m.detailOff = i
				break
			}
		}
	}
	m.clampOffset()
	m.saveLayout()
	if m.wrap {
		m.setMsg(lvInfo, i18n.T("已开启自动换行，长行折到下一行完整显示"))
	} else {
		m.setMsg(lvInfo, i18n.T("已关闭自动换行，长行截断显示"))
	}
}

// fileFolded：提交只改了一个文件时默认展开，多个文件默认折叠，先看清单。
func (m Model) fileFolded(path string) bool {
	if v, ok := m.fileFold[m.detailKey+"\x00"+path]; ok {
		return v
	}
	return m.detail.files > 1
}

func (m *Model) toggleFileFold(path string) {
	m.fileFold[m.detailKey+"\x00"+path] = !m.fileFolded(path)
	m.foldGen++
	m.clampOffset()
}

// toggleAllFiles 有展开的文件就全部折叠，否则全部展开。
func (m *Model) toggleAllFiles() {
	var paths []string
	anyOpen := false
	for _, l := range m.detail.lines {
		if l.kind == dFile {
			paths = append(paths, l.path)
			if !m.fileFolded(l.path) {
				anyOpen = true
			}
		}
	}
	for _, p := range paths {
		m.fileFold[m.detailKey+"\x00"+p] = anyOpen
	}
	m.foldGen++
	m.clampOffset()
}

// highlightIfNeeded 在文件详情是未高亮的纯文本、且这份内容还没发过高亮任务时发出后台高亮。
func (m *Model) highlightIfNeeded() tea.Cmd {
	fc := m.detail.fc
	if fc == nil || len(m.detail.lines) == 0 || m.detail.lines[0].kind != dFileText {
		return nil
	}
	if m.hlKey == m.detailKey && m.hlText == fc.Text {
		return nil
	}
	m.hlKey, m.hlText = m.detailKey, fc.Text
	return highlightCmd(m.detailKey, m.detail.head.name, strings.TrimSuffix(fc.Text, "\n"), m.hlGen, m.hlGen.Add(1))
}

// syncDetail 在详情目标改变时清空并重新加载。
func (m *Model) syncDetail() tea.Cmd {
	key, _ := m.detailTarget()
	if key == m.detailKey {
		return nil
	}
	m.detailKey, m.detailOff = key, 0
	m.detail = detailView{}
	m.hlKey, m.hlText = "", ""
	m.hlGen.Add(1)
	return m.detailCmd()
}

func (m *Model) startOp(label string, fn func() (string, error)) tea.Cmd {
	if m.busy != "" {
		m.setMsg(lvErr, i18n.Tf("上一个操作还在进行：%s", m.busy))
		return nil
	}
	m.busy = label
	return tea.Batch(m.spin.Tick, func() tea.Msg {
		ok, err := fn()
		return opDoneMsg{ok: ok, err: err}
	})
}

func (m Model) stagedCount() int {
	if m.status == nil {
		return 0
	}
	n := 0
	for _, f := range m.status.Files {
		if f.Staged() {
			n++
		}
	}
	return n
}

func (m Model) changeCount() int {
	if m.status == nil {
		return 0
	}
	return len(m.status.Files)
}

// detectBackground 决定用深色还是浅色主题：GITPANE_THEME=light|dark 优先，
// 否则在 bubbletea 接管输入前向终端查询背景色。
func detectBackground() {
	switch strings.ToLower(os.Getenv("GITPANE_THEME")) {
	case "light":
		lipgloss.SetHasDarkBackground(false)
	case "dark":
		lipgloss.SetHasDarkBackground(true)
	default:
		_ = lipgloss.HasDarkBackground()
	}
}
