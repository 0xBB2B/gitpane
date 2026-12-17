package ui

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.input.Width = max(10, m.w-14)
		m.clampCursor()
		if m.cfg.open {
			m.cfgClamp()
			if m.cfg.editing {
				m.input.Width = m.cfgInputWidth()
			}
		}
		if m.repoPicking {
			m.repoClamp()
		}
		if m.wtPicking {
			m.wtClamp()
		}
		if m.picking {
			m.pickClamp()
		}
		return m, nil

	case tickMsg:
		if m.msg != "" && m.msgLevel != lvErr && time.Since(m.msgAt) > 6*time.Second {
			m.msg = ""
		}
		cmd := tea.Batch(m.refreshCmd(), tick())
		return m, cmd

	case scanMsg:
		cmd := m.applyScan(msg)
		return m, cmd

	case summaryMsg:
		cmd := m.applySummary(msg)
		return m, cmd

	case repoMsg:
		if msg.repo != nil {
			m.repo = msg.repo
			cmd := m.refreshCmd()
			return m, cmd
		}
		return m, nil

	case dirListMsg:
		if msg.errs[""] != "" && m.worktreeGone() {
			if cmd := m.leaveGoneWorktree(); cmd != nil {
				return m, cmd
			}
		}
		locating := m.files.reveal != ""
		m.applyDirList(msg)
		if locating || m.filesDetailEmpty() {
			cmd := m.syncDetail()
			return m, cmd
		}
		return m, nil

	case statusMsg:
		// 当前工作树的目录没了（在别处删除了工作树和分支）：自动回到主工作树，而不是一直报错
		if msg.err != nil && m.worktreeGone() {
			if cmd := m.leaveGoneWorktree(); cmd != nil {
				return m, cmd
			}
		}
		m.worktrees = msg.wts
		if m.wtPicking {
			if len(m.worktrees) < 2 {
				m.wtPicking = false
			}
			m.wtClamp()
		}
		if msg.err != nil {
			m.statusErr = gitx.Describe(msg.err)
			return m, nil
		}
		m.statusErr = ""
		m.stats = msg.stats
		m.applyStatus(msg.st)
		if m.tab == tabFiles {
			return m, nil // 文件页的详情只跟用户移动光标走，目录树被动挪动光标时右侧保持原样
		}
		cmd := m.syncDetail()
		return m, cmd

	case copiedMsg:
		m.applyCopied(msg)
		return m, nil

	case cfgLoadedMsg:
		m.applyConfigLoaded(msg)
		return m, nil

	case cfgRemoteDoneMsg:
		cmd := m.applyRemoteDone(msg)
		return m, cmd

	case wtSumMsg:
		if msg.gen == m.wtGen {
			m.wtSums = msg.sums
		}
		return m, nil

	case graphMsg:
		if msg.refs != strings.Join(m.graphRefs, "\x00") || msg.limit != m.graphLimit {
			return m, nil // 筛选或加载量已经变了，这是过期结果
		}
		// 自动刷新时图谱里可能多了提交（新提交、fetch、分支移动），行号会错位。
		// 按哈希找回原来选中的提交，并把滚动位置平移同样的行数，让画面保持不动。
		var keep string
		if i := m.cursor[tabGraph]; i >= 0 && i < len(m.graph) {
			keep = m.graph[i].Full
		}
		if msg.err == nil {
			m.graph = msg.lines
		} else {
			m.graph = nil
		}
		if keep != "" {
			for i, l := range m.graph {
				if l.Full == keep {
					m.offset[tabGraph] = max(0, m.offset[tabGraph]+i-m.cursor[tabGraph])
					m.cursor[tabGraph] = i
					break
				}
			}
		}
		if m.tab == tabGraph {
			m.clampCursor()
			cmd := m.syncDetail()
			return m, cmd
		}
		return m, nil

	case branchesMsg:
		if msg.err == nil {
			m.branches = msg.bs
			// 已删除的分支从筛选里去掉
			var keep []string
			for _, r := range m.graphRefs {
				for _, b := range m.branches {
					if b.Name == r {
						keep = append(keep, r)
						break
					}
				}
			}
			if len(keep) != len(m.graphRefs) {
				cmd := m.setGraphRefs(keep)
				return m, cmd
			}
		}
		if m.picking {
			if m.pickAtCurrent {
				m.pickAtCurrent = false
				m.pickCursorToCurrent()
			}
			m.pickClamp()
		}
		return m, nil

	case detailMsg:
		if msg.view.key != m.detailKey {
			return m, nil // 过期结果
		}
		if cur := m.detail; cur.fc != nil && msg.view.fc != nil && cur.fc.Text == msg.view.fc.Text && len(cur.lines) > 0 && cur.lines[0].syn != nil {
			if cur.fc.Size == msg.view.fc.Size && cur.fc.Truncated == msg.view.fc.Truncated {
				cur.fc = msg.view.fc
				m.detail = cur
				return m, nil
			}
			view := msg.view // 文字没变且已上色：把旧颜色搬到新行上，免得刷新时闪回纯文本
			view.lines = append([]dline(nil), view.lines...)
			for i := 0; i < len(view.lines) && i < len(cur.lines) && view.lines[i].kind == dFileText && cur.lines[i].kind == dFileText; i++ {
				view.lines[i].syn = cur.lines[i].syn
			}
			m.detail = view
			m.clampOffset()
			return m, nil
		}
		m.detail = msg.view
		m.clampOffset()
		return m, m.highlightIfNeeded()

	case highlightMsg:
		fc := m.detail.fc
		if msg.key != m.detailKey || fc == nil || strings.TrimSuffix(fc.Text, "\n") != msg.text || msg.lines == nil {
			return m, nil
		}
		lines := make([]dline, len(m.detail.lines))
		copy(lines, m.detail.lines)
		for i := 0; i < len(lines) && i < len(msg.lines) && lines[i].kind == dFileText; i++ {
			lines[i].syn = &msg.lines[i]
		}
		m.detail.lines = lines
		return m, nil

	case spinner.TickMsg:
		if m.busy == "" {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case opDoneMsg:
		m.busy = ""
		// 图标由状态栏按级别加，这里只放文字
		if msg.err != nil {
			m.setMsg(lvErr, gitx.Describe(msg.err))
		} else if msg.ok != "" {
			m.setMsg(lvOK, msg.ok)
		}
		cmd := m.refreshCmd()
		return m, cmd

	case tea.MouseMsg:
		if m.showHelp {
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				m.showHelp = false
			}
			return m, nil
		}
		if m.cfg.open {
			return m.handleConfigMouse(msg)
		}
		if m.menu.open {
			return m.handleMenuMouse(msg)
		}
		if m.repoPicking {
			return m.handleRepoMouse(msg)
		}
		if m.wtPicking {
			return m.handleWorktreeMouse(msg)
		}
		if m.picking {
			return m.handlePickMouse(msg)
		}
		return m.handleMouse(msg)

	case tea.KeyMsg:
		m.sel = selState{} // 按任意键取消选区高亮
		if m.showHelp {
			m.showHelp = false
			if msg.String() == "ctrl+c" && !m.opts.Embed {
				return m, tea.Quit
			}
			return m, nil
		}
		if m.cfg.open {
			return m.handleConfigKey(msg)
		}
		if m.menu.open {
			return m.handleMenuKey(msg)
		}
		if m.committing {
			return m.handleCommitKey(msg)
		}
		if m.tagging {
			return m.handleTagKey(msg)
		}
		if m.repoPicking {
			return m.handleRepoKey(msg)
		}
		if m.wtPicking {
			return m.handleWorktreeKey(msg)
		}
		if m.picking {
			return m.handlePickKey(msg)
		}
		return m.handleKey(msg)

	case cursor.BlinkMsg:
		if m.committing || m.tagging || m.cfg.editing {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

// applyStatus 更新状态并尽量保持光标停在原来那一行。
func (m *Model) applyStatus(st *gitx.Status) {
	var prevKey string
	if r, ok := m.currentRowAny(); ok {
		prevKey = r.key()
	}
	first := m.status == nil
	m.status = st
	m.rows = buildRows(st, m.collapsed)
	if first {
		// 第一次加载时直接选中第一个文件，下方立刻有 diff 可看
		for i, r := range m.rows {
			if r.kind == rowFile {
				m.cursor[tabChanges] = i
				break
			}
		}
		defer m.ensureVisible()
	} else if prevKey != "" {
		found := false
		for i, r := range m.rows {
			if r.key() == prevKey {
				m.cursor[tabChanges] = i
				found = true
				break
			}
		}
		// 原来那行没了（比如刚被暂存走）：落到附近的文件上，详情区才有东西看
		if !found {
			m.cursor[tabChanges] = nearestFile(m.rows, m.cursor[tabChanges])
			defer m.ensureVisible()
		}
	}
	if m.tab == tabChanges {
		m.clampCursor()
	} else if m.cursor[tabChanges] >= len(m.rows) {
		m.cursor[tabChanges] = max(0, len(m.rows)-1)
	}
}

// nearestFile 返回 i 处或其后最近的文件行，后面没有就往前找。
func nearestFile(rows []row, i int) int {
	i = max(0, min(i, len(rows)-1))
	for j := i; j < len(rows); j++ {
		if rows[j].kind == rowFile {
			return j
		}
	}
	for j := i - 1; j >= 0; j-- {
		if rows[j].kind == rowFile {
			return j
		}
	}
	return i
}

func (m Model) currentRowAny() (row, bool) {
	i := m.cursor[tabChanges]
	if i < 0 || i >= len(m.rows) {
		return row{}, false
	}
	return m.rows[i], true
}

func (m *Model) switchTab(t tab) tea.Cmd {
	if m.tab == t {
		return nil
	}
	m.tab = t
	m.confirmKey = ""
	m.clampCursor()
	m.ensureVisible()
	return tea.Batch(m.refreshCmd(), m.syncDetail())
}

// ---------------------------------------------------------------- 键盘

func (m Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := m.geom()
	cur := m.cursor[m.tab]
	switch k.String() {
	case "ctrl+c":
		if !m.opts.Embed || time.Since(m.quitArmedAt) < time.Second {
			return m, tea.Quit
		}
		m.quitArmedAt = time.Now()
		m.setMsg(lvInfo, i18n.T("再按一次 Ctrl+C 关闭面板"))
		return m, nil
	case "q":
		if !m.opts.Embed {
			return m, tea.Quit
		}
		m.setMsg(lvInfo, i18n.T("面板模式下 q 不退出；要关闭请按两次 Ctrl+C"))
		return m, nil
	case "?":
		m.showHelp = true
		return m, nil
	case "<", ",":
		m.nudgeSplit(-1)
		return m, nil
	case ">", ".":
		m.nudgeSplit(1)
		return m, nil
	case "=":
		m.resetSplit()
		return m, nil
	case "tab", "shift+tab":
		cmd := m.switchTab((m.tab + 1) % numTabs)
		return m, cmd
	case "1":
		cmd := m.switchTab(tabGraph)
		return m, cmd
	case "2":
		cmd := m.switchTab(tabChanges)
		return m, cmd
	case "3":
		cmd := m.switchTab(tabFiles)
		return m, cmd
	case "b":
		// 切换分支只在图谱页；变更页右上角是「工作区」切换（git worktree），两者分开避免误操作。
		// 图谱显示哪些分支只能点右上角的「全部分支 ▾」修改
		if m.tab != tabGraph {
			m.setMsg(lvInfo, i18n.T("切换分支请到图谱页（按 1）"))
			return m, nil
		}
		cmd := m.openSwitchPicker()
		return m, cmd
	case "o":
		if m.workspace == "" {
			m.setMsg(lvInfo, i18n.T("启动目录本身就是仓库，没有可切换的子仓库"))
			return m, nil
		}
		cmd := m.openRepoPicker()
		return m, cmd
	case "C":
		cmd := m.openConfig()
		return m, cmd
	case "j", "down":
		cmd := m.moveCursor(cur + 1)
		return m, cmd
	case "k", "up":
		cmd := m.moveCursor(cur - 1)
		return m, cmd
	case "g", "home":
		cmd := m.moveCursor(0)
		return m, cmd
	case "G", "end":
		cmd := m.moveCursor(m.itemCount() - 1)
		return m, cmd
	case "pgdown":
		cmd := m.moveCursor(cur + g.listH)
		return m, cmd
	case "pgup":
		cmd := m.moveCursor(cur - g.listH)
		return m, cmd
	case "w":
		m.toggleWrap()
		return m, nil
	case "t":
		cmd := m.openWorktreePicker()
		return m, cmd
	case "T":
		cmd := m.beginTag()
		return m, cmd
	case "m":
		cmd := m.openMenuAtCursor()
		return m, cmd
	case "J", "ctrl+d":
		m.detailOff += max(1, g.detailH/2)
		m.clampOffset()
		return m, nil
	case "K", "ctrl+u":
		m.detailOff -= max(1, g.detailH/2)
		m.clampOffset()
		return m, nil
	case "r":
		m.setMsg(lvInfo, i18n.T("已刷新"))
		cmd := m.refreshCmd()
		return m, cmd
	case "c":
		cmd := m.beginCommit()
		return m, cmd
	case "p":
		cmd := m.doAction("pull")
		return m, cmd
	case "P":
		cmd := m.doAction("push")
		return m, cmd
	case "f":
		cmd := m.doAction("fetch")
		return m, cmd
	case "a":
		cmd := m.doAction("stageAll")
		return m, cmd
	case "u":
		cmd := m.doAction("unstageAll")
		return m, cmd
	case "x":
		cmd := m.doAction("discard")
		return m, cmd
	case " ":
		if m.tab == tabChanges {
			cmd := m.toggleStage(cur)
			return m, cmd
		}
	case "h", "left":
		switch m.tab {
		case tabChanges:
			cmd := m.collapseOrParent()
			return m, cmd
		case tabFiles:
			cmd := m.fileLeft()
			return m, cmd
		}
	case "l", "right":
		switch m.tab {
		case tabChanges:
			cmd := m.expandOrChild()
			return m, cmd
		case tabFiles:
			cmd := m.toggleFileDir(true)
			return m, cmd
		}
	case "z":
		switch m.tab {
		case tabChanges:
			m.toggleAllFolders()
		case tabGraph:
			m.toggleAllFiles()
		}
		return m, nil
	case "enter":
		switch m.tab {
		case tabChanges:
			if r, ok := m.currentRow(); ok && r.kind != rowFile {
				m.toggleCollapse(r)
			}
		case tabFiles:
			if r, ok := m.currentFileRow(); ok {
				cmd := m.toggleFileDir(!r.open)
				return m, cmd
			}
		}
	}
	return m, nil
}

func (m Model) handleCommitKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "ctrl+c":
		m.committing = false
		m.input.Blur()
		return m, nil
	case "enter":
		cmd := m.doAction("commitConfirm")
		return m, cmd
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// ---------------------------------------------------------------- 鼠标

func (m Model) handleMouse(ev tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.handleDrag(ev) {
		return m, nil
	}
	if done, cmd := m.handleSelect(ev); done {
		return m, cmd
	}
	g := m.geom()
	inList := g.inList(ev.X, ev.Y)
	inDetail := g.inDetail(ev.X, ev.Y)

	switch ev.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		d := 3
		if ev.Button == tea.MouseButtonWheelUp {
			d = -3
		}
		if inList {
			m.offset[m.tab] += d
			m.clampOffset()
			cmd := m.maybeLoadMore()
			return m, cmd
		}
		m.detailOff += d
		m.clampOffset()
		return m, nil
	}
	if ev.Action == tea.MouseActionPress && ev.Button == tea.MouseButtonRight && inList && !m.committing && !m.tagging {
		// 右键：选中这一行并弹出操作菜单
		idx := m.offset[m.tab] + ev.Y - g.listY
		if idx < m.itemCount() {
			cmd := m.moveCursor(idx)
			m.openMenu(idx, ev.X, ev.Y)
			return m, cmd
		}
		return m, nil
	}
	if ev.Action != tea.MouseActionPress || ev.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if ev.Y == m.h-1 && m.statusConfigHit(ev.X) {
		cmd := m.openConfig()
		return m, cmd
	}
	if m.startDrag(g, ev.X, ev.Y) {
		m.sel = selState{} // 按在分隔线上是调整比例，不是选文字
		return m, nil
	}

	switch {
	case ev.Y == g.headerY:
		// 头部只有子仓库模式下右侧的仓库名能点（打开仓库面板），其余都只是信息
		if b, ok := m.headerRepoButton(); ok && b.hit(ev.X) {
			cmd := m.openRepoPicker()
			return m, cmd
		}
		return m, nil

	case m.repo == nil:
		if ev.Y == g.listY+2 {
			if m.workspace != "" && len(m.repos) > 0 {
				cmd := m.openRepoPicker()
				return m, cmd
			}
			cmd := m.doAction("init")
			return m, cmd
		}
		if ev.Y == g.buttonsY {
			for _, b := range m.bottomButtons() {
				if b.hit(ev.X) {
					cmd := m.doAction(b.id)
					return m, cmd
				}
			}
		}
		return m, nil

	case ev.Y == g.tabsY:
		for _, b := range m.tabRightButtons() {
			if b.hit(ev.X) {
				cmd := m.doAction(b.id)
				return m, cmd
			}
		}
		for _, b := range m.tabButtons() {
			if b.hit(ev.X) {
				cmd := m.switchTab(tab(b.id[0] - '0'))
				return m, cmd
			}
		}

	case inList:
		idx := m.offset[m.tab] + ev.Y - g.listY
		if idx >= m.itemCount() {
			return m, nil
		}
		cmd := m.clickRow(idx, ev.X-g.listX)
		return m, cmd

	case inDetail:
		if ev.Y == g.detailHdrY {
			for _, b := range m.detailButtons(g) {
				if !b.hit(ev.X) {
					continue
				}
				m.toggleAllFiles()
			}
			return m, nil
		}
		vis := m.visibleDetail()
		if i := m.detailOff + ev.Y - g.detailY; i >= 0 && i < len(vis) && vis[i].kind == dFile {
			m.toggleFileFold(vis[i].path)
		}
		return m, nil

	case ev.Y == g.buttonsY:
		for _, b := range m.bottomButtons() {
			if b.hit(ev.X) {
				cmd := m.doAction(b.id)
				return m, cmd
			}
		}
	}
	return m, nil
}

func (m *Model) clickRow(idx, x int) tea.Cmd {
	switch m.tab {
	case tabChanges:
		r := m.rows[idx]
		bx := rowButtonX(r, m.geom().listW)
		if bx >= 0 && x >= bx {
			m.cursor[tabChanges] = idx
			return m.toggleStage(idx)
		}
		if r.kind == rowSection || r.kind == rowDir {
			m.cursor[tabChanges] = idx
			m.toggleCollapse(r)
			return nil
		}
		return m.moveCursor(idx)
	case tabFiles:
		m.cursor[tabFiles] = idx
		if m.files.rows[idx].kind == fileDir {
			toggle := m.toggleFileDir(!m.files.rows[idx].open)
			return tea.Batch(toggle, m.syncDetail())
		}
		return m.moveCursor(idx)
	default:
		return m.moveCursor(idx)
	}
}

func (m *Model) toggleCollapse(r row) {
	if r.kind == rowFile || r.kind == rowEmpty {
		return
	}
	m.collapsed[r.key()] = !m.collapsed[r.key()]
	if m.status != nil {
		m.applyStatus(m.status)
	}
}

// setCollapsed 设置某个目录/分组的折叠状态，并让光标留在这一行上。
func (m *Model) setCollapsed(r row, v bool) {
	if v {
		m.collapsed[r.key()] = true
	} else {
		delete(m.collapsed, r.key())
	}
	if m.status == nil {
		return
	}
	m.rows = buildRows(m.status, m.collapsed)
	for i, x := range m.rows {
		if x.key() == r.key() && x.kind == r.kind {
			m.cursor[tabChanges] = i
			break
		}
	}
	m.clampCursor()
	m.ensureVisible()
}

// parentRow 返回第 i 行所属的目录或分组行。
func (m Model) parentRow(i int) int {
	r := m.rows[i]
	for j := i - 1; j >= 0; j-- {
		p := m.rows[j]
		if p.sec != r.sec {
			break
		}
		if (p.kind == rowDir && p.depth < r.depth) || p.kind == rowSection {
			return j
		}
	}
	return -1
}

// collapseOrParent：在展开的目录/分组上折叠它；否则跳到上一级目录（像文件管理器的 ←）。
func (m *Model) collapseOrParent() tea.Cmd {
	i := m.cursor[tabChanges]
	if i < 0 || i >= len(m.rows) {
		return nil
	}
	r := m.rows[i]
	if (r.kind == rowDir || r.kind == rowSection) && !r.collapsed {
		m.setCollapsed(r, true)
		return m.syncDetail()
	}
	if p := m.parentRow(i); p >= 0 {
		return m.moveCursor(p)
	}
	return nil
}

// expandOrChild：在折叠的目录/分组上展开它；已展开就进入第一个子项（像 →）。
func (m *Model) expandOrChild() tea.Cmd {
	i := m.cursor[tabChanges]
	if i < 0 || i >= len(m.rows) {
		return nil
	}
	r := m.rows[i]
	switch {
	case (r.kind == rowDir || r.kind == rowSection) && r.collapsed:
		m.setCollapsed(r, false)
		return m.syncDetail()
	case r.kind == rowDir || r.kind == rowSection:
		if i+1 < len(m.rows) && m.rows[i+1].sec == r.sec && m.rows[i+1].kind != rowSection {
			return m.moveCursor(i + 1)
		}
	}
	return nil
}

// toggleAllFolders 有展开的目录就全部折叠，否则全部展开（分组标题的折叠状态不动）。
func (m *Model) toggleAllFolders() {
	if m.status == nil {
		return
	}
	anyOpen := false
	for _, r := range m.rows {
		if r.kind == rowDir && !r.collapsed {
			anyOpen = true
			break
		}
	}
	// 操作后光标停在原来那行；它被折进去了就停在包含它的那个目录上
	anchor, hasAnchor := m.currentRow()

	if anyOpen {
		for _, f := range m.status.Files {
			dir := path.Dir(f.Path)
			for dir != "." && dir != "/" {
				for _, sec := range []section{secConflict, secStaged, secChanges} {
					m.collapsed[sec.id()+"\x00"+dir] = true
				}
				dir = path.Dir(dir)
			}
		}
		m.setMsg(lvInfo, i18n.T("已折叠全部文件夹（z 展开）"))
	} else {
		for k := range m.collapsed {
			if !strings.HasSuffix(k, "\x00") { // 分组标题的 key 以空路径结尾
				delete(m.collapsed, k)
			}
		}
		m.setMsg(lvInfo, i18n.T("已展开全部文件夹"))
	}
	m.rows = buildRows(m.status, m.collapsed)
	if hasAnchor && anchor.kind != rowSection {
		for i, r := range m.rows {
			if r.sec == anchor.sec && r.kind != rowSection &&
				(r.path == anchor.path || strings.HasPrefix(anchor.path, r.path+"/")) {
				m.cursor[tabChanges] = i
				break
			}
		}
	}
	m.clampCursor()
}

// toggleStage 对一行执行暂存或取消暂存（目录/分组为批量操作）。
func (m *Model) toggleStage(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.rows) || m.repo == nil {
		return nil
	}
	r := m.rows[idx]
	if len(r.files) == 0 {
		return nil
	}
	repo := m.repo
	files := r.files
	label := r.name
	if r.kind == rowSection {
		label = fmt.Sprintf(i18n.T("%d 个文件"), len(files))
	}
	if r.sec == secStaged {
		return m.startOp(i18n.T("取消暂存"), func() (string, error) {
			return i18n.Tf("已取消暂存 %s", label), repo.Unstage(files...)
		})
	}
	return m.startOp(i18n.T("暂存"), func() (string, error) {
		return i18n.Tf("已暂存 %s", label), repo.Stage(files...)
	})
}

// ---------------------------------------------------------------- 操作

func (m *Model) beginCommit() tea.Cmd {
	if m.repo == nil {
		return nil
	}
	if m.stagedCount() == 0 {
		if m.changeCount() == 0 {
			m.setMsg(lvInfo, i18n.T("工作区是干净的，没有可提交的内容"))
		} else {
			m.setMsg(lvErr, i18n.T("还没有暂存文件：点 + 暂存，或按 a 全部暂存"))
		}
		return nil
	}
	m.committing, m.confirmKey = true, ""
	m.input.SetValue("")
	m.input.Width = max(10, m.w-14)
	return m.input.Focus()
}

func (m *Model) doAction(id string) tea.Cmd {
	if id == "init" {
		dir := m.dir
		return m.startOp(i18n.T("初始化"), func() (string, error) {
			if err := gitx.Init(dir); err != nil {
				return "", err
			}
			return i18n.T("已初始化仓库"), nil
		})
	}
	switch id {
	case "repos":
		return m.openRepoPicker()
	case "worktree":
		return m.openWorktreePicker()
	case "tag":
		return m.beginTag()
	case "switchBranch":
		return m.openSwitchPicker()
	case "tagPush":
		return m.doTag(true)
	case "tagLocal":
		return m.doTag(false)
	case "tagCancel":
		m.endTag()
		return nil
	case "rescan":
		return m.rescan()
	}
	if id == "repoRetry" || m.repo == nil {
		return m.refreshCmd()
	}
	repo := m.repo
	st := m.status
	switch id {
	case "refresh":
		m.setMsg(lvInfo, i18n.T("已刷新"))
		return m.refreshCmd()
	case "commit":
		return m.beginCommit()
	case "commitConfirm":
		text := strings.TrimSpace(m.input.Value())
		if text == "" {
			m.setMsg(lvErr, i18n.T("提交信息不能为空"))
			return nil
		}
		m.committing = false
		m.input.Blur()
		return m.startOp(i18n.T("提交中…"), func() (string, error) {
			s, err := repo.Commit(text)
			return i18n.Tf("已提交 %s", s), err
		})
	case "commitCancel":
		m.committing = false
		m.input.Blur()
		return nil
	case "stageAll":
		return m.startOp(i18n.T("暂存中…"), func() (string, error) { return i18n.T("已全部暂存"), repo.StageAll() })
	case "unstageAll":
		return m.startOp(i18n.T("取消暂存中…"), func() (string, error) { return i18n.T("已全部取消暂存"), repo.UnstageAll() })
	case "pull":
		return m.startOp(i18n.T("拉取中…"), func() (string, error) {
			out, err := repo.Pull()
			if out == "" {
				out = i18n.T("拉取完成")
			}
			return out, err
		})
	case "push":
		return m.startOp(i18n.T("推送中…"), func() (string, error) { return i18n.T("推送完成"), repo.Push(st) })
	case "fetch":
		return m.startOp(i18n.T("抓取中…"), func() (string, error) { return i18n.T("抓取完成"), repo.Fetch() })
	case "foldAll":
		m.toggleAllFolders()
		return m.syncDetail()
	case "filter":
		return m.openPicker()
	case "menu": // 底部「⋯ 更多」：和右键一样，给不传右键的终端用
		return m.openMenuAtCursor()
	case "filterClear":
		return m.setGraphRefs(nil)
	case "discard":
		r, ok := m.currentRow()
		if !ok || r.kind != rowFile || r.sec != secChanges {
			m.setMsg(lvInfo, i18n.T("选中「变更」下的文件后才能放弃改动"))
			return nil
		}
		key := r.key()
		if m.confirmKey != key || time.Since(m.confirmAt) > 4*time.Second {
			m.confirmKey, m.confirmAt = key, time.Now()
			what := i18n.T("改动")
			if r.file.Untracked() {
				what = i18n.T("新文件（会被删除）")
			}
			m.setMsg(lvErr, i18n.Tf("再按一次 x / 点「放弃」确认丢弃 %s 的%s", r.name, what))
			return nil
		}
		m.confirmKey = ""
		return m.discardFile(r.file)
	}
	return nil
}

// discardFile 放弃一个文件的改动（未跟踪的新文件会被删除）。调用前要先确认过。
func (m *Model) discardFile(f gitx.File) tea.Cmd {
	repo := m.repo
	return m.startOp(i18n.T("放弃改动…"), func() (string, error) { return i18n.Tf("已放弃 %s", f.Path), repo.Discard(f) })
}
