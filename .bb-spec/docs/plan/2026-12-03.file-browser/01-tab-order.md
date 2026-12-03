---
name: tab-order
description: 新增文件标签并排第一、启动默认显示，按键 1/2/3 与 Tab 循环、帮助页和 layout.json 跟着调整
---
# 三个标签页：文件 / 变更 / 图谱

## 目标
标签栏变成「文件」「变更」「图谱」三个标签，启动默认在文件页；此 plan 只搭好标签骨架，文件页内容由后续 plan 填充（本 plan 完成时文件页左右两栏可以是空的）。

## 业务规则（来源：PRD browse-and-view）
- 标签栏从左到右是「文件」「变更」「图谱」；按 `1` `2` `3` 分别切到文件、变更、图谱；`Tab` 在三页之间依次循环（文件→变更→图谱→文件）。
- 在 Git 仓库里启动后默认显示文件页。
- 在文件页或变更页按 `b`，状态栏显示「ℹ 切换分支请到图谱页（按 3）」；图谱页按 `b` 照旧打开切换分支面板。
- 文件页的分隔线比例和其它页一样各自记住，下次启动沿用；拖动、`<` `>` `=` 调整的做法相同。
- 帮助页（`?`）分「通用」「文件」「变更」「图谱与分支」「鼠标」五组：
  - 「通用」第一行「Tab / 1 2 3　切换 文件 / 变更 / 图谱」，并含「t　切换工作区（git worktree），不会执行 git switch」；「变更」组里没有 `t` 这一行。
  - 「文件」组：「回车 / ← →　折叠 / 展开目录；在文件上按 ← 回到所在目录」「m　打开当前行的操作菜单（和右键一样）」。
  - 「鼠标」组：「点文件　文件页查看内容；变更页查看 diff，点右侧 + / - 暂存或取消」；「右键文件　文件页：复制路径；变更页：暂存 / 取消暂存、放弃改动、复制路径」；「点右上角「工作区 ▾」　文件页和变更页，有多个工作区（git worktree）时切换，不会执行 git switch」。
- 新增的每条界面文字在 zh-TW、en、ja、ko 四个翻译表里都有翻译（简体中文是原文）。
- 启动目录不是 Git 仓库、也没选中子仓库时，界面保持现状（显示「这里还不是 Git 仓库」）。

## 涉及文件
- internal/ui/model.go — 修改
- internal/ui/update.go — 修改
- internal/ui/view.go — 修改
- internal/ui/split.go — 修改
- internal/ui/repos.go — 修改
- internal/ui/worktree_test.go — 修改（第 63 行断言"切工作区后停在变更页"保持成立：这个测试从变更页切换，行为不变；若测试初始 tab 依赖零值，改为显式设成 tabChanges）
- internal/i18n/catalog_en.go、catalog_ja.go、catalog_ko.go、catalog_zh_tw.go — 修改

## 成品定义
`<os.UserConfigDir()>/gitpane/layout.json` 新增顶层键 `"files"`，值的格式和已有的 `"changes"` `"graph"` 相同。完整格式：

```json
{
  "files":   { "wide": 0.4, "stack": 0.5 },
  "changes": { "wide": 0.4, "stack": 0.5 },
  "graph":   { "wide": 0.45, "stack": 0 },
  "detail":  { "wrap": true }
}
```
- `wide` / `stack`：左右布局 / 上下布局时列表所占比例，0.1~0.9 有效，0 或缺失表示用默认值。
- 旧版本写的文件没有 `"files"` 键时，文件页用默认比例；旧版本读到 `"files"` 键会忽略。
- 读写顺序按 `tabNames`：`[numTabs]string{"files", "changes", "graph"}`。

## 函数清单
### internal/ui/model.go
| 函数名 | 职责 |
|---|---|
| tab 常量 | 新增 `tabFiles` 放在 iota 第一个，顺序为 tabFiles、tabChanges、tabGraph、numTabs；零值即文件页，启动默认显示它 |
| `Model` 字段 `cursor` / `offset` | 从 `[3]int` 改为 `[numTabs]int` |
| `detailTarget` / `itemCount` / `refreshCmd` 等按 tab switch 的函数 | 为 tabFiles 加分支，本 plan 先返回空（无详情、0 行、不额外拉数据） |
### internal/ui/repos.go
| 函数名 | 职责 |
|---|---|
| 切换子仓库时重置光标的语句（repos.go:128） | 改用 `[numTabs]int{}` |
### internal/ui/update.go
| 函数名 | 职责 |
|---|---|
| 按键处理里 `"1"` `"2"` `"3"` / `tab` 分支 | 1→tabFiles、2→tabChanges、3→tabGraph；Tab 用 `(m.tab+1)%numTabs` |
| 按键处理里 `"b"` 分支 | 非图谱页提示文案改成「切换分支请到图谱页（按 3）」 |
| 标签栏点击（按钮 id 是 tab 下标字符） | 三个标签都能点中 |
### internal/ui/view.go
| 函数名 | 职责 |
|---|---|
| `tabButtons` / `viewTabs` | 生成三个标签，文案「文件」「变更 N」「图谱」 |
| `viewHelp` | 按上面的五组重排帮助内容 |
### internal/ui/split.go
| 函数名 | 职责 |
|---|---|
| `tabNames` | 改为 `{"files", "changes", "graph"}` |
### internal/i18n/catalog_*.go
| 函数名 | 职责 |
|---|---|
| 各语言 `register` 的 map | 加新文案的翻译，删掉不再被使用的旧文案（如「切换分支请到图谱页（按 2）」、旧帮助行） |

## 协作关系
按键 / 点击 → `switchTab` → `m.tab`；`View` 与 `handleMouse` 共用 `geom()`，标签按钮的 id 下标要和 tab 常量一致。`loadLayout` / `saveLayout` 遍历 `tabNames` 读写 layout.json。

## 验证方式
- 测试入口：`ui.New(dir, Options{})` 构造 Model，`Update(tea.KeyMsg{...})` 驱动，`View()` 取渲染文本（ansi.Strip 后断言）；`go test ./internal/i18n/`。
- 测试输入：临时 git 仓库目录；按键 `1` `2` `3` `tab` `b` `?`；XDG_CONFIG_HOME 指向临时目录，预先写入不含 `"files"` 键的 layout.json。
- 预期结果：
- [ ] 启动后 `m.tab` 是文件页，标签栏文本依次含「文件」「变更」「图谱」
- [ ] 按 `1` `2` `3` 各到文件、变更、图谱；从文件页连按 3 次 `Tab` 依次到变更、图谱、文件
- [ ] 在文件页、变更页按 `b`，状态栏含「切换分支请到图谱页（按 3）」
- [ ] 旧 layout.json 没有 `"files"` 键时能正常启动；调整文件页比例后保存，文件里出现 `"files"` 键，重新加载后比例一致
- [ ] 帮助页文本含五个组标题，「通用」组第一项是「Tab / 1 2 3」，「变更」组里没有 `t`
- [ ] `go test ./internal/i18n/` 通过（不漏翻、无多余条目）
