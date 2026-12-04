---
name: 03-screenshot-pipeline
description: site/tools 一条命令从零建演示仓库、截官网演示 6 屏和 README 3 张 PNG
---
# 一条命令重新生成截图

## 目标
维护者在仓库根运行 `site/tools/regen.sh`，自动编译 gitpane、建演示仓库 shop-api、生成 `site/screens/` 下 10 份演示数据和 `docs/screenshots/` 下 15 张 PNG，临时文件都放在仓库外。

## 业务规则（来源：PRD 2026-12-04.site-files-screen / 02-screenshot-pipeline、01-demo-files-screen）
- C1 一条命令从零生成：先建演示仓库，再生成 5 种语言（zh-CN、zh-TW、en、ja、ko）× 深浅色共 10 份演示数据，以及 5 种语言 × 3 张（changes、graph、picker）共 15 张 PNG。
- C2 演示仓库内容固定：
  - 提交：init → docs → feature/payment 上 3 个 → main 上 fix(order) → feature/cart 上 1 个 → 两次 `--no-ff` 合并 → 标签 v0.3.0 → Empty helper → feature/search 上 2 个 → chore → 推到本地裸仓库 origin（main 设上游，feature/search 不设）→ main 再多 1 个提交。
  - 工作区：已暂存 3 个（删 docs/old.md、改 order.go、新增 refund.go），未暂存 3 个（改 main.go、改 README.md、新增 order_test.go）。
  - 提交时间按运行当天往前推 21～34 天，各提交钟点不同，图谱显示"3 / 4 / 5 周前"，同一天的提交顺序固定。
- C3 截图时 gitpane 读到全新的默认设置：启动时把 `XDG_CONFIG_HOME`、`HOME` 都指向临时目录。
- gitpane 启动就是图谱页；按键 1 图谱、2 变更、3 文件。
- 官网演示每种语言截 6 屏，128 × 30：
  - graph：启动后按 G 到底，再点选 `fix(payment): note gateway call` 那一行。
  - switch：按 b 打开切换分支面板，Esc 返回。
  - picker：点右上角分支筛选，勾选 feature/payment 和 feature/cart。
  - graphf：按 Enter，看筛选后的图谱。
  - changes：按 2 进变更页，选中已暂存的 `order.go`。
  - files：按 3 进文件页，展开 `internal/`、`internal/order/`，选中并打开 `order.go`；等语法高亮上色后再截。
- C4 README 截图：
  - changes、graph 为 128 × 30，picker 为 100 × 17（另开一个 100 × 17 的会话）。
  - graph 选中最早的提交，并点开它的第一个文件 README.md（多文件提交默认折叠）。
  - picker 勾选 feature/payment 和 feature/cart，光标停在 feature/payment。
  - 窗口图：标题栏「gitpane — shop-api」，左上红黄绿三个圆点，用 `site/style.css` 的 `.win` / `.term` 样式，字号 14px，关闭连字，2 倍分辨率，背景透明带阴影。
  - 尺寸：changes、graph 为 2314 × 1372，picker 为 1844 × 878。
- 无头 Chrome 的实际可视区域比设定窗口矮一截：窗口高度多设 200px，截完只保留 PNG 前 `2 × 高度` 行。
- 临时文件（演示仓库、裸仓库、ansi 中间文件、HTML、编译出的 gitpane）放在 `mktemp -d` 目录，结束时删除；运行后 `git status` 只出现 `site/screens/` 和 `docs/screenshots/` 下已有文件的修改。
- C6 依赖只用 tmux、python3、go、Chrome。Chrome 路径取环境变量 `CHROME`，没设就依次找 `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` 和 Playwright 缓存里的 Chrome for Testing，都找不到就报错退出，错误信息写明请设 `CHROME`。

## 涉及文件
- `site/tools/regen.sh`：新建，一条命令的入口
- `site/tools/mkdemo.sh`：新建，建演示仓库；内容照搬 `.bb-spec/.cache/shots/mkdemo.sh`（已验证和截图一致）
- `site/tools/shoot.sh`：修改，按上面的 6 屏顺序和新按键截取；用法和输出位置不变
- `site/tools/shoot_readme.sh`：新建，截 README 用的 3 屏 ansi；底子是 `.bb-spec/.cache/shots/shoot_png.sh`，changes 改为先按 2
- `site/tools/render_png.py`：新建，ansi 渲染成 PNG；底子是 `.bb-spec/.cache/shots/render.py`，Chrome 路径改为上面的查找规则

## 新增技术
| 名称 | 类别 | 来源 | 用途 | 现有手段为什么不够 | 替代方案为什么不选 | 版本策略 |
|---|---|---|---|---|---|---|
| 无头 Chrome（`--headless=new --screenshot`） | 截图工具（运行时用本机 Chrome，不进仓库） | Claude 提议 | 用官网样式把终端截图排版后存成 README 的 PNG | tmux、python3 只能拿到带颜色的文字，python3 标准库不能排版文字和画图 | freeze 要另装 Go 工具且样式和官网不一致；screencapture 截真窗口要在屏幕上开关窗口，不能无人值守 | 不钉版本，用本机 Chrome（≥ 112，支持 `--headless=new`），路径可用 `CHROME` 覆盖 |

## 函数清单
### site/tools/regen.sh
| 函数名 | 职责 |
|---|---|
| （脚本主体） | 建临时目录 → `go build` 出 gitpane → mkdemo.sh → shoot.sh 深色、浅色 → shoot_readme.sh → render_png.py → 删临时目录；任一步失败立即退出 |
### site/tools/mkdemo.sh
| 函数名 | 职责 |
|---|---|
| `when` | 把"天数 钟点"换成今天往前推的时间戳 |
| `c` | 按指定时间和作者提交当前改动 |
| `m` | 按指定时间和作者做 `--no-ff` 合并 |
| `w` | 写一个文件（自动建目录） |
### site/tools/shoot.sh
| 函数名 | 职责 |
|---|---|
| （主循环） | 每种语言按 graph → switch → picker → graphf → changes → files 的顺序截取；启动时同时设 `XDG_CONFIG_HOME`、`HOME` |
### site/tools/shoot_readme.sh
| 函数名 | 职责 |
|---|---|
| `start` | 按语言和行列数开 tmux 会话并启动 gitpane（隔离设置） |
| （主循环） | 截 graph（启动页，展开 README.md）、changes（按 2）、picker（100 × 17） |
### site/tools/render_png.py
| 函数名 | 职责 |
|---|---|
| `find_chrome` | 按 `CHROME` → Google Chrome → Chrome for Testing 的顺序找浏览器，找不到报错 |
| `crop_top` | 只保留 PNG 前若干行 |
| （主流程） | 复用 ansi2site.py 的 `parse`、`row_html`，拼出带窗口外框的 HTML，用无头 Chrome 截成 PNG |

## 协作关系
regen.sh → mkdemo.sh → shoot.sh（再调 ansi2site.py 写 `site/screens/`）→ shoot_readme.sh → render_png.py（读 ansi2site.py 和 site/style.css，写 `docs/screenshots/`）。外部依赖：tmux、python3、go、Chrome。本 plan 需要 01、02 已完成，截出来的才是新标签顺序和带高亮的文件页。

## 验证方式
- 测试入口：在仓库根运行 `site/tools/regen.sh`
- 测试输入：本机预先在 `~/Library/Application Support/gitpane/layout.json` 写入 `{"detail":{"wrap":false}}`（测完恢复原文件）
- 预期结果：
  - [ ] 退出码 0；`git status --short` 只列出 `site/screens/*.json`（10 个）和 `docs/screenshots/*/*.png`（15 个）。
  - [ ] 每份 json 的 `screens` 含 files、changes、graph、switch、picker、graphf 6 屏，每屏 30 行；每屏第 2 行标签顺序是 图谱、变更、文件。
  - [ ] files 屏里 `order.go` 的内容带语法色（行里出现多于一种前景色）。
  - [ ] 图谱屏显示"3 / 4 / 5 周前"和标签 v0.3.0。
  - [ ] PNG 尺寸为 2314 × 1372 / 1844 × 878；en/graph.png 里 README.md 是展开的。
  - [ ] 预置的"关闭自动换行"设置没有生效：变更页里 `http.Error(...)` 那一长行在 README 图中没有被截断。
  - [ ] 错误场景：`CHROME=/不存在` 且本机没有 Chrome 时退出码非 0，输出写明请设 `CHROME`。
