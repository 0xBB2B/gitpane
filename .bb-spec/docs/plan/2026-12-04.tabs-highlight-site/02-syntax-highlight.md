---
name: 02-syntax-highlight
description: 文件页按文件名识别格式，后台算语法高亮，算好后原位上色，折行和文字不变
---
# 文件页语法高亮

## 目标
文件页打开的文本文件先以纯文本显示，后台按文件名识别格式切成语法片段，算好后在原位置换成带颜色的内容。

## 业务规则（来源：PRD 2026-12-04.tab-order-highlight / 02-syntax-highlight）
- C1 按文件名（扩展名，以及 `Makefile`、`Dockerfile` 这类固定文件名）识别格式；认得出的上色，认不出的整行正文色（和现在一样）。
- C2 至少认得：Go、JavaScript、TypeScript、Python、Rust、Java、C、C++、Shell、JSON、YAML、TOML、Markdown、HTML、CSS、SQL、Dockerfile、Makefile。
- C3 语法角色 → 颜色（深色 / 浅色），只换文字颜色，不加粗、不斜体、不铺底色：
  - 关键字：`#e06c75`（= cRed 深色）/ `#a626a4`（= cPurple 浅色）
  - 字符串：`#e5c07b`（= cYellow 深色）/ `#50a14f`（= cGreen 浅色）
  - 注释：`#7f848e` / `#696c77`（= cMuted）
  - 数字：`#c678dd`（= cPurple 深色）/ `#986801`（= cOrange 浅色）
  - 类型：`#56b6c2` / `#0184bc`（= cCyan）
  - 函数名：`#98c379`（= cGreen 深色）/ `#4078f2`（= cAccent 浅色）
  - 其余：正文色 cText `#d7dae0` / `#383a42`
- 角色归类（按 chroma 的 token 类别，先匹配的优先）：注释类 → 注释；字符串类 → 字符串；数字类 → 数字；`KeywordType`、`NameClass`、`NameBuiltin` → 类型；其余关键字类 → 关键字；`NameFunction` → 函数名；其他 → 其余。
- C4 打开文件先显示纯文本，不等高亮；高亮算好后原位换成带颜色的，滚动位置（`detailOff`）、选中行、自动换行状态都不变，不显示任何"上色中"提示。所有文件都走这条路，不按大小区分。
- C5 高亮结果带着它算的那份内容的标识（详情 key + 文件内容）回来；当前详情已换成别的文件或内容已变，丢弃结果。
- C6 上色不改变显示的文字：每行字符、行号、自动换行的折行位置与不上色时完全相同（制表符照旧按 4 个空格，控制字符照旧换成 `�`）。
- C7 二进制文件、空文件、读不出来的文件、"已不存在"的显示不变。
- C8 变更页、图谱页的 diff 渲染不变，不上语法色。
- 每 2 秒的自动刷新读到同样内容时，沿用已上色的详情，不闪回纯文本。

## 涉及文件
- `go.mod`、`go.sum`：修改（加 chroma v2）
- `internal/ui/highlight.go`：新建
- `internal/ui/highlight_test.go`：新建
- `internal/ui/theme.go`：修改（语法色）
- `internal/ui/diffview.go`：修改（`dline` 加语法片段、`dFileText` 渲染）
- `internal/ui/model.go`：修改（折行时拆分语法片段、触发高亮）
- `internal/ui/update.go`：修改（处理高亮结果消息）

## 新增技术
| 名称 | 类别 | 来源 | 用途 | 现有手段为什么不够 | 替代方案为什么不选 | 版本策略 |
|---|---|---|---|---|---|---|
| `github.com/alecthomas/chroma/v2`（间接带入 `github.com/dlclark/regexp2`） | Go 库 | Claude 提议 | 按文件名识别语言（`lexers.Match`），把代码切成带类别的片段（`Tokenise`）；颜色由 gitpane 自己按角色上 | 现有依赖没有识别语言或切代码的能力；自写 18 种格式的规则，代码量超过整个文件页 | tree-sitter 的 Go 绑定要 cgo，破坏 goreleaser 跨平台编译；调用外部 `bat` 用户机器上不一定有 | v2 最新稳定版；落盘前经官方渠道查版本，确认其要求的 Go 版本不超过 go.mod 的 1.24.7 |

## 函数清单
### internal/ui/highlight.go
| 函数名 | 职责 |
|---|---|
| `synRole`（类型）及其常量 | 语法角色：其余、关键字、字符串、注释、数字、类型、函数名 |
| `synSeg`（类型） | 一段同角色的原始文字 + 角色 |
| `roleOf` | chroma token 类别 → 语法角色，按上面的归类规则 |
| `highlightLines` | 按文件名找 lexer（找不到返回 nil）；对全文切片，按换行拆成每行的 `[]synSeg`，每行片段拼起来等于该行原文 |
| `highlightCmd` | 返回后台命令：调 `highlightLines`，结果包成 `highlightMsg`（带详情 key 和内容标识） |
| `highlightMsg`（类型） | 高亮结果消息 |
| `splitSegs` | 把一行的片段按折行后每段的字符数切开，供折行的后续行使用 |
### internal/ui/theme.go
| 函数名 | 职责 |
|---|---|
| `synColor` | 语法角色 → `lipgloss.AdaptiveColor`，取值见 C3 |
### internal/ui/diffview.go
| 函数名 | 职责 |
|---|---|
| `dline.syn`（字段） | 该行的语法片段；nil 表示纯文本 |
| `renderDLine` 的 `dFileText` 分支 | 有片段时逐段按 `synColor` 上色（每段照旧过 `expandTabs`），没有时整行 cText |
### internal/ui/model.go
| 函数名 | 职责 |
|---|---|
| `buildVisibleDetail` | 折行时对有片段的行用 `splitSegs` 给每段折行分配对应片段 |
| `syncDetail` / 详情加载后的触发点 | 文件详情是纯文本、尚未上色且同一 key+内容没有在算时，发出 `highlightCmd` |
### internal/ui/update.go
| 函数名 | 职责 |
|---|---|
| `highlightMsg` 分支 | key 和内容都与当前详情一致时，把片段写进一份新的行切片（让 `visibleDetail` 缓存失效），`detailOff` 不动；否则丢弃 |
| `detailMsg` 分支 | 新详情与当前详情同 key、同内容且当前已上色时保留当前的（防刷新闪回纯文本）；否则照旧替换并按需触发高亮 |

## 协作关系
`detailCmd` 读文件 → `detailMsg` 显示纯文本 → 触发 `highlightCmd`（后台 goroutine，调 chroma）→ `highlightMsg` 回到 `Update` 校验后挂到 `m.detail.lines[i].syn` → `visibleDetail` 重建（折行用 `splitSegs`）→ `renderDLine` 按 `synColor` 上色。外部依赖只有 chroma。

## 验证方式
- 测试入口：
  - 包内函数 `highlightLines(文件名, 全文)` 的返回值
  - `ui.New` 构造的模型：切到文件页（按 3）打开 fixture 里的文件，执行返回的命令、把消息送回 `Update`，取 `View()` 画面
  - `GITPANE_THEME=dark|light` 或测试里已有的主题切换方式
- 测试输入：fixture 仓库里放 `internal/order/order.go`、`LICENSE`、各格式示例文件各一个、一个接近 1 MiB 的 `.go` 文件、一个二进制文件、一个空文件
- 预期结果：
  - [ ] `order.go`：`func`、`type` 的角色是关键字，`"..."` 是字符串，`// ...` 是注释，`50` 是数字，`string` 是类型，被定义的函数名是函数名；每行片段拼起来等于原文。
  - [ ] `LICENSE`、未知扩展名：返回 nil，画面整行正文色。
  - [ ] C2 清单里每种格式的示例文件，至少一个片段的角色不是"其余"。
  - [ ] 深色、浅色下 `order.go` 画面里各角色的 ANSI 颜色等于 C3 的色值。
  - [ ] 打开文件后、送回高亮消息前，画面已有全部文字且无语法色；送回后有语法色，`detailOff` 不变。
  - [ ] 打开大文件后立刻切到另一个文件，再送回大文件的高亮消息：画面仍是新文件，无变化。
  - [ ] 同一文件开启和关闭自动换行、窄窗口折行时，上色前后去掉 ANSI 的画面逐行相同。
  - [ ] 上色后再送一次同内容的刷新 `detailMsg`，画面仍有语法色。
  - [ ] 二进制文件仍显示「二进制文件，不显示内容」；空文件、读失败的显示不变。
  - [ ] 变更页、图谱页的 diff 画面与改之前相同（已有 diff 测试全部通过）。
  - [ ] 全量 `go test ./...`、`go vet ./...` 通过；`GOOS=windows go build ./...` 通过。
