---
name: 03-config-remote
description: 配置面板里远程的新增（两步、预填 origin）、改地址、两次确认删除
---
# 配置面板：远程管理

## 目标
在已有的 git 配置面板里，对远程行支持新增、改地址、删除；完成后面板和第 1 行远程数量跟着更新。

## 业务规则（来源：PRD 02-remote）
- 远程行：名字 branch 色 + 地址 text 色，地址和 `git remote -v` 完全一样，带账号密码也原样显示。没有远程时只有「（没有远程，按 a 新增）」这一行，回车、x 都没反应。
- 新增第 1 步：在仓库里按 a 或点「+ 新增远程」。第 2 行「新增远程 · 第 1 步（共 2 步）：名字 · 回车下一步 · Esc 取消」；输入框标签「新增远程 · 名字」；没有叫 origin 的远程时名字预填 origin，已有时留空并在框里提示「给远程起个名字，比如 upstream」；按钮「✓ 下一步」「取消」。
- 新增第 2 步：标签「新增远程 <名字> · 地址」，空框提示「比如 git@…」，按钮「✓ 新增远程」「取消」。回车执行新增，成功消息「已新增远程 <名字>」，回列表，光标停在新远程上。
- 新增时 git 报错（名字不合法、已存在等）：回到第 1 步，名字和地址都保留，输入行右边显示「✗ 」+ git 报错原文（danger）；不新增。
- 第 1 步名字为空回车：停在第 1 步，右边「✗ 名字不能为空」；第 2 步地址为空回车：停在第 2 步，右边「✗ 地址不能为空」。
- 任一步 Esc 或「取消」：不新增，回列表。
- 改地址：光标在远程行，回车或点「✎ 修改」。标签「<名字> · 地址」，预填现在地址，按钮「✓ 保存地址」「取消」。成功消息「已修改远程 <名字> 的地址」，回列表显示新地址；git 报错时最后一行显示报错原文，地址不变。清空后回车：不保存，右边「✗ 地址不能为空，要删除远程请按 x」，仍在输入状态。
- 删除：光标在远程行，第一次按 x 或点「✕ 删除远程」，最后一行显示「再按一次 x / 点「删除远程」确认删除 <名字>（连同它的远程跟踪分支）」（danger），不删。4 秒内对同一远程再按 x 或再点一次才删，消息「已删除远程 <名字>」。超过 4 秒或中间移动了光标，再按 x 重新算第一次（沿用 update.go 放弃改动的 confirmKey / confirmAt 机制，key 用远程名，移动光标时清空）。
- 删除后该远程的远程跟踪分支都没了；图谱页、切换分支面板、查看分支面板也不再出现（删除完成后触发现有的刷新）。
- 光标在身份行或「没有远程」行按 x：没反应，也不显示确认提示。
- 新增、改地址、删除后，第 1 行右边远程数量更新。
- 新增文字在 zh-TW、en、ja、ko 四个 catalog 里都有译文；git 报错原文不翻译。

## 涉及文件
- internal/ui/config.go（修改：加远程的新增、改地址、删除流程）
- internal/ui/config_test.go（修改：加远程相关测试）
- internal/i18n/catalog_en.go、catalog_ja.go、catalog_ko.go、catalog_zh_tw.go（修改：新增文案译文）

## 函数清单
### internal/ui/config.go
| 函数名 | 职责 |
|---|---|
| `(m *Model) beginRemoteAdd` | 进入新增第 1 步，按有没有 origin 决定预填或留空提示 |
| `(m *Model) beginRemoteEdit` | 进入改地址，预填现在地址 |
| `(m *Model) submitRemoteInput` | 输入状态回车：第 1 步校验非空后进第 2 步；第 2 步校验非空后调 AddRemote；改地址校验非空后调 SetRemoteURL |
| `(m *Model) deleteRemote` | x / 点删除：第一次记下确认，4 秒内第二次调 RemoveRemote |
| `cfgInputErr` 字段或等价状态 | 输入行右边的报错文字，切换步骤或取消时清空 |
| `cfgRemoteDoneMsg` | 远程操作完成消息：成功时带消息和要定位的远程名，失败时带错误和是否回到第 1 步 |

## 协作关系
- handleConfigKey / handleConfigMouse（02-config-panel 建好的）把 a、x、远程行的回车和对应按钮分派到上面这些函数。
- 调 `Repo.AddRemote`、`SetRemoteURL`、`RemoveRemote`（01-gitx-config）；成功后 loadConfigCmd 重新读取并刷新主界面数据（现有 refreshCmd），定位光标到新远程。
- 外部依赖：系统 git。

## 验证方式
- 测试入口：同 02-config-panel，ui 包内驱动 Model、断言 `ansi.Strip(m.View())`，用 git 命令核对仓库状态。
- 测试输入：临时仓库（无远程 / 有 origin / 有 origin 和 upstream 且有 `refs/remotes/upstream/main`），隔离全局与系统级配置。
- 预期结果：
- [ ] 远程地址 `https://u:tok@example.com/r.git` 在面板里原样显示；没有远程时显示「（没有远程，按 a 新增）」，在这一行回车、按 x 画面不变。
- [ ] 无 origin 按 a：输入框里是 origin，第 2 行、按钮文字与规则一致；有 origin 按 a：框为空，显示「给远程起个名字，比如 upstream」。
- [ ] 第 1 步回车进入第 2 步，画面含「新增远程 origin · 地址」；填地址回车后含「已新增远程 origin」，`git remote get-url origin` 是该地址，光标在 origin 行，第 1 行变「1 个远程」。
- [ ] 名字 `bad name`：两步填完回车后回到第 1 步，名字、地址都保留，画面含「✗ fatal: 'bad name' is not a valid remote name」，`git remote` 不变。
- [ ] 名字为空回车含「✗ 名字不能为空」且仍在第 1 步；地址为空回车含「✗ 地址不能为空」且仍在第 2 步。
- [ ] 第 1 步、第 2 步按 Esc 都回列表，`git remote` 不变。
- [ ] 改 origin 地址后含「已修改远程 origin 的地址」，`git remote get-url origin` 是新地址；清空回车含「✗ 地址不能为空，要删除远程请按 x」，地址不变。
- [ ] upstream 行第一次按 x：画面含确认提示，`git remote` 仍有 upstream；4 秒内再按 x：含「已删除远程 upstream」，`git for-each-ref refs/remotes/upstream` 无输出。
- [ ] 第一次按 x 后把确认时间拨到 5 秒前（或移动光标再移回）再按 x：只显示确认提示，不删除。
- [ ] 光标在用户名行按 x：画面无确认提示，远程不变。
- [ ] 全部删光后第 1 行显示「没有远程」。
