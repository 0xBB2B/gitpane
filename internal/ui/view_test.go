package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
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
	if !strings.Contains(sec[0], "Tab / 1 2 3") || !strings.Contains(sec[0], "切换 文件 / 变更 / 图谱") {
		t.Fatalf("「通用」第一行应是 Tab / 1 2 3 切换 文件 / 变更 / 图谱：%q", sec[0])
	}
	if !strings.Contains(strings.Join(sec, "\n"), "切换工作区（git worktree），不会执行 git switch") {
		t.Fatal("「通用」组应含 t 切换工作区一行")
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
