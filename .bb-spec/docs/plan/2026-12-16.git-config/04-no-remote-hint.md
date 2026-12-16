---
name: 04-no-remote-hint
description: 推送、拉取、打标签推送时没有远程，报错统一为「没有配置远程仓库，按 C 添加」
---
# 没有远程时的报错提示

## 目标
仓库没有任何远程时，推送、拉取、打标签推送的报错都告诉用户按 C 添加；拉取在执行前先检查。

## 业务规则（来源：PRD 03-no-remote-hint）
- 没有远程时按 P：不执行推送，状态栏「✗ 没有配置远程仓库，按 C 添加」（danger）。现状：Push 在没有上游时调 defaultRemote（internal/gitx/tag.go:65-69），它报「没有配置远程仓库」；改这一句即可覆盖推送。
- 没有远程时按 p：执行 git pull 之前先检查有没有远程，没有就不执行、返回同一句错误。现状 Pull（internal/gitx/gitx.go:369）直接执行，git 报 "There is no tracking information…"。
- 没有远程时打标签并推送：标签照常在本地创建，状态栏「标签 <名> 已在本地创建，但推送失败：没有配置远程仓库，按 C 添加」。现状 ui/tag.go:86 用「标签 %s 已在本地创建，但推送失败」+「：」+ Describe(err) 拼接，PushTag 经 defaultRemote 报错，所以改了 defaultRemote 的那一句就自动得到这句话。
- 有至少一个远程时，推送、拉取、打标签推送的行为和报错不变（有 origin 但没有上游时仍自动 `push -u origin HEAD`）。
- 旧文案「没有配置远程仓库」被新句子取代后，四个 catalog 里的旧条目一并删除（i18n 的 TestNoStaleEntries 会检查多余条目），新句子在 zh-TW、en、ja、ko 都有译文并写明按 C。

## 涉及文件
- internal/gitx/tag.go（修改：defaultRemote 的报错文案）
- internal/gitx/gitx.go（修改：Pull 执行前检查有没有远程）
- internal/gitx/gitx_test.go（修改：加 Pull 无远程用例）
- internal/gitx/tag_test.go（修改：如已有断言旧文案则同步）
- internal/ui/tag_test.go（修改：如已有断言旧文案则同步；加打标签推送无远程的提示用例）
- internal/i18n/catalog_en.go、catalog_ja.go、catalog_ko.go、catalog_zh_tw.go（修改：替换旧条目）

## 函数清单
### internal/gitx/tag.go
| 函数名 | 职责 |
|---|---|
| `(r *Repo) defaultRemote` | 没有远程时返回「没有配置远程仓库，按 C 添加」 |
### internal/gitx/gitx.go
| 函数名 | 职责 |
|---|---|
| `(r *Repo) Pull` | 先调 defaultRemote 检查有没有远程，没有就返回它的错误，不执行 pull |

## 协作关系
- Push、PushTag、Pull 都经 defaultRemote 得到同一句错误；ui 层的 opDoneMsg（update.go:200）用 setMsg(lvErr, gitx.Describe(err)) 显示，不改 ui 代码。

## 验证方式
- 测试入口：gitx 的 `Repo.Push`、`Repo.Pull`、`Repo.PushTag`；ui 层按 P、p 和打标签流程（参照 tag_test.go 的 flattenCmds 执行 Cmd）后断言状态栏。
- 测试输入：有一个提交、没有任何远程的临时仓库；另一个有 origin（指向本地 bare 仓库）、当前分支没有上游的临时仓库。
- 预期结果：
- [ ] 无远程 Push 返回的错误经 Describe 是「没有配置远程仓库，按 C 添加」。
- [ ] 无远程 Pull 返回同一句错误，错误文字里不含 "There is no tracking information"。
- [ ] 无远程 PushTag 返回同一句错误；ui 打标签并推送后状态栏含「标签 v0.1.0 已在本地创建，但推送失败：没有配置远程仓库，按 C 添加」，`git tag` 里有 v0.1.0。
- [ ] ui 无远程按 P、按 p，状态栏都含「没有配置远程仓库，按 C 添加」。
- [ ] 有 origin、无上游按 P：推送成功，`git rev-parse --abbrev-ref @{u}` 是 origin/<分支>。
- [ ] `--lang en` 下这句是英文且带 C；i18n 现有测试通过。
