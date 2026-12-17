package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/0xBB2B/gitpane/internal/gitx"
	"github.com/0xBB2B/gitpane/internal/i18n"
)

type cfgKind int

const (
	cfgTitle cfgKind = iota
	cfgIdentity
	cfgRemote
	cfgNoRemote
)

type cfgRow struct {
	kind   cfgKind
	key    string // user.name / user.email；分组标题行是 remote
	scope  gitx.Scope
	remote gitx.Remote
}

func (r cfgRow) selectable() bool { return r.kind == cfgIdentity || r.kind == cfgRemote }

type cfgOp int

const (
	cfgOpIdentity cfgOp = iota
	cfgOpAddName
	cfgOpAddURL
	cfgOpEditURL
	cfgOpDelete
)

type cfgState struct {
	open, inRepo, editing bool
	gen                   int // 每次发起读取加 1，用来丢弃过期的读取结果
	cursor, offset        int
	rows                  []cfgRow
	edit                  cfgRow
	name, email           gitx.Identity
	remotes               []gitx.Remote
	remoteOp              cfgOp // 输入框当前在做什么；editing 为真时有效
	remoteName, addURL    string
	inputErr              string
	loading               bool   // 读取或保存后的重新读取还没返回
	loaded                bool   // 至少成功读取过一次
	stale                 bool   // 保存或远程操作已成功，但重新读取失败，列表还是旧的
	loadErr               string // 最近一次读取失败的原因；读取成功后清空
	pending               bool   // 有一个远程操作还没返回
	opGen                 int    // 每次发起远程操作加 1，用来认出过期的结果
	focus                 string // 重新读取后把光标放到这个远程上
}

type cfgRemoteDoneMsg struct {
	gen       int
	root      string
	op        cfgOp
	name, url string
	ok        string
	err       error
}

// cfgLoadedMsg 是读取完成的结果；保存之后的重新读取也走这条消息，ok 和 saveErr 是保存的结果。
type cfgLoadedMsg struct {
	gen         int
	name, email gitx.Identity
	remotes     []gitx.Remote
	err         error
	ok          string
	saveErr     error
	remote      bool // ok 是远程操作的成功消息
}

// configDir 是读写 git 配置用的目录：在仓库里是仓库根，不在仓库里是启动目录。
func (m Model) configDir() string {
	if m.repo != nil {
		return m.repo.Root
	}
	return m.dir
}

func (m *Model) openConfig() tea.Cmd {
	m.cfg = cfgState{open: true, inRepo: m.repo != nil, gen: m.cfg.gen, opGen: m.cfg.opGen + 1}
	m.buildConfigRows()
	return m.loadConfigCmd(nil, false)
}

func (m *Model) closeConfig() tea.Cmd {
	m.endConfigEdit()
	m.cfg = cfgState{gen: m.cfg.gen, opGen: m.cfg.opGen + 1}
	if !m.openAfterConfig {
		return nil
	}
	m.openAfterConfig = false
	if m.repo != nil || len(m.repos) != 1 {
		return nil
	}
	return m.switchRepo(0)
}

// loadConfigCmd 异步读取身份和远程；save 非空时先执行它（保存），再读取。remote 为真表示 save 只是把远程操作的成功消息带过来。
func (m *Model) loadConfigCmd(save func() (string, error), remote bool) tea.Cmd {
	m.cfg.gen++
	m.cfg.loading = true
	gen, dir, repo := m.cfg.gen, m.configDir(), m.repo
	return func() tea.Msg {
		msg := cfgLoadedMsg{gen: gen, remote: remote}
		if save != nil {
			msg.ok, msg.saveErr = save()
		}
		msg.name, msg.email, msg.err = gitx.ReadIdentity(dir, repo != nil)
		if repo != nil && msg.err == nil {
			msg.remotes, msg.err = repo.Remotes()
		}
		return msg
	}
}

func (m *Model) applyConfigLoaded(msg cfgLoadedMsg) {
	current := m.cfg.open && msg.gen == m.cfg.gen
	var reason string
	if current {
		m.cfg.loading = false
		if msg.err != nil {
			reason = gitx.Describe(msg.err)
			m.cfg.stale = m.cfg.loaded
			if !m.cfg.loaded {
				m.cfg.loadErr = reason
				m.buildConfigRows()
			}
		} else {
			m.cfg.loaded, m.cfg.stale, m.cfg.loadErr = true, false, ""
			m.cfg.name, m.cfg.email, m.cfg.remotes = msg.name, msg.email, msg.remotes
			m.buildConfigRows()
			m.cfgFocusRemote()
		}
	}
	switch {
	case msg.saveErr != nil:
		m.setMsg(lvErr, gitx.Describe(msg.saveErr))
	case current && msg.err != nil && msg.ok != "" && msg.remote:
		m.setMsg(lvErr, i18n.Tf("%s，但重新读取失败：%s", msg.ok, reason))
	case current && msg.err != nil && msg.ok != "":
		m.setMsg(lvErr, i18n.Tf("已保存，但重新读取失败：%s", reason))
	case current && msg.err != nil:
		m.setMsg(lvErr, reason)
	case msg.ok != "":
		m.setMsg(lvOK, msg.ok)
	}
}

func (m *Model) cfgFocusRemote() {
	c := &m.cfg
	if c.focus == "" {
		return
	}
	for i, r := range c.rows {
		if r.kind == cfgRemote && r.remote.Name == c.focus {
			c.cursor = i
		}
	}
	c.focus = ""
	m.cfgClamp()
}

func (m *Model) buildConfigRows() {
	c := &m.cfg
	var rows []cfgRow
	for _, key := range []string{"user.name", "user.email"} {
		rows = append(rows, cfgRow{kind: cfgTitle, key: key})
		if c.inRepo {
			rows = append(rows, cfgRow{kind: cfgIdentity, key: key, scope: gitx.ScopeLocal})
		}
		rows = append(rows, cfgRow{kind: cfgIdentity, key: key, scope: gitx.ScopeGlobal})
	}
	if c.inRepo {
		rows = append(rows, cfgRow{kind: cfgTitle, key: "remote"})
		for _, r := range c.remotes {
			rows = append(rows, cfgRow{kind: cfgRemote, remote: r})
		}
		if len(c.remotes) == 0 && c.loadErr == "" {
			rows = append(rows, cfgRow{kind: cfgNoRemote})
		}
	}
	c.rows = rows
	m.cfgClamp()
}

func (m Model) cfgListH() int { return max(1, m.h-4) }

// cfgClamp 让光标落在可选的行上并留在可见范围内。
func (m *Model) cfgClamp() {
	c := &m.cfg
	c.cursor = max(0, min(c.cursor, len(c.rows)-1))
	if !c.rows[c.cursor].selectable() {
		for _, d := range []int{1, -1} {
			for i := c.cursor; i >= 0 && i < len(c.rows); i += d {
				if c.rows[i].selectable() {
					c.cursor = i
					break
				}
			}
			if c.rows[c.cursor].selectable() {
				break
			}
		}
	}
	h := m.cfgListH()
	if c.cursor < c.offset {
		c.offset = c.cursor
	}
	if c.cursor >= c.offset+h {
		c.offset = c.cursor - h + 1
	}
	c.offset = max(0, min(c.offset, len(c.rows)-h))
}

func (m *Model) cfgMove(d int) {
	c := &m.cfg
	i := c.cursor + d
	for i >= 0 && i < len(c.rows) && !c.rows[i].selectable() {
		i += d
	}
	if i >= 0 && i < len(c.rows) {
		c.cursor = i
	}
	m.confirmKey = ""
	m.cfgClamp()
}

func (c cfgState) identity(key string) gitx.Identity {
	if key == "user.email" {
		return c.email
	}
	return c.name
}

func cfgLayer(s gitx.Scope) string {
	if s == gitx.ScopeLocal {
		return i18n.T("仓库级")
	}
	return i18n.T("全局")
}

// ---------------------------------------------------------------- 键盘与鼠标

func (m Model) handleConfigKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.cfg.editing {
		switch k.String() {
		case "esc", "ctrl+c":
			m.endConfigEdit()
			return m, nil
		}
		if m.cfg.pending {
			return m, nil
		}
		switch k.String() {
		case "enter":
			cmd := m.submitConfigInput()
			return m, cmd
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(k)
		return m, cmd
	}
	switch k.String() {
	case "ctrl+c":
		if !m.opts.Embed {
			return m, tea.Quit
		}
		return m, m.closeConfig()
	case "esc", "q", "C":
		return m, m.closeConfig()
	case "j", "down":
		m.cfgMove(1)
	case "k", "up":
		m.cfgMove(-1)
	case "enter":
		cmd := m.beginEdit()
		return m, cmd
	case "a":
		cmd := m.beginRemoteAdd()
		return m, cmd
	case "x":
		cmd := m.deleteRemote()
		return m, cmd
	}
	return m, nil
}

func (m Model) handleConfigMouse(ev tea.MouseMsg) (tea.Model, tea.Cmd) {
	if ev.Action != tea.MouseActionPress || ev.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if ev.Y == m.h-2 {
		for _, b := range m.configButtons() {
			if !b.hit(ev.X) {
				continue
			}
			switch b.id {
			case "cfgEdit":
				cmd := m.beginEdit()
				return m, cmd
			case "cfgAdd":
				cmd := m.beginRemoteAdd()
				return m, cmd
			case "cfgDel":
				cmd := m.deleteRemote()
				return m, cmd
			case "cfgSave":
				cmd := m.submitConfigInput()
				return m, cmd
			case "cfgCancel":
				m.endConfigEdit()
			case "cfgBack":
				return m, m.closeConfig()
			}
		}
		return m, nil
	}
	i := m.cfg.offset + ev.Y - 2
	if m.cfg.editing || ev.Y < 2 || ev.Y >= m.h-2 || i >= len(m.cfg.rows) || !m.cfg.rows[i].selectable() {
		return m, nil
	}
	m.cfg.cursor = i
	m.confirmKey = ""
	m.cfgClamp()
	return m, nil
}

func (m *Model) beginEdit() tea.Cmd {
	if m.cfgEditBlocked() {
		return nil
	}
	if m.cfg.rows[m.cfg.cursor].kind == cfgRemote {
		return m.beginRemoteEdit()
	}
	return m.beginConfigEdit()
}

func (m *Model) cfgEditBlocked() bool {
	switch c := m.cfg; {
	case c.loading:
		m.setMsg(lvInfo, i18n.T("还在读取配置，稍后再改"))
	case c.loadErr != "":
		m.setMsg(lvErr, i18n.Tf("读取配置失败，不能修改：%s", c.loadErr))
	case c.stale:
		m.setMsg(lvInfo, i18n.T("列表可能不是最新的，关掉面板再打开后再改"))
	default:
		return false
	}
	return true
}

func (m *Model) submitConfigInput() tea.Cmd {
	if m.cfg.remoteOp == cfgOpIdentity {
		return m.saveConfigEdit()
	}
	return m.submitRemoteInput()
}

// beginConfigEdit 进入光标所在身份行的修改，输入框预填这一层现在的值。
func (m *Model) beginConfigEdit() tea.Cmd {
	c := &m.cfg
	r := c.rows[c.cursor]
	if r.kind != cfgIdentity {
		return nil
	}
	id := c.identity(r.key)
	val := id.Global
	if r.scope == gitx.ScopeLocal {
		val = id.Local
	}
	c.editing, c.edit, c.remoteOp = true, r, cfgOpIdentity
	m.confirmKey = ""
	m.input.SetValue(val)
	m.input.CursorEnd()
	m.input.Placeholder = i18n.Tf("已清空：回车后删除%s的 %s", cfgLayer(r.scope), r.key)
	m.input.Width = m.cfgInputWidth()
	return m.input.Focus()
}

func (m *Model) setConfigInput(value, placeholder string) {
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Placeholder = placeholder
	m.input.Width = m.cfgInputWidth()
}

func (m *Model) beginRemoteAdd() tea.Cmd {
	c := &m.cfg
	if !c.inRepo || c.pending || m.cfgEditBlocked() {
		return nil
	}
	name := "origin"
	for _, r := range c.remotes {
		if r.Name == "origin" {
			name = ""
		}
	}
	c.editing, c.remoteOp, c.remoteName, c.addURL, c.inputErr = true, cfgOpAddName, "", "", ""
	m.confirmKey = ""
	m.setConfigInput(name, i18n.T("给远程起个名字，比如 upstream"))
	return m.input.Focus()
}

func (m *Model) beginRemoteEdit() tea.Cmd {
	c := &m.cfg
	if c.pending {
		return nil
	}
	r := c.rows[c.cursor].remote
	c.editing, c.remoteOp, c.remoteName, c.inputErr = true, cfgOpEditURL, r.Name, ""
	m.confirmKey = ""
	raw, err := m.repo.RemoteRawURL(r.Name)
	if err != nil || raw == "" {
		raw = r.URL
	}
	m.setConfigInput(raw, "")
	return m.input.Focus()
}

func (m *Model) submitRemoteInput() tea.Cmd {
	c := &m.cfg
	if c.pending {
		return nil
	}
	value := strings.TrimSpace(m.input.Value())
	switch c.remoteOp {
	case cfgOpAddName:
		if value == "" {
			c.inputErr = i18n.T("名字不能为空")
			return nil
		}
		c.remoteName, c.inputErr, c.remoteOp = value, "", cfgOpAddURL
		m.setConfigInput(c.addURL, i18n.T("比如 git@…"))
		return nil
	case cfgOpAddURL:
		if value == "" {
			c.inputErr = i18n.T("地址不能为空")
			return nil
		}
		repo, name := m.repo, c.remoteName
		return m.remoteCmd(cfgRemoteDoneMsg{op: cfgOpAddURL, name: name, url: value, ok: i18n.Tf("已新增远程 %s", name)},
			func() error { return repo.AddRemote(name, value) })
	}
	if value == "" {
		c.inputErr = i18n.T("地址不能为空；要删除远程，先按 Esc 再按 x")
		return nil
	}
	repo, name := m.repo, c.remoteName
	return m.remoteCmd(cfgRemoteDoneMsg{op: cfgOpEditURL, name: name, url: value, ok: i18n.Tf("已修改远程 %s 的地址", name)},
		func() error { return repo.SetRemoteURL(name, value) })
}

// deleteRemote 要按两次：第一次只提示，4 秒内再按一次才删。
func (m *Model) deleteRemote() tea.Cmd {
	c := &m.cfg
	if c.pending || c.rows[c.cursor].kind != cfgRemote || m.cfgEditBlocked() {
		return nil
	}
	name, repo := c.rows[c.cursor].remote.Name, m.repo
	if key := "remote:" + name; m.confirmKey != key || time.Since(m.confirmAt) > 4*time.Second {
		m.confirmKey, m.confirmAt = key, time.Now()
		m.setMsg(lvErr, i18n.Tf("再按一次 x / 点「删除远程」确认删除 %s（连同它的远程跟踪分支）", name))
		return nil
	}
	m.confirmKey, m.msg = "", ""
	return m.remoteCmd(cfgRemoteDoneMsg{op: cfgOpDelete, name: name, ok: i18n.Tf("已删除远程 %s", name)},
		func() error { return repo.RemoveRemote(name) })
}

func (m *Model) remoteCmd(done cfgRemoteDoneMsg, fn func() error) tea.Cmd {
	m.cfg.pending = true
	m.cfg.opGen++
	done.gen, done.root = m.cfg.opGen, m.repo.Root
	return func() tea.Msg {
		done.err = fn()
		return done
	}
}

func (m *Model) applyRemoteDone(msg cfgRemoteDoneMsg) tea.Cmd {
	c := &m.cfg
	current := msg.gen == c.opGen
	if current {
		c.pending = false
	}
	if m.repo == nil || m.repo.Root != msg.root {
		return nil
	}
	// 用户可能已取消并开始了别的输入，只有仍停在同一次操作的输入状态时才动输入框
	same := current && c.open && c.editing && c.remoteOp == msg.op
	if msg.err != nil {
		if same && msg.op == cfgOpAddURL {
			c.remoteOp, c.addURL, c.inputErr = cfgOpAddName, msg.url, gitx.Describe(msg.err)
			m.setConfigInput(msg.name, i18n.T("给远程起个名字，比如 upstream"))
			return nil
		}
		if same {
			m.endConfigEdit()
		}
		m.setMsg(lvErr, gitx.Describe(msg.err))
		return nil
	}
	if same {
		m.endConfigEdit()
	}
	m.setMsg(lvOK, msg.ok)
	if !c.open {
		return m.refreshCmd()
	}
	if current && msg.op != cfgOpDelete {
		c.focus = msg.name
	}
	return tea.Batch(m.loadConfigCmd(func() (string, error) { return msg.ok, nil }, true), m.refreshCmd())
}

func (m Model) cfgInputWidth() int {
	return max(10, m.w-lipgloss.Width(m.cfg.inputLabel())-2)
}

func (m *Model) endConfigEdit() {
	if !m.cfg.editing {
		return
	}
	m.cfg.editing, m.cfg.remoteOp, m.cfg.inputErr, m.cfg.addURL, m.cfg.remoteName = false, cfgOpIdentity, "", "", ""
	m.input.Blur()
	m.input.Placeholder = i18n.T("写点什么…  回车提交 · Esc 取消") // 还原成提交信息的提示
}

func (m *Model) saveConfigEdit() tea.Cmd {
	r := m.cfg.edit
	value := strings.TrimSpace(m.input.Value())
	dir := m.configDir()
	m.endConfigEdit()
	layer := cfgLayer(r.scope)
	return m.loadConfigCmd(func() (string, error) {
		if err := gitx.SetConfig(dir, r.scope, r.key, value); err != nil {
			return "", err
		}
		if value == "" {
			return i18n.Tf("已删除%s的 %s", layer, r.key), nil
		}
		return i18n.Tf("已保存%s的 %s", layer, r.key), nil
	}, false)
}

// ---------------------------------------------------------------- 渲染

func (m Model) configButtons() []button {
	c := m.cfg
	if c.editing {
		save := i18n.T("保存到全局")
		switch {
		case c.remoteOp == cfgOpAddName:
			save = i18n.T("下一步")
		case c.remoteOp == cfgOpAddURL:
			save = i18n.T("新增远程")
		case c.remoteOp == cfgOpEditURL:
			save = i18n.T("保存地址")
		case c.edit.scope == gitx.ScopeLocal:
			save = i18n.T("保存到仓库级")
		}
		return place(1, m.w, []button{
			{id: "cfgSave", label: icons.check + " " + save, kind: btnPrimary},
			{id: "cfgCancel", label: i18n.T("取消")},
		})
	}
	bs := []button{{id: "cfgEdit", label: i18n.T("✎ 修改"), kind: btnPrimary}}
	if c.inRepo {
		bs = append(bs, button{id: "cfgAdd", label: i18n.T("+ 新增远程")})
		if c.rows[c.cursor].kind == cfgRemote {
			bs = append(bs, button{id: "cfgDel", label: i18n.T("✕ 删除远程"), kind: btnDanger})
		}
	}
	return place(1, m.w, append(bs, button{id: "cfgBack", label: i18n.T("返回")}))
}

func (c cfgState) inputLabel() string {
	switch c.remoteOp {
	case cfgOpAddName:
		return " " + i18n.T("新增远程 · 名字") + " "
	case cfgOpAddURL:
		return " " + i18n.Tf("新增远程 %s · 地址", c.remoteName) + " "
	case cfgOpEditURL:
		return " " + i18n.Tf("%s · 地址", c.remoteName) + " "
	}
	return " " + c.edit.key + " · " + cfgLayer(c.edit.scope) + " "
}

func (m Model) cfgHint() string {
	switch {
	case m.cfg.editing:
		switch m.cfg.remoteOp {
		case cfgOpAddName:
			return i18n.T("新增远程 · 第 1 步（共 2 步）：名字 · 回车下一步 · Esc 取消")
		case cfgOpAddURL:
			return i18n.T("新增远程 · 第 2 步（共 2 步）：地址 · 回车新增 · Esc 取消")
		case cfgOpEditURL:
			return i18n.T("回车保存 · Esc 取消")
		}
		return i18n.T("回车保存 · 把值清空再保存 = 删除这一层的配置 · Esc 取消")
	case m.cfg.inRepo:
		return i18n.T("↑↓ 或单击选择 · 回车修改 · a 新增远程 · x 删除远程 · Esc 返回")
	}
	return i18n.T("↑↓ 或单击选择 · 回车修改 · Esc 返回")
}

func (m Model) cfgLastLine() string {
	c := m.cfg
	switch {
	case c.editing:
		label, v := sg(c.inputLabel(), fg(cYellow).Bold(true)), m.input.View()
		if c.inputErr == "" {
			return paint(m.w, nil, label, sgRaw(v, lipgloss.NewStyle()))
		}
		// 去掉输入框末尾填充的空格，报错才能显示在同一行右侧
		v = ansi.Truncate(v, textWidth(strings.TrimRight(ansi.Strip(v), " "))+1, "")
		return rightAlign(m.w, nil, []seg{label, sgRaw(v, lipgloss.NewStyle())}, []seg{sg(icons.cross+" "+c.inputErr+" ", fg(cRed))})
	case m.msg != "" && time.Since(m.msgAt) < 6*time.Second:
		icon, col := "ℹ", cMuted
		switch m.msgLevel {
		case lvOK:
			icon, col = icons.check, cGreen
		case lvErr:
			icon, col = icons.cross, cRed
		}
		return paint(m.w, nil, sg(" "+icon+" ", fg(col).Bold(true)), sg(m.msg, fg(col)))
	case c.inRepo:
		return paint(m.w, nil, sg("  "+i18n.T("仓库级的值优先于全局 · 把值清空再保存 = 删除这一层的配置"), fg(cFaint)))
	}
	return paint(m.w, nil, sg("  "+i18n.T("把值清空再保存 = 删除全局的这项配置"), fg(cFaint)))
}

func (m Model) cfgHeaderStatus() string {
	switch {
	case m.cfg.loadErr != "":
		return i18n.T("读取失败")
	case !m.cfg.inRepo:
		return i18n.T("这里不是 Git 仓库，只有全局配置")
	case len(m.cfg.remotes) == 0:
		return i18n.T("没有远程")
	}
	return i18n.Tf("%d 个远程", len(m.cfg.remotes))
}

func (m Model) cfgTitleLine(key string) string {
	title := i18n.T("远程")
	switch key {
	case "user.name":
		title = i18n.T("用户名")
	case "user.email":
		title = i18n.T("邮箱")
	}
	left := []seg{sg("  "+title, fg(cYellow).Bold(true)), sg("  "+key, fg(cFaint))}
	var right []seg
	switch id := m.cfg.identity(key); {
	case m.cfg.loadErr != "":
		right = []seg{sg(i18n.T("读取失败")+" ", fg(cRed))}
	case key == "remote":
	case id.Source == gitx.SourceOther:
		right = []seg{sg(i18n.T("生效值来自其他配置："), fg(cFaint)), sg(id.Effective+" ", fg(cGreen).Bold(true))}
	case id.Source != gitx.SourceNone:
	case m.cfg.inRepo:
		right = []seg{sg(i18n.T("两层都没设置")+" ", fg(cYellow))}
	default:
		right = []seg{sg(i18n.T("没有设置")+" ", fg(cYellow))}
	}
	return rightAlign(m.w, nil, left, right)
}

// cfgLabelW 是这一屏实际画出的层名里最宽的那个。
func (m Model) cfgLabelW() int {
	w := lipgloss.Width(i18n.T("全局"))
	if m.cfg.inRepo {
		w = max(w, lipgloss.Width(i18n.T("仓库级")))
	}
	return w
}

func (m Model) cfgIdentityLine(r cfgRow, sel bool) string {
	if m.cfg.loadErr != "" {
		labelW := m.cfgLabelW()
		pad := strings.Repeat(" ", labelW-lipgloss.Width(cfgLayer(r.scope)))
		var bg lipgloss.TerminalColor
		if sel {
			bg = cSel
		}
		return paint(m.w, bg, sg("     "+cfgLayer(r.scope)+pad, fg(cMuted)))
	}
	id := m.cfg.identity(r.key)
	val, effective, overridden := id.Global, id.Source == gitx.SourceGlobal, id.Source == gitx.SourceLocal && id.Global != ""
	if r.scope == gitx.ScopeLocal {
		val, effective, overridden = id.Local, id.Source == gitx.SourceLocal, false
	}
	var bg lipgloss.TerminalColor
	if sel {
		bg = cSel
	}
	dot := "   "
	if effective {
		dot = " ● "
	}
	value := sg(i18n.T("（未设置）"), fg(cFaint))
	if val != "" {
		st := fg(cText)
		if effective {
			st = fg(cGreen)
		}
		if effective || sel {
			st = st.Bold(true)
		}
		value = sg(val, st)
	}
	var right []seg
	switch {
	case effective:
		right = []seg{sg(i18n.T("生效")+" ", fg(cGreen))}
	case overridden:
		right = []seg{sg(i18n.T("已被仓库级覆盖")+" ", fg(cFaint))}
	case id.Source == gitx.SourceOther && val != "":
		right = []seg{sg(i18n.T("已被其他配置覆盖")+" ", fg(cFaint))}
	}
	labelW := m.cfgLabelW()
	left := []seg{sg(dot, fg(cGreen)), sg("  "+cfgLayer(r.scope)+strings.Repeat(" ", labelW-lipgloss.Width(cfgLayer(r.scope))), fg(cMuted)), sg("  ", lipgloss.NewStyle()), value}
	return rightAlign(m.w, bg, left, right)
}

func (m Model) cfgRemoteLine(r cfgRow, pad int, sel bool) string {
	var bg lipgloss.TerminalColor
	name := fg(cPurple)
	if sel {
		bg, name = cSel, name.Bold(true)
	}
	gap := strings.Repeat(" ", pad-lipgloss.Width(r.remote.Name))
	return paint(m.w, bg, sg("     ", lipgloss.NewStyle()), sg(r.remote.Name+gap, name), sg(r.remote.URL, fg(cText)))
}

func cfgStatusColor(c cfgState) lipgloss.TerminalColor {
	if c.loadErr != "" {
		return cRed
	}
	return cYellow
}

func (m Model) viewConfig() string {
	c := m.cfg
	lines := make([]string, 0, m.h)
	title, status := " "+i18n.T("git 配置")+" ", m.cfgHeaderStatus()+" "
	lines = append(lines, rightAlign(m.w, cBar,
		[]seg{sg(title, lipgloss.NewStyle().Background(cAccent).Foreground(cOnPill).Bold(true)), sg("  "+homeShort(m.configDir()), fg(cMuted))},
		[]seg{sg(status, fg(cfgStatusColor(c)))}),
		paint(m.w, nil, sg("  "+m.cfgHint(), fg(cFaint))))

	pad := 0
	for _, r := range c.remotes {
		pad = max(pad, lipgloss.Width(r.Name)+2)
	}
	for i := c.offset; i < c.offset+m.cfgListH() && i < len(c.rows); i++ {
		r := c.rows[i]
		sel := i == c.cursor && !(c.editing && (c.remoteOp == cfgOpAddName || c.remoteOp == cfgOpAddURL))
		switch r.kind {
		case cfgTitle:
			lines = append(lines, m.cfgTitleLine(r.key))
		case cfgIdentity:
			lines = append(lines, m.cfgIdentityLine(r, sel))
		case cfgRemote:
			lines = append(lines, m.cfgRemoteLine(r, pad, sel))
		case cfgNoRemote:
			lines = append(lines, paint(m.w, nil, sg("     "+i18n.T("（没有远程，按 a 新增）"), fg(cFaint))))
		}
	}
	for len(lines) < m.h-2 {
		lines = append(lines, strings.Repeat(" ", m.w))
	}
	lines = lines[:m.h-2]
	lines = append(lines, renderButtons(m.w, m.configButtons()), m.cfgLastLine())
	return strings.Join(lines, "\n")
}
