---
name: 01-tab-order
description: 标签枚举改成 图谱/变更/文件，按键 1/2/3、Tab、启动页、提示和帮助文案跟着改
---
# 标签顺序与按键

## 目标
gitpane 启动打开图谱页，标签栏从左到右是「图谱」「变更 N」「文件」，按 1/2/3 和 Tab 都跟着这个位置走。

## 业务规则（来源：PRD 2026-12-04.tab-order-highlight / 01-tab-order）
- C1 标签栏第 2 行从左到右依次是「图谱」「变更 N」「文件」；当前页的标签 surface 底、accent 粗体，其他标签灰色（text-muted），变更数量 warning 色。样式不变，只换顺序。
- C2 在 Git 仓库里启动 gitpane，当前页是图谱页。
- C3 按 1 → 图谱页；按 2 → 变更页；按 3 → 文件页。
- C4 Tab 和 Shift+Tab 都按 图谱 → 变更 → 文件 → 图谱 循环（两者现在就是同一个方向，保持）。
- C5 点标签「图谱」「变更」「文件」切到对应页。
- C6 在变更页或文件页按 b，状态栏提示「切换分支请到图谱页（按 1）」；繁中、英、日、韩 4 种语言同一句的按键也写成 1。
- C7 帮助页通用组第一行是「Tab / 1 2 3」「切换 图谱 / 变更 / 文件」；其他 4 种语言同样按 图谱、变更、文件 的顺序写；帮助页其余各行、分组顺序（通用、文件、变更、图谱与分支、鼠标）不变。
- C8 各页的内容、按钮栏、状态栏提示，除标签顺序外和改之前一样。
- 已保存的 `layout.json` 按标签名（"files"、"changes"、"graph"）存分栏比例，改顺序后每个标签读到的仍是自己的比例，文件格式不变。

## 涉及文件
- `internal/ui/model.go`：修改（tab 枚举顺序）
- `internal/ui/split.go`：修改（`tabNames` 跟枚举顺序对齐，名字本身不变）
- `internal/ui/view.go`：修改（`tabButtons` 顺序、`viewHelp` 第一行文案）
- `internal/ui/update.go`：修改（按键 1/2/3、按 b 的提示文案）
- `internal/i18n/catalog_zh_tw.go`、`catalog_en.go`、`catalog_ja.go`、`catalog_ko.go`：修改（两条文案的键和译文）
- `internal/ui/*_test.go`：测试里写死"启动是文件页"或"按 1 进文件页"的用例跟着改

两条文案的译文（键是简体原文）：

| 简体（键） | 繁中 | English | 日本語 | 한국어 |
|---|---|---|---|---|
| 切换 图谱 / 变更 / 文件 | 切換 圖譜 / 變更 / 檔案 | Switch between Graph / Changes / Files | グラフ / 変更 / ファイルを切り替え | 그래프 / 변경 / 파일 전환 |
| 切换分支请到图谱页（按 1） | 切換分支請到圖譜頁（按 1） | Switch branches on the Graph tab (press 1) | ブランチの切り替えはグラフ画面で（1 キー） | 브랜치 전환은 그래프 화면에서 (1 누르기) |

## 函数清单
### internal/ui/model.go
| 函数名 | 职责 |
|---|---|
| `tab` 常量组 | 顺序改为 `tabGraph`、`tabChanges`、`tabFiles`，`numTabs` 在最后；`Model` 零值的 `tab` 因此就是图谱页 |
### internal/ui/split.go
| 函数名 | 职责 |
|---|---|
| `tabNames` | 改为 `{"graph", "changes", "files"}`，和枚举下标一一对应 |
### internal/ui/view.go
| 函数名 | 职责 |
|---|---|
| `tabButtons` | 按 图谱、变更 N、文件 的顺序排，按钮 id 用对应 tab 的下标 |
| `viewHelp` | 通用组第一项说明改为「切换 图谱 / 变更 / 文件」 |
### internal/ui/update.go
| 函数名 | 职责 |
|---|---|
| 按键分支 `"1"` `"2"` `"3"` | 分别切到图谱、变更、文件 |
| 按键分支 `"b"` | 非图谱页的提示改为「切换分支请到图谱页（按 1）」 |

## 协作关系
`tabButtons` 的按钮 id 是 tab 下标，点击时 `update.go` 用 `tab(b.id[0]-'0')` 切页，所以 id 必须和枚举一致。`loadLayout` / `saveLayout` 用 `tabNames[i]` 找每个标签的比例。

## 验证方式
- 测试入口：`ui.New(dir, opts)` 构造模型；向 `Update` 发送按键消息；调用 `View()` 取画面文字；`i18n` 切换语言后取文案
- 测试输入：一个有提交和未提交改动的临时仓库（测试里已有的 fixture 方式，配置目录已用 `isolateConfig` 隔离）
- 预期结果：
  - [ ] 新建模型后，画面第 2 行依次出现「图谱」「变更」「文件」，当前页是图谱。
  - [ ] 依次按 2、3、1，当前页依次是变更、文件、图谱。
  - [ ] 在图谱页连按 Tab 3 次，依次是变更、文件、图谱；Shift+Tab 同样。
  - [ ] 点标签栏三个标签的位置，切到对应页。
  - [ ] 在变更页、文件页按 b，状态栏是「切换分支请到图谱页（按 1）」；英文是「Switch branches on the Graph tab (press 1)」。
  - [ ] 帮助页第一行说明是「切换 图谱 / 变更 / 文件」，分组顺序仍是 通用、文件、变更、图谱与分支。
  - [ ] 预先写入一份 `layout.json`（files 的 stack 为 0.3，graph 为 0.7），启动后文件页、图谱页各自读到自己的比例。
  - [ ] 全量 `go test ./...` 通过。
