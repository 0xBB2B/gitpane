---
name: release-app
description: 发版改用自建的发版 App 推送 Homebrew cask 和 Scoop 清单，让 main 的必过 CI 规则和自动发版同时成立
date: 2026-12-17
features: [release]
---

# 发版用发版 App 推送安装清单

## 背景与问题
推送 `v*` 标签后，发版流程会编译、建 GitHub Release，再把 Homebrew cask（`Casks/`）和 Scoop 清单（`bucket/`）各作为一个提交直接推到本仓库的 main。推送用的是 workflow 自带的 GITHUB_TOKEN，身份是 GitHub Actions 机器人。

2026-12-17，PR #6 在 CI 失败时被自动合并进了 main，导致 v0.23.0 发版失败。为防止再发生，main 加了规则集「main 合并前必须通过 CI」：任何更新 main 的推送，都要先通过 `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`goreleaser-check` 四个检查。

发版机器人刚生成的提交没跑过 CI，会被这条规则拦下。下次发版时 Homebrew 和 Scoop 拿不到新版本，用 brew、scoop 安装的用户就更新不了。gitpane 挂在个人账号下，GitHub 不允许把 GitHub Actions 机器人设为规则集的豁免对象，调接口会返回 422：「Actor GitHub Actions integration must be part of the ruleset source or owner organization」。

## 目标
- 规则集保持生效：维护者自己的合并仍然要等四个检查都通过。
- 发版时 Homebrew cask 和 Scoop 清单能照常推到 main，用户的安装命令不变。
- 维护者看 README 就能从零配好发版 App。

## 非目标
- 改成开 PR 更新安装清单：用 GITHUB_TOKEN 开的 PR 不会触发 CI，必过检查永远不跑，PR 合不进去。
- 把安装清单挪到单独的 tap / bucket 仓库：跨仓库推送同样要换身份，用户的安装命令也要改。
- 用维护者的个人令牌推送：要把管理员设成豁免，维护者自己的合并也会跳过检查；个人令牌还会过期。
- 为了验证另发一个版本：下次正式发版时再确认推送成功。
- 补发 v0.23.0 的 Release：已经发了 v0.23.1 代替。
- 改 `ci.yml` 的检查项。

## 子需求清单
| 序号 | 子需求 | 解决的子问题 | 优先级 |
|---|---|---|---|
| 01 | [发版用发版 App 推送安装清单](01-push-identity.md) | 发版机器人推 main 会被规则集拦下 | P0 |
| 02 | [维护者文档](02-maintainer-docs.md) | README 和配置注释写着「不需要额外 token」，也没有配置发版 App 的步骤 | P1 |

## 依赖与交付顺序
01 → 02。02 写的配置步骤和配置名以 01 为准。

合并本分支之前，维护者要先在网页上建好发版 App，存好 `APP_PRIVATE_KEY` 和 `APP_CLIENT_ID`，再把发版 App 加为规则集的豁免对象。否则合并后的第一次发版会因为换不出令牌而失败。

## 整体验证路径
1. 维护者按 README「发布（维护者）」一节建好发版 App，存好私钥和 client ID → 仓库 Settings 里能看到 secret `APP_PRIVATE_KEY` 和变量 `APP_CLIENT_ID`。
2. 把发版 App 加为规则集豁免 → 用 `gh api repos/0xBB2B/gitpane/rulesets/<id>` 查看，`bypass_actors` 里只有这个 App，`bypass_mode` 是 `exempt`，四个必过检查不变。
3. 本分支开 PR → 四个检查跑完后才能合并。
4. 合并后推下一个正式版本标签 → 发版流程成功，Release 带全部产物；main 上新增两个 `chore: gitpane <版本> 的 …` 提交，作者是发版 App 的机器人；`brew upgrade`、`scoop update` 能拿到新版本。

## 决策记录
- 质疑结论：不改的话，下次发版 Homebrew 和 Scoop 一定拿不到新版本。每次手动开 PR 更新清单要人工操作、容易漏；删掉规则集等于放弃这道门槛。所以值得做。 — 用户采纳 AI 建议
- 用自建 GitHub App（发版 App）的令牌推送，并把它设为规则集豁免。否决改成开 PR、挪到单独仓库、个人令牌加管理员豁免三种做法，理由见「非目标」。 — 用户采纳 AI 建议
- 换不出令牌时整次发版失败，在编译和建 Release 之前就停下。否决「只发 Release，跳过 Homebrew 和 Scoop」：那样会留下 Release 已发、安装清单没更新的半成品，还要手动补。 — 用户采纳 AI 建议
- 两个安装清单提交的作者显示为发版 App 自己，不再写 goreleaserbot：谁推的就显示谁，和规则集里豁免的对象一致。 — 用户采纳 AI 建议
- 发版 App 只给「仓库内容：读写」一项权限，只装在 gitpane 上；私钥存仓库 secret `APP_PRIVATE_KEY`，client ID 存仓库变量 `APP_CLIENT_ID`。 — 用户采纳 AI 建议
- README 写上配置发版 App 的步骤，不只改掉错的句子：私钥要轮换、fork 的人要重建时能照着做。 — 用户采纳 AI 建议
- 下次正式发版时验证推送，不为验证另发版本：合并前只能确认规则集接受这个 App 作豁免；万一推送失败，Release 已经在了，只需手动补两份清单。 — 用户采纳 AI 建议
- 推送前 ocr 审查后补充（2026-12-17）：发版任务里的 4 个 Action 钉到完整提交号（不升级大版本，钉在各自大版本当前指向的提交），并给任务设 30 分钟超时。否决「只钉拿到令牌的两个 Action」：同一任务的其他 Action 能从运行进程内存里读到私钥和令牌，2025 年 tj-actions 事件就是这样泄露的。 — 用户采纳 AI 建议
- 推送前复审补充（2026-12-17）：发版任务的 setup-go 关闭缓存。ci.yml 的 Action 仍用可变标签，打标签触发的发版能恢复 main 上建的 Go 缓存，被篡改的缓存可带进能拿到令牌的任务。选关缓存而不是把 ci.yml 也钉提交号：只改发版任务一处就切断这条路径，发版只要 1–2.5 分钟，关缓存代价很小。 — 用户采纳 AI 建议
- 推送前无关发现处理（2026-12-17）：GoReleaser 本体钉到 v2.20.6；ci.yml、pages.yml 的 Action 也钉提交号（不升级大版本）；发版任务加固定名字的排队组、不取消正在跑的。否决「用 github.ref 做排队组」：每个标签各成一组，两次发版照样并发写清单。 — 用户指定
