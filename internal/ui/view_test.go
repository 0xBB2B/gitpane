package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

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
