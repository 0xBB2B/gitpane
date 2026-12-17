---
name: maintainer-docs
description: README 发布一节和发版配置注释改成用发版 App 推送，并写上从零配置发版 App 的步骤
date: 2026-12-17
---

# 维护者文档

## 用户故事
### P1：作为维护者（或 fork 了 gitpane 的人），我想要照着 README 从零配好发版 App，以便私钥轮换或换仓库时不用重新摸索

**用例（主路径）**
- 场景：维护者要轮换发版 App 的私钥，或者有人 fork 了 gitpane 想自己发版。
- 操作：打开任一语言的 README，读「发布（维护者）」一节，按步骤操作。
- 预期：建出只有「仓库内容：读写」权限、只装在本仓库的发版 App；secret `APP_PRIVATE_KEY` 和变量 `APP_CLIENT_ID` 都存好；App 已加为 main 规则集的豁免对象。推标签后，安装清单能推到 main。

## 约束
- C1：5 种语言的 README（`README.md`、`README.en.md`、`README.ja.md`、`README.ko.md`、`README.zh-TW.md`）「发布（维护者）」一节去掉「不需要额外的 token」，改为说明 Homebrew cask 和 Scoop 清单由发版 App 推到 main。
- C2：同一节写出配置发版 App 的步骤，按顺序写：
  - ① 在 GitHub 新建 App：只给「仓库内容：读写」权限，不需要 webhook；
  - ② 只装到本仓库；
  - ③ 生成私钥，存成仓库 secret `APP_PRIVATE_KEY`；
  - ④ 把 App 的 client ID 存成仓库变量 `APP_CLIENT_ID`；
  - ⑤ 把 App 加为 main 规则集的豁免对象。
- C3：同一节「注意」里「如果给 `main` 开了分支保护，需要允许 GitHub Actions 推送」改为：main 有必过 CI 的规则集，豁免对象只有发版 App；没配好发版 App 时发版会在编译前失败。
- C4：`.github/workflows/release.yml` 和 `.goreleaser.yaml` 里写着「自带的 GITHUB_TOKEN 就够」「不需要额外的 PAT」的注释，改为说明安装清单用发版 App 的令牌推送。
- C5：README 里用户的安装命令（`brew tap`、`brew install`、`scoop bucket add`、`scoop install`）不变。

## 验收
- [ ] C1：5 份 README 都不再出现「不需要额外的 token」这一说法（含各语言译文），并说明安装清单由发版 App 推送。
- [ ] C2：5 份 README 都按 ①~⑤ 的顺序写了配置步骤，配置名分别是 `APP_PRIVATE_KEY` 和 `APP_CLIENT_ID`。
- [ ] C3：5 份 README 的「注意」里没有「允许 GitHub Actions 推送」的说法，并写明豁免对象只有发版 App、没配好时会在编译前失败。
- [ ] C4：`release.yml` 和 `.goreleaser.yaml` 里没有「GITHUB_TOKEN 就够」「不需要额外的 PAT」的注释。
- [ ] C5：5 份 README 的安装命令和改动前逐字相同。

## 验证路径
1. 在 5 份 README、`release.yml`、`.goreleaser.yaml` 里搜「额外」「extra token」「追加のトークン」「추가 토큰」「額外」「PAT」「允许 GitHub Actions」→ 没有过期的说法。
2. 打开中文 README「发布（维护者）」一节 → 能看到 ①~⑤ 五步，配置名正确。
3. 对比改动前后 5 份 README 的安装命令 → 逐字相同。
