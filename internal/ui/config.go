package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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

type cfgState struct {
	open, inRepo, editing bool
	gen                   int // 每次发起读取加 1，用来丢弃过期的读取结果
	cursor, offset        int
	rows                  []cfgRow
	edit                  cfgRow
	name, email           gitx.Identity
	remotes               []gitx.Remote
}

// cfgLoadedMsg 是读取完成的结果；保存之后的重新读取也走这条消息，ok 和 saveErr 是保存的结果。
type cfgLoadedMsg struct {
	gen         int
	name, email gitx.Identity
	remotes     []gitx.Remote
	err         error
	ok          string
	saveErr     error
}

// configDir 是读写 git 配置用的目录：在仓库里是仓库根，不在仓库里是启动目录。
func (m Model) configDir() string {
	if m.repo != nil {
		return m.repo.Root
	}
	return m.dir
}

func (m *Model) openConfig() tea.Cmd {
	m.cfg = cfgState{open: true, inRepo: m.repo != nil, gen: m.cfg.gen}
	m.buildConfigRows()
	return m.loadConfigCmd(nil)
}

func (m *Model) closeConfig() {
	m.endConfigEdit()
	m.cfg = cfgState{gen: m.cfg.gen}
}

// loadConfigCmd 异步读取身份和远程；save 非空时先执行它（保存），再读取。
func (m *Model) loadConfigCmd(save func() (string, error)) tea.Cmd {
	m.cfg.gen++
	gen, dir, repo := m.cfg.gen, m.configDir(), m.repo
	return func() tea.Msg {
		msg := cfgLoadedMsg{gen: gen}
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
	if m.cfg.open && msg.gen == m.cfg.gen {
		if msg.err != nil {
			m.setMsg(lvErr, gitx.Describe(msg.err))
		} else {
			m.cfg.name, m.cfg.email, m.cfg.remotes = msg.name, msg.email, msg.remotes
			m.buildConfigRows()
		}
	}
	switch {
	case msg.saveErr != nil:
		m.setMsg(lvErr, gitx.Describe(msg.saveErr))
	case msg.ok != "":
		m.setMsg(lvOK, msg.ok)
	}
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
		if len(c.remotes) == 0 {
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
		case "enter":
			cmd := m.saveConfigEdit()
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
		m.closeConfig()
	case "esc", "q", "C":
		m.closeConfig()
	case "j", "down":
		m.cfgMove(1)
	case "k", "up":
		m.cfgMove(-1)
	case "enter":
		cmd := m.beginConfigEdit()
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
				cmd := m.beginConfigEdit()
				return m, cmd
			case "cfgSave":
				cmd := m.saveConfigEdit()
				return m, cmd
			case "cfgCancel":
				m.endConfigEdit()
			case "cfgBack":
				m.closeConfig()
			}
		}
		return m, nil
	}
	i := m.cfg.offset + ev.Y - 2
	if m.cfg.editing || ev.Y < 2 || ev.Y >= m.h-2 || i >= len(m.cfg.rows) || !m.cfg.rows[i].selectable() {
		return m, nil
	}
	m.cfg.cursor = i
	m.cfgClamp()
	return m, nil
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
	c.editing, c.edit = true, r
	m.input.SetValue(val)
	m.input.CursorEnd()
	m.input.Placeholder = i18n.Tf("已清空：回车后删除%s的 %s", cfgLayer(r.scope), r.key)
	m.input.Width = m.cfgInputWidth()
	return m.input.Focus()
}

func (m Model) cfgInputWidth() int {
	return max(10, m.w-lipgloss.Width(cfgInputLabel(m.cfg.edit))-2)
}

func (m *Model) endConfigEdit() {
	if !m.cfg.editing {
		return
	}
	m.cfg.editing = false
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
	})
}

// ---------------------------------------------------------------- 渲染

func (m Model) configButtons() []button {
	c := m.cfg
	if c.editing {
		save := i18n.T("保存到全局")
		if c.edit.scope == gitx.ScopeLocal {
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

func cfgInputLabel(r cfgRow) string {
	return " " + r.key + " · " + cfgLayer(r.scope) + " "
}

func (m Model) cfgHint() string {
	switch {
	case m.cfg.editing:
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
		return paint(m.w, nil, sg(cfgInputLabel(c.edit), fg(cYellow).Bold(true)), sgRaw(m.input.View(), lipgloss.NewStyle()))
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
	if key == "remote" {
		return paint(m.w, nil, left...)
	}
	var right []seg
	switch id := m.cfg.identity(key); {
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

func (m Model) cfgIdentityLine(r cfgRow, sel bool) string {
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
	labelW := max(lipgloss.Width(i18n.T("仓库级")), lipgloss.Width(i18n.T("全局")))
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

func (m Model) viewConfig() string {
	c := m.cfg
	lines := make([]string, 0, m.h)
	title, status := " "+i18n.T("git 配置")+" ", m.cfgHeaderStatus()+" "
	lines = append(lines, rightAlign(m.w, cBar,
		[]seg{sg(title, lipgloss.NewStyle().Background(cAccent).Foreground(cOnPill).Bold(true)), sg("  "+homeShort(m.configDir()), fg(cMuted))},
		[]seg{sg(status, fg(cYellow))}),
		paint(m.w, nil, sg("  "+m.cfgHint(), fg(cFaint))))

	pad := 0
	for _, r := range c.remotes {
		pad = max(pad, lipgloss.Width(r.Name)+2)
	}
	for i := c.offset; i < c.offset+m.cfgListH() && i < len(c.rows); i++ {
		r, sel := c.rows[i], i == c.cursor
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
