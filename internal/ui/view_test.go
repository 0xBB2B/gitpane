package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/0xBB2B/gitpane/internal/i18n"
)

func helpRows(t *testing.T) []string {
	t.Helper()
	m := newTestModel(t)
	m.h = 100
	var rows []string
	for _, l := range strings.Split(ansi.Strip(m.viewHelp()), "\n") {
		rows = append(rows, strings.TrimRight(l, " "))
	}
	return rows
}

// helpSection 返回标题行之后、下一个组标题（缩进 2 格）之前的行。
func helpSection(rows []string, title string) []string {
	start := -1
	for i, r := range rows {
		if r == "  "+title {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return nil
	}
	end := len(rows)
	for i := start; i < len(rows); i++ {
		if strings.HasPrefix(rows[i], "  ") && !strings.HasPrefix(rows[i], "   ") {
			end = i
			break
		}
	}
	var out []string
	for _, r := range rows[start:end] {
		if strings.TrimSpace(r) != "" {
			out = append(out, r)
		}
	}
	return out
}

func TestHelpSections(t *testing.T) {
	rows := helpRows(t)
	for _, title := range []string{"通用", "文件", "变更", "图谱与分支", "鼠标"} {
		t.Run(title, func(t *testing.T) {
			if len(helpSection(rows, title)) == 0 {
				t.Fatalf("帮助页缺少组 %q", title)
			}
		})
	}
}

func TestHelpGeneralSection(t *testing.T) {
	sec := helpSection(helpRows(t), "通用")
	if len(sec) == 0 {
		t.Fatal("找不到「通用」组")
	}
	if !strings.Contains(sec[0], "Tab / 1 2 3") || !strings.Contains(sec[0], "切换 图谱 / 变更 / 文件") {
		t.Fatalf("「通用」第一行应是 Tab / 1 2 3 切换 图谱 / 变更 / 文件：%q", sec[0])
	}
	if !strings.Contains(strings.Join(sec, "\n"), "切换工作区（git worktree），不会执行 git switch") {
		t.Fatal("「通用」组应含 t 切换工作区一行")
	}
}

func TestHelpGeneralFirstRowTranslations(t *testing.T) {
	tests := []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.ZhTW, "切換 圖譜 / 變更 / 檔案"},
		{i18n.En, "Switch between Graph / Changes / Files"},
		{i18n.Ja, "グラフ / 変更 / ファイルを切り替え"},
		{i18n.Ko, "그래프 / 변경 / 파일 전환"},
	}
	for _, tt := range tests {
		t.Run(string(tt.lang), func(t *testing.T) {
			i18n.Set(tt.lang)
			t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
			m := newTestModel(t)
			m.h = 100
			var first string
			for _, l := range strings.Split(ansi.Strip(m.viewHelp()), "\n") {
				if strings.Contains(l, "Tab / 1 2 3") {
					first = l
					break
				}
			}
			if !strings.Contains(first, tt.want) {
				t.Fatalf("Tab / 1 2 3 一行应含 %q：%q", tt.want, first)
			}
		})
	}
}

func TestHelpGroupOrder(t *testing.T) {
	rows := helpRows(t)
	at := map[string]int{}
	for i, r := range rows {
		at[r] = i
	}
	prev := -1
	for _, title := range []string{"通用", "文件", "变更", "图谱与分支", "鼠标"} {
		i, ok := at["  "+title]
		if !ok || i <= prev {
			t.Fatalf("分组顺序应为 通用、文件、变更、图谱与分支、鼠标，%q 位置 %d（前一组 %d）", title, i, prev)
		}
		prev = i
	}
}

func TestHelpChangesSectionHasNoWorktreeKey(t *testing.T) {
	sec := helpSection(helpRows(t), "变更")
	if len(sec) == 0 {
		t.Fatal("找不到「变更」组")
	}
	for _, row := range sec {
		if strings.HasPrefix(strings.TrimSpace(row), "t ") || strings.Contains(row, "git worktree") {
			t.Fatalf("「变更」组不应有 t 一行：%q", row)
		}
	}
}

func TestHelpFileAndMouseRows(t *testing.T) {
	rows := helpRows(t)
	file := strings.Join(helpSection(rows, "文件"), "\n")
	mouse := strings.Join(helpSection(rows, "鼠标"), "\n")
	tests := []struct {
		name, sec, want string
	}{
		{"文件组折叠展开", file, "折叠 / 展开目录；在文件上按 ← 回到所在目录"},
		{"文件组操作菜单", file, "打开当前行的操作菜单（和右键一样）"},
		{"鼠标点文件", mouse, "文件页查看内容；变更页查看 diff，点右侧 + / - 暂存或取消"},
		{"鼠标右键文件", mouse, "文件页：复制路径；变更页：暂存 / 取消暂存、放弃改动、复制路径"},
		{"鼠标工作区", mouse, "文件页和变更页，有多个工作区（git worktree）时切换，不会执行 git switch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(tt.sec, tt.want) {
				t.Fatalf("缺少 %q", tt.want)
			}
		})
	}
}

func TestHelpGeneralWorktreeRowAfterRefresh(t *testing.T) {
	sec := helpSection(helpRows(t), "通用")
	refresh := -1
	for i, r := range sec {
		if strings.Contains(r, "立即刷新（平时每 2 秒自动刷新）") {
			refresh = i
		}
	}
	if refresh < 0 || refresh+1 >= len(sec) {
		t.Fatalf("「通用」组应有 r 立即刷新一行且其后还有行：%v", sec)
	}
	if !strings.Contains(sec[refresh+1], "切换工作区（git worktree），不会执行 git switch") {
		t.Fatalf("t 一行应紧跟在 r 一行之后：%q", sec[refresh+1])
	}
}

func TestHelpChangesSectionFoldRow(t *testing.T) {
	sec := strings.Join(helpSection(helpRows(t), "变更"), "\n")
	for _, want := range []string{"回车 / ← →", "折叠 / 展开目录；在文件上按 ← 回到所在目录"} {
		if !strings.Contains(sec, want) {
			t.Fatalf("「变更」组缺少 %q", want)
		}
	}
}

type helpLine struct {
	key       string
	keyStart  int
	keyEnd    int
	descStart int
	desc      string
}

// helpGroups 按显示列解析帮助页：按键块是带 surface 底色的那段字符，说明从按键块之后第一个非空格字符开始。
func helpGroups(t *testing.T, lang i18n.Lang, w, h int) map[string][]helpLine {
	t.Helper()
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	defer lipgloss.SetHasDarkBackground(lipgloss.HasDarkBackground())
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	i18n.Set(lang)
	t.Cleanup(func() { i18n.Set(i18n.ZhCN) })

	kbdStyle := strings.SplitN(perChar(lipgloss.NewStyle().Background(cSurface).Foreground(cAccent).Bold(true).Render("x"))[0], "=", 2)[1]
	m := newTestModel(t)
	m.w, m.h = w, h
	out := map[string][]helpLine{}
	group := ""
	for _, raw := range strings.Split(m.viewHelp(), "\n") {
		plain := strings.TrimRight(ansi.Strip(raw), " ")
		if plain == "" {
			group = ""
			continue
		}
		if strings.HasPrefix(plain, "  ") && !strings.HasPrefix(plain, "   ") {
			group = strings.TrimSpace(plain)
			continue
		}
		if group == "" || !strings.HasPrefix(plain, "    ") {
			continue
		}
		hl := helpLine{keyStart: -1}
		col := 0
		var key, desc strings.Builder
		for _, c := range perChar(raw) {
			i := strings.LastIndex(c, "=")
			ch, style := c[:i], c[i+1:]
			w := ansi.StringWidth(ch)
			switch {
			case style == kbdStyle:
				if hl.keyStart < 0 {
					hl.keyStart = col
				}
				key.WriteString(ch)
				hl.keyEnd = col + w
			case hl.keyStart >= 0 && hl.descStart == 0 && ch != " ":
				hl.descStart = col
			}
			if hl.descStart > 0 {
				desc.WriteString(ch)
			}
			col += w
		}
		hl.key = strings.TrimSpace(key.String())
		hl.desc = strings.TrimRight(desc.String(), " ")
		if hl.keyStart < 0 {
			t.Fatalf("%s 组解析不出按键：%q", group, plain)
		}
		out[group] = append(out[group], hl)
	}
	return out
}

var helpGroupTitles = []string{"通用", "文件", "变更", "图谱与分支", "鼠标"}

func TestHelpOpensRowRightAfterWorktreeRow(t *testing.T) {
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			general := g[i18n.T("通用")]
			ti := -1
			for i, l := range general {
				if l.key == "t" {
					ti = i
				}
			}
			if ti < 0 || ti+1 >= len(general) || general[ti+1].key != "o" {
				t.Fatalf("通用组里 t 行的下一行应是 o 行：%+v", general)
			}
			for _, l := range g[i18n.T("图谱与分支")] {
				if l.key == "o" {
					t.Fatal("图谱与分支组不应再有 o")
				}
			}
		})
	}
}

func TestHelpDescriptionsShareColumnPerGroup(t *testing.T) {
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			for _, title := range helpGroupTitles {
				rows := g[i18n.T(title)]
				if len(rows) == 0 {
					t.Fatalf("缺少组 %q", title)
				}
				for _, r := range rows[1:] {
					if r.descStart-r.keyStart != rows[0].descStart-rows[0].keyStart {
						t.Fatalf("%s 组说明起始列不一致：%q 在按键起第 %d 列，%q 在第 %d 列", title,
							rows[0].key, rows[0].descStart-rows[0].keyStart, r.key, r.descStart-r.keyStart)
					}
				}
			}
		})
	}
}

func TestHelpDescriptionColumnIsMaxOf16AndWidestKeyPlusOne(t *testing.T) {
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			for _, title := range helpGroupTitles {
				rows := g[i18n.T(title)]
				widest := 0
				for _, r := range rows {
					widest = max(widest, r.keyEnd-r.keyStart)
				}
				want := max(16, widest+1)
				for _, r := range rows {
					if got := r.descStart - r.keyStart; got != want {
						t.Fatalf("%s 组 %q 的说明应在按键起第 %d 列（最宽按键块 %d 列），实际第 %d 列", title, r.key, want, widest, got)
					}
				}
			}
		})
	}
	t.Run("zh-CN 鼠标组靠右、通用组仍是 16", func(t *testing.T) {
		g := helpGroups(t, i18n.ZhCN, 160, 60)
		if got := g["鼠标"][0].descStart - g["鼠标"][0].keyStart; got != 25 {
			t.Fatalf("鼠标组说明应在按键起第 25 列，实际 %d", got)
		}
		if got := g["通用"][0].descStart - g["通用"][0].keyStart; got != 16 {
			t.Fatalf("通用组说明应在按键起第 16 列，实际 %d", got)
		}
	})
}

func TestHelpNarrowWindowsStayWithinWidth(t *testing.T) {
	for _, lang := range i18n.All {
		for _, w := range []int{24, 40, 60, 80} {
			t.Run(fmt.Sprintf("%s/宽%d", lang, w), func(t *testing.T) {
				i18n.Set(lang)
				t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
				m := newTestModel(t)
				m.w, m.h = w, 60
				for _, l := range strings.Split(ansi.Strip(m.viewHelp()), "\n") {
					if got := ansi.StringWidth(l); got > w {
						t.Fatalf("行宽 %d 超过窗口宽度 %d：%q", got, w, l)
					}
				}
			})
		}
	}
}

func TestHelpNarrowWindowsKeepKeyBlocksIntact(t *testing.T) {
	for _, lang := range i18n.All {
		for _, w := range []int{24, 40, 60, 80} {
			t.Run(fmt.Sprintf("%s/宽%d", lang, w), func(t *testing.T) {
				g := helpGroups(t, lang, w, 60)
				want := map[string][]string{
					"通用":    {"Tab / 1 2 3", "j k ↑ ↓", "t", "o", "?"},
					"变更":    {"a  u"},
					"图谱与分支": {"b", "p  P  f"},
				}
				for _, r := range g[i18n.T("鼠标")] {
					if w >= 60 && strings.HasSuffix(r.key, "…") {
						t.Fatalf("宽 %d 时鼠标组按键不应被截断：%q", w, r.key)
					}
				}
				for title, keys := range want {
					rows := g[i18n.T(title)]
					have := map[string]bool{}
					for _, r := range rows {
						have[r.key] = true
					}
					for _, k := range keys {
						if !have[k] {
							t.Fatalf("%s 组的按键 %q 应完整显示：%+v", title, k, rows)
						}
					}
				}
			})
		}
	}
}

func TestHelpEnglishMouseDescriptionsTruncatedWithEllipsisAt80(t *testing.T) {
	i18n.Set(i18n.En)
	t.Cleanup(func() { i18n.Set(i18n.ZhCN) })
	m := newTestModel(t)
	m.w, m.h = 80, 60
	var rows []string
	for _, l := range strings.Split(ansi.Strip(m.viewHelp()), "\n") {
		rows = append(rows, strings.TrimRight(l, " "))
	}
	mouse := helpSection(rows, "Mouse")
	if len(mouse) == 0 {
		t.Fatalf("找不到 Mouse 组：%q", rows)
	}
	n := 0
	for _, r := range mouse {
		if strings.HasSuffix(r, "…") {
			n++
		}
		if ansi.StringWidth(r) > 80 {
			t.Fatalf("行宽超过 80：%q", r)
		}
	}
	if n == 0 {
		t.Fatalf("80 列下英文鼠标组应有说明被截断成 …：\n%s", strings.Join(mouse, "\n"))
	}
}

func TestHelpKeyNamesAtMost22Columns(t *testing.T) {
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			for _, title := range helpGroupTitles {
				for _, r := range g[i18n.T(title)] {
					if got := ansi.StringWidth(r.key); got > 22 {
						t.Fatalf("%s 组按键名 %q 宽 %d，应不超过 22", title, r.key, got)
					}
				}
			}
		})
	}
}

func TestHelpMouseDescriptionsStartAtColumn25(t *testing.T) {
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			for _, r := range g[i18n.T("鼠标")] {
				if got := r.descStart - r.keyStart; got != 25 {
					t.Fatalf("鼠标组 %q 的说明应在按键起第 25 列，实际 %d", r.key, got)
				}
			}
		})
	}
}

func TestHelpMouseKeyNamesAndDescriptions(t *testing.T) {
	zhDescs := []string{
		"文件页查看内容；变更页查看 diff，点右侧 + / - 暂存或取消",
		"文件页：复制路径；变更页：暂存 / 取消暂存、放弃改动、复制路径",
		"切换到分支或这个提交、打标签、复制哈希 / 提交信息",
		"和右键一样，打开选中那一行的操作菜单（终端不传右键时用）",
		"折叠；分组右侧按钮批量操作",
		"标签栏右侧，一键折叠 / 展开所有目录",
		"打开分支切换面板，会执行 git switch（图谱页底部）",
		"选择图谱要显示哪些分支（只改变显示，不切换分支）",
		"展开 / 折叠该文件的改动",
		"列表上滚列表，详情上滚详情",
		"调整左右 / 上下比例（每个标签页单独记住）",
		"松开即复制；只选起点所在的那一栏，复制代码时自动去掉行号",
		"用终端自带的选择（iTerm2 按住 Option，macOS 终端按住 Fn）",
		"切换仓库（子仓库模式，也可以按 o）",
		"文件页和变更页，有多个工作区（git worktree）时切换，不会执行 git switch",
	}
	newKeys := map[i18n.Lang]map[int]string{
		i18n.En: {8: "Click “All branches ▾”", 9: "Click a commit's file", 14: "Click the repo name", 15: "Click “Worktree ▾”"},
		i18n.Ja: {1: "ファイル", 4: "「その他」", 5: "フォルダ / グループ", 6: "「すべて折りたたむ」", 7: "「ブランチ切替」", 8: "「すべてのブランチ ▾」", 9: "コミット内のファイル名", 14: "リポジトリ名", 15: "「ワークツリー ▾」"},
		i18n.Ko: {6: "「모두 접기」 클릭", 8: "「모든 브랜치 ▾」 클릭", 9: "커밋의 파일 이름 클릭", 14: "저장소 이름 클릭", 15: "「작업 트리 ▾」 클릭"},
	}
	for _, lang := range i18n.All {
		t.Run(string(lang), func(t *testing.T) {
			g := helpGroups(t, lang, 160, 60)
			rows := g[i18n.T("鼠标")]
			if len(rows) != len(zhDescs) {
				t.Fatalf("鼠标组应有 %d 项，实际 %d", len(zhDescs), len(rows))
			}
			for i, r := range rows {
				if want := i18n.T(zhDescs[i]); r.desc != want {
					t.Fatalf("鼠标组第 %d 项说明应不变：want %q got %q", i+1, want, r.desc)
				}
			}
			for n, want := range newKeys[lang] {
				if got := rows[n-1].key; got != want {
					t.Fatalf("鼠标组第 %d 项按键名应是 %q，实际 %q", n, want, got)
				}
			}
		})
	}
}

func tabBarRaw(m Model) string { return strings.Split(m.View(), "\n")[1] }

func bgParams(c lipgloss.TerminalColor) string {
	return strings.SplitN(perChar(lipgloss.NewStyle().Background(c).Render("x"))[0], "=", 2)[1]
}

func TestTabBarActiveTabStyle(t *testing.T) {
	trueColor(t)
	f := newFilesModel(t, false)
	labels := map[string]string{"1": "图谱", "2": "变更", "3": "文件"}
	for k, active := range labels {
		t.Run(active, func(t *testing.T) {
			m := key(f.m, runes(k))
			bar := tabBarRaw(m)
			for _, name := range labels {
				got := styleAt(t, bar, name)
				if name != active {
					if hasParams(got, "1") || strings.Contains(got, "48;") || hasParams(got, colorParams(cAccent)) {
						t.Errorf("非当前标签 %q 不应有粗体、底色或蓝色：%q", name, got)
					}
					continue
				}
				for _, want := range []string{colorParams(cAccent), bgParams(cSurface), "1"} {
					if !hasParams(got, want) {
						t.Errorf("当前标签 %q 应是蓝色粗体带底色，缺 %q：%q", name, want, got)
					}
				}
			}
		})
	}
}

func TestTabBarInactiveTabMutedAndChangeCountYellow(t *testing.T) {
	trueColor(t)
	f := newFilesModel(t, false)
	labels := map[string]string{"1": "图谱", "2": "变更", "3": "文件"}
	for k, active := range labels {
		t.Run(active, func(t *testing.T) {
			bar := tabBarRaw(key(f.m, runes(k)))
			for _, name := range labels {
				if name == active {
					continue
				}
				if got := styleAt(t, bar, name); !hasParams(got, colorParams(cMuted)) {
					t.Errorf("非当前标签 %q 应是 muted 灰色，缺 %q：%q", name, colorParams(cMuted), got)
				}
			}
			m := regexp.MustCompile(`变更 (\d+)`).FindStringSubmatch(ansi.Strip(bar))
			if m == nil {
				t.Fatalf("前提：标签栏应显示变更数量：%q", ansi.Strip(bar))
			}
			if got := styleAt(t, bar, m[1]); !hasParams(got, colorParams(cYellow)) {
				t.Errorf("变更数量 %s 应是黄色，缺 %q：%q", m[1], colorParams(cYellow), got)
			}
		})
	}
}
