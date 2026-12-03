---
name: worktree-in-files
description: 文件页显示工作区按钮，在文件页切换工作区后留在文件页并尽量打开同一个文件
---
# 文件页切换工作区

## 目标
有多个工作区时文件页右上角显示「工作区：<目录名> ▾」，按 `t` 或点按钮切换后留在文件页，并尽量打开同一相对路径的文件。

## 业务规则（来源：PRD switch-worktree）
- 有多个工作区时，文件页标签栏右端显示按钮「工作区：<当前工作区目录名> ▾」；只有一个工作区时不显示，横线画到右端。变更页照旧显示。
- 在文件页点按钮或按 `t`，打开现有的工作区选择面板（样子和操作不变）。
- 在文件页选中另一个工作区：留在文件页；状态栏「✓ 已切换到工作区 <目录名>」；头部目录名、分支和按钮换成新工作区的。
- 切换前右侧正在显示某个文件，且新工作区里同一相对路径也有这个文件：树展开到这个文件所在目录（逐级展开路径上的每个目录），光标停在这个文件上，右侧显示新工作区里的内容。
- 切换前没在看文件，或新工作区里没有这个文件：目录全部折叠，光标回到第一行，右侧「选中文件查看内容」。
- 只有一个工作区时在文件页按 `t`：状态栏「这个仓库只有一个工作区（可以用 git worktree add 新建）」（现有文案），停在文件页。
- 在变更页、图谱页切换工作区：保持现状，切换后到变更页。
- 当前工作区目录在别处被删除（worktreeGone）时，文件页和变更页一样回到主工作区（现有 leaveGoneWorktree 逻辑），文件页读目录失败也要触发这项检查。

## 涉及文件
- internal/ui/worktree.go — 修改
- internal/ui/worktree_test.go — 修改
- internal/ui/files.go — 修改（切换后恢复同路径文件）
- internal/ui/repos.go — 修改（切换子仓库时清空文件页状态）

## 函数清单
### internal/ui/worktree.go
| 函数名 | 职责 |
|---|---|
| `worktreeButton` | 文件页和变更页都显示（多个工作区时） |
| `openWorktree` | 切换前记下当前 tab 和正在看的文件路径；从文件页切换时留在文件页并调用 `reopenFile`，其它页照旧切到变更页 |
| `enterWorktree` | 同时清空文件页状态（树缓存、展开集合、光标、详情） |
### internal/ui/files.go
| 函数名 | 职责 |
|---|---|
| `(m *Model) reopenFile` | 在新工作区检查同路径文件是否存在：存在则把路径上的目录都加入展开集合、记下要定位的路径，加载完成后光标落到它；不存在则保持全部折叠 |
| `applyDirList` 的定位分支 | 有待定位路径且对应行已生成时，把光标移过去并清掉待定位标记 |
### internal/ui/repos.go
| 函数名 | 职责 |
|---|---|
| 切换子仓库的重置语句 | 同时清空文件页状态 |

## 协作关系
按 `t` / 点「worktree」按钮 → `openWorktreePicker` → 选中 → `switchWorktree` → `openWorktree` → `enterWorktree` + `reopenFile` → `refreshCmd` → `dirListCmd`（plan file-tree）→ `applyDirList` 定位 → `syncDetail` 加载内容（plan file-content）。

## 验证方式
- 测试入口：`ui.New(主仓库, Options{})`，`m.worktrees, _ = repo.Worktrees()`，调用 `switchWorktree(i)` 或驱动按键 `t`、回车，再 `m.Update(cmd())` 执行加载，断言 `m.tab`、`m.repo.Root`、光标所在行、`View()`；没有 git 时跳过。
- 测试输入：主仓库 `main`（含 `internal/order/order.go`、`docs/draft.md`）+ `git worktree add` 出的第二个工作区（`order.go` 内容不同，没有 `docs/draft.md`）；另一个只有一个工作区的仓库。
- 预期结果：
- [ ] 两个工作区时文件页 View 含「工作区：<目录名> ▾」；一个工作区时不含
- [ ] 文件页看 `order.go` 时切到第二个工作区：`m.tab` 仍是文件页，状态栏「已切换到工作区 <目录名>」，光标在 `order.go`，右侧是第二个工作区里的内容
- [ ] 看 `docs/draft.md` 时切换：树全部折叠，光标在第一行，标题栏「选中文件查看内容」；没在看文件时切换结果相同
- [ ] 从变更页切换：切换后 `m.tab` 是变更页（现状不变）
- [ ] 只有一个工作区时在文件页按 `t`：状态栏是「这个仓库只有一个工作区（可以用 git worktree add 新建）」，`m.tab` 仍是文件页
