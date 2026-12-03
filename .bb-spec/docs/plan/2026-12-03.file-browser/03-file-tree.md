---
name: file-tree
description: 文件页左侧的懒加载目录树：展开读取、连线缩进、忽略淡显、键盘鼠标、右键菜单、按钮栏和状态栏、自动刷新
---
# 文件页目录树

## 目标
文件页左栏显示当前工作区的目录树，目录展开时才读取，每 2 秒刷新已展开的目录；右键菜单、底部按钮栏和状态栏按文件页的规则显示。

## 业务规则（来源：PRD browse-and-view）
- 树列出工作区根目录在磁盘上的全部文件和目录（含 `.` 开头、被 `.gitignore` 忽略的），不列 `.git`；同一层目录在前、文件在后，各自按名字排序。
- 目录初始都折叠，前面 `▸`，名字蓝色、后面带 `/`；展开后 `▾`，下一层用连线 `├ └ │` 缩进（连线算法和变更页树一致）。目录不压缩成 `a/b/c`。
- 只有展开的目录才读取：未展开的 `node_modules/` 在启动和刷新时都不读取。
- 在目录上按回车、`←`、`→` 或单击：展开或折叠；在文件上按 `←`：光标回到所在目录那一行。`j` `k` `↑` `↓` `g` `G` 移动光标和其它页一致。
- 被忽略的文件和目录名用 text-faint（最淡的灰）；其它文件名用正文色；不显示 git 状态字母和增删行数。
- 展开空目录：下面一行灰色「（空）」。展开没有权限的目录：下面一行红色「✗ 」+ 系统原因（如「✗ permission denied」）。
- 选中行整行铺选中底色，名字加粗。
- 每 2 秒刷新：重新读取根目录和所有已展开目录，新文件出现、删掉的消失；光标按路径保持在原来的条目上。光标所在文件被删除时，光标移到它所在的目录那一行（这一行在根目录时移到第一行）。
- 右键文件或目录、点底部「⋯ 更多」或按 `m`：菜单只有「复制相对路径」「复制绝对路径」两项，第一项默认选中；点后状态栏绿色「✓ 已复制 <内容>」（复用变更页已有的复制菜单项和复制函数）。
- 文件页底部按钮栏只有「⋯ 更多」「↻」。
- 文件页状态栏左边按键提示「回车 展开目录」「w 自动换行」「右键 更多操作」，右边「? 帮助」「q 退出」；宽度不够时从左边那组末尾整条去掉（沿用 viewStatus 现有的去掉规则）。
- 新增文字在四个翻译表里都有翻译。

## 涉及文件
- internal/ui/files.go — 新建（文件页树的状态、构建行、加载消息）
- internal/ui/files_test.go — 新建
- internal/ui/model.go — 修改（Model 增加文件页状态字段；refreshCmd、itemCount 等的 tabFiles 分支）
- internal/ui/update.go — 修改（文件页的按键、点击、加载消息处理）
- internal/ui/view.go — 修改（viewList、bottomButtons、viewStatus 的文件页分支，树行渲染）
- internal/ui/menu.go — 修改（menuItems、rowKey、findRow 的文件页分支）
- internal/i18n/catalog_*.go — 修改

## 函数清单
### internal/ui/files.go
| 函数名 | 职责 |
|---|---|
| `fileTree` 类型 | 文件页树的状态：每个已读目录的子项缓存、展开集合（按相对路径）、读取错误 |
| `fileRow` 类型 | 树的一行：种类（目录 / 文件 / 空目录提示 / 错误提示）、深度、名字、路径、是否忽略、是否展开、连线前缀 |
| `buildFileRows` | 从根目录起按展开集合递归生成可见行，计算 `├ └ │` 连线 |
| `dirListCmd` | 异步读一组目录（根 + 已展开目录），返回带工作区根路径的加载消息 |
| `dirListMsg` 类型 | 加载结果；工作区根路径和当前不同时丢弃 |
| `(m *Model) applyDirList` | 写入缓存、清掉已不存在目录的展开状态、重建行、按路径恢复光标（文件消失时移到所在目录） |
| `(m *Model) toggleFileDir` | 展开或折叠光标所在目录；展开时发 `dirListCmd` 读它 |
| `(m *Model) fileParent` | 在文件上按 `←` 时把光标移到所在目录那一行 |
| `(m Model) currentFileRow` | 返回光标所在的 fileRow |
### internal/ui/view.go
| 函数名 | 职责 |
|---|---|
| `renderFileRow` | 画一行树：连线、`▸`/`▾`、颜色（目录蓝、忽略 text-faint、提示行灰 / 红）、选中底色加粗 |
| `viewList` / `bottomButtons` / `viewStatus` 的 tabFiles 分支 | 文件页的列表、按钮、按键提示 |
### internal/ui/menu.go
| 函数名 | 职责 |
|---|---|
| `menuItems` / `rowKey` / `findRow` 的 tabFiles 分支 | 文件和目录行只给两项复制路径 |
### internal/ui/model.go、update.go
| 函数名 | 职责 |
|---|---|
| `refreshCmd` 的 tabFiles 分支 | 每次刷新带上 `dirListCmd`（根 + 已展开目录） |
| 按键 / `clickRow` 的 tabFiles 分支 | 回车、`←` `→`、单击目录展开折叠；`←` 在文件上回到父目录 |
| `Update` 处理 `dirListMsg` | 调 `applyDirList` |

## 协作关系
`refreshCmd`（2 秒 tick）/ `toggleFileDir` → `dirListCmd` → `gitx.(*Repo).ListDir`（plan disk-files 提供；父目录被忽略时传入"父已忽略"）→ `dirListMsg` → `applyDirList` → `buildFileRows`。光标变化后由 plan file-content 的 `syncDetail` 加载右侧内容。复制沿用 `copyAs`（selection.go）。

## 验证方式
- 测试入口：`ui.New(仓库目录, Options{})`，`m.Update(cmd())` 执行异步加载，`Update(tea.KeyMsg/MouseMsg)` 驱动，`View()` 断言（ansi.Strip）；没有 git 时跳过。
- 测试输入：临时仓库，含 `.gitignore`（`node_modules/`、`.env`）、`.env`、`internal/order/order.go`、`node_modules/x.js`、空目录 `tmp/`、权限 000 的目录 `secret/`。
- 预期结果：
- [ ] 启动加载后树只有根目录一层，目录都带 `▸`，不含 `.git`，目录排在文件前
- [ ] 未展开 `node_modules/` 时，执行若干次刷新，`node_modules` 从未被读取（测试用一个读目录计数或检查缓存里没有 `node_modules` 的子项）
- [ ] 在 `internal/` 上按回车展开后出现 `▾` 和带连线的 `order/`；再按回车折叠
- [ ] 在 `internal/order/order.go` 上按 `←`，光标到 `order/` 那一行
- [ ] `node_modules/` 和 `.env` 用 text-faint 颜色渲染（比较 SGR 或颜色常量）
- [ ] 展开 `tmp/` 下面是「（空）」；展开 `secret/` 下面是「✗ permission denied」（root 或 Windows 下跳过）
- [ ] 在展开的 `internal/order/` 里新建、删除文件后刷新，树里出现、消失；删掉光标所在文件后光标在 `order/` 那一行
- [ ] 右键文件、按 `m`、点「⋯ 更多」都弹出只有「复制相对路径」「复制绝对路径」的菜单
- [ ] 文件页按钮栏只有「⋯ 更多」「↻」；状态栏含「回车 展开目录」「w 自动换行」「右键 更多操作」
- [ ] 每行渲染宽度等于 `m.w`
