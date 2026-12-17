---
name: maintainer-docs
description: 5 种语言 README 的「发布（维护者）」一节改为用发版 App 推送，并写上配置发版 App 的五步
---
# README 发布一节改写

## 目标
维护者看任一语言的 README，都知道安装清单由发版 App 推送，也能照着步骤从零配好发版 App。

## 业务规则（来源：PRD maintainer-docs）
- 发版 App：维护者自建的 GitHub App，只装在 gitpane 上，只有仓库内容读写权限。发版时用它的身份把 Homebrew cask 和 Scoop 清单推到 main，它是 main 规则集唯一的豁免对象。
- C1：5 份 README（`README.md`、`README.en.md`、`README.ja.md`、`README.ko.md`、`README.zh-TW.md`）「发布（维护者）」一节删掉「不需要额外的 token」（含各语言译文），改为说明安装清单由发版 App 推到 main。
- C2：同一节按顺序写出五步：① 在 GitHub 新建 App，只给「仓库内容：读写」权限，不需要 webhook；② 只装到本仓库；③ 生成私钥，存成仓库 secret `APP_PRIVATE_KEY`；④ 把 App 的 client ID 存成仓库变量 `APP_CLIENT_ID`；⑤ 把 App 加为 main 规则集的豁免对象。
- C3：「注意」里「如果给 `main` 开了分支保护，需要允许 GitHub Actions 推送」（含各语言译文）改为：main 有必过 CI 的规则集，豁免对象只有发版 App；没配好发版 App 时，发版会在编译前失败。
- C5：安装命令（`brew tap`、`brew install`、`scoop bucket add`、`scoop install`）一字不改。
- 写法：中文 README 是原文，其他 4 份是它的译文，按各自原有的语气和术语翻译。只改「发布（维护者）」一节里过期的句子，并加上这五步，不调整其他段落。

## 涉及文件
- `README.md`（修改）
- `README.en.md`（修改）
- `README.ja.md`（修改）
- `README.ko.md`（修改）
- `README.zh-TW.md`（修改）

## 函数清单
无（只改文档）。

## 协作关系
步骤里的配置名要和发版流程一致：secret 叫 `APP_PRIVATE_KEY`，变量叫 `APP_CLIENT_ID`。权限只给「仓库内容：读写」（英文界面叫 Repository permissions → Contents: Read and write）。

## 验证方式
- 测试入口：5 份 README 的文本。检查脚本放在 `.bb-spec/.cache/release-check/`，不进 git。
- 测试输入：改动后的 5 份 README，以及 main 上改动前的同名文件（`git show main:<文件>`）。
- 预期结果：断言全部通过。
- [ ] 5 份都不再含「不需要额外的 token」「no extra token」「追加のトークンも不要」「추가 토큰이 필요 없습니다」「不需要額外的 token」
- [ ] 5 份都不再含「允许 GitHub Actions 推送」及其译文（「allow GitHub Actions to push」「GitHub Actions のプッシュを許可」「GitHub Actions 푸시를 허용」「允許 GitHub Actions 推送」）
- [ ] 5 份「发布（维护者）」一节都同时出现 `APP_PRIVATE_KEY` 和 `APP_CLIENT_ID`，并且 `APP_PRIVATE_KEY` 出现在 `APP_CLIENT_ID` 之前（对应步骤 ③、④ 的顺序）
- [ ] 5 份都写明豁免对象只有发版 App，没配好时发版会在编译前失败
- [ ] 5 份里含 `brew tap`、`brew install`、`scoop bucket add`、`scoop install` 的行，和 main 上的版本逐字相同
