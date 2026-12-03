---
name: file-content
description: 文件页右侧显示选中文件的纯文本内容和行号，处理加载中、二进制、大文件、已删除、无权限，刷新保持滚动
---
# 文件页右侧内容区

## 目标
光标停在文件上时，右侧显示这个文件的纯文本内容，带单列行号；各种异常状态有明确提示；每 2 秒刷新内容且滚动位置不变。

## 业务规则（来源：PRD browse-and-view）
- 没选中文件（刚启动、光标在目录或提示行上）：标题栏「选中文件查看内容」，内容区空。
- 选中文件：标题栏「<文件名>  <所在目录>」（如「order.go  internal/order」；根目录文件只有文件名），右端滚动百分比（沿用现有百分比算法）；内容每行前是右对齐的灰色行号（单列，宽度至少 3 位），后面是不带高亮的纯文本。
- 内容还没读完：标题栏「加载中…」，内容区空。
- 长行显示方式和变更页 diff 共用 `m.wrap` 设置并记住；从没设置过时默认自动换行（现状），折出的后续行行号栏留空；按 `w` 切换截断，截断时末尾 `…`。
- 二进制文件：内容区只有一行「二进制文件，不显示内容 · <大小>」（如「· 248 KB」）。
- 超过 1 MB：只显示前 1 MB，末尾空一行后黄色「文件有 <大小>，只显示了前 1 MB」（如「文件有 3.4 MB，只显示了前 1 MB」）。大小格式：小于 1 KB 写「N B」，小于 1 MB 写「N KB」（整数），否则写「N.N MB」。
- 没有读权限：内容区红色「✗ 无法读取：<系统原因>」（如「✗ 无法读取：permission denied」）。
- 正在显示的文件被删除：右侧标题栏仍是原文件名，内容区「文件已不存在」，界面照常可操作（光标移动由 plan file-tree 处理，此时右侧仍保留被删文件的标题，直到用户把光标移到别的文件）。
- 滚轮、`J`、`K` 滚动右侧内容（沿用现有详情区滚动）。
- 每 2 秒重新读取正在显示的文件；内容变化时更新，`detailOff` 不变（超出新长度时夹到末尾）。
- 鼠标拖选复制时自动去掉行号（复制逻辑依赖行号前缀宽度，要同步）。
- 新增文字在四个翻译表里都有翻译。

## 涉及文件
- internal/ui/files.go — 修改（文件内容加载 Cmd 与消息）
- internal/ui/files_test.go — 修改
- internal/ui/diffview.go — 修改（新增纯文本行种类及其行号栏、前缀宽度）
- internal/ui/model.go — 修改（detailTarget / syncDetail 的 tabFiles 分支）
- internal/ui/view.go — 修改（viewDetailHeader 的文件页标题和提示）
- internal/ui/selection.go — 修改（如复制去行号需要识别新行种类）
- internal/i18n/catalog_*.go — 修改

## 函数清单
### internal/ui/files.go
| 函数名 | 职责 |
|---|---|
| `fileContentCmd` | 异步调用 `gitx.(*Repo).ReadFile`，把结果转成 detailView（key 含工作区根和相对路径） |
| `fileDetail` | 把读文件结果 / 错误转成 detailView：正常文本按行切分成纯文本行；二进制、截断、不存在、无权限各生成对应提示行 |
| `humanSize` | 按上面的大小格式把字节数转成文字 |
### internal/ui/diffview.go
| 函数名 | 职责 |
|---|---|
| 新行种类（如 `dText`） | 纯文本行：只有一个行号，无 `+`/`-` 标记 |
| `renderDLine` 的新种类分支 | 单列行号 + 文本；续行行号栏留空 |
| `dlinePrefix` 的新种类分支 | 返回单列行号前缀宽度，供复制去行号 |
### internal/ui/model.go、view.go
| 函数名 | 职责 |
|---|---|
| `detailTarget` 的 tabFiles 分支 | 光标在文件上返回它的 key，否则无目标 |
| `refreshCmd` 的 tabFiles 分支 | 有显示中的文件时重新读取它 |
| `Update` 处理文件内容结果 | key 相同才采用；同一文件刷新时保留 `detailOff`（夹到有效范围） |
| `viewDetailHeader` 的 tabFiles 分支 | 「选中文件查看内容」/「加载中…」/ 文件名 + 目录 + 百分比 |

## 协作关系
光标移动 → `syncDetail` → `fileContentCmd` → `gitx.(*Repo).ReadFile`（plan disk-files）→ 结果消息 → `m.detail`；`viewDetail` 只渲染可见行并调用 `renderDLine`；`visibleDetail` 按 `m.wrap` 折行。

## 验证方式
- 测试入口：`ui.New(仓库目录, Options{})`，移动光标到文件后 `m.Update(cmd())`，`View()` 断言；`humanSize` 直接调用。
- 测试输入：`internal/order/order.go`（含一行 300 字符的长行）、248 KB 含 NUL 文件、3.4 MB 文本、权限 000 文件、读取后删除的文件。
- 预期结果：
- [ ] 光标在目录上：标题栏「选中文件查看内容」；内容还没返回时标题栏「加载中…」
- [ ] 选中 `order.go`：标题栏含「order.go」「internal/order」；第 1 行以右对齐的「  1」开头，无 `+` `-` 标记
- [ ] 默认长行折成多屏幕行且续行行号栏为空；按 `w` 后截断以 `…` 结尾
- [ ] 二进制：内容只有「二进制文件，不显示内容 · 248 KB」
- [ ] 3.4 MB：最后一行是「文件有 3.4 MB，只显示了前 1 MB」，前面一行为空
- [ ] 无权限：「✗ 无法读取：permission denied」（root 或 Windows 下跳过）
- [ ] 删掉正在看的文件后刷新：标题栏仍是原文件名，内容「文件已不存在」，之后按键照常
- [ ] 滚到第 50 行后修改文件再刷新，`detailOff` 不变，内容是新的
- [ ] 拖选两行内容复制，剪贴板文本不含行号
- [ ] `humanSize(500)`=「500 B」，`humanSize(248*1024)`=「248 KB」，`humanSize(3.4*1024*1024)`=「3.4 MB」
