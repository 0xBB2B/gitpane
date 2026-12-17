---
name: push-identity
description: 发版时用发版 App 的临时令牌推送 Homebrew cask 和 Scoop 清单，并把它设为 main 规则集的豁免对象
date: 2026-12-17
---

# 发版用发版 App 推送安装清单

## 用户故事
### P0：作为维护者，我想要推正式版本标签后安装清单照常更新到 main，以便 main 加了必过 CI 规则后，brew 和 scoop 用户仍能拿到新版本

**用例（主路径）**
- 场景：维护者已经配好发版 App，main 的规则集要求四个检查必须通过。
- 操作：在 main 最新提交上推标签 `v0.24.0`。
- 预期：发版流程成功，GitHub Release v0.24.0 带全部产物；main 上新增「chore: gitpane v0.24.0 的 Homebrew cask」和「chore: gitpane v0.24.0 的 Scoop 清单」两个提交，作者是发版 App 的机器人，规则集没有拦下它们。

**用例（异常：令牌没配好）**
- 场景：仓库里没有 `APP_PRIVATE_KEY`，或者 `APP_CLIENT_ID` 写错了。
- 操作：推标签 `v0.24.0`。
- 预期：发版流程在编译之前失败；不建 Release，main 上没有新提交。

**用例（边界：预发布标签）**
- 场景：发版 App 已配好。
- 操作：推标签 `v0.24.0-rc.1`。
- 预期：Release 标成预发布，main 上没有新的安装清单提交，和现在一样。

### P0：作为维护者，我想要我自己的合并仍然要等 CI 通过，以便豁免发版 App 不会顺带放过失败的 PR

**用例（主路径）**
- 场景：一个 PR 的 `test (windows-latest)` 失败了。
- 操作：维护者用 `gh pr merge --squash --auto` 合并它。
- 预期：PR 不会被合并，一直等到四个检查都通过。

## 约束
- C1：推 `v*` 标签后，发版流程在跑测试和编译之前，先用仓库变量 `APP_CLIENT_ID` 和仓库 secret `APP_PRIVATE_KEY` 换出发版 App 的临时令牌。
- C2：换不出令牌时（变量或 secret 缺失、写错、App 没装到 gitpane），发版流程在编译和建 Release 之前就以失败结束：不建 Release，不往 main 推任何提交。
- C3：换出的令牌只能访问 gitpane 一个仓库，只有「仓库内容：读写」一项权限，发版任务结束后作废。
- C4：Homebrew cask 和 Scoop 清单两个提交都用发版 App 的令牌推到 main，作者是发版 App 的机器人身份；提交说明照旧是「chore: gitpane <标签> 的 Homebrew cask」和「chore: gitpane <标签> 的 Scoop 清单」，写入的目录照旧是 `Casks/` 和 `bucket/`。
- C5：其余发版行为不变：先跑 `go test ./...`；编译 macOS / Linux / Windows × amd64 / arm64 六个版本；建 GitHub Release、上传产物；带 `-rc`、`-beta` 等后缀的标签标成预发布，并且不推安装清单。
- C6：main 规则集「main 合并前必须通过 CI」的豁免对象只有发版 App 一个，豁免方式是 `exempt`；四个必过检查（`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`goreleaser-check`）和「不要求先同步最新」都不变。
- C7：发版任务里的每个 Action（换令牌、checkout、setup-go、GoReleaser）都钉在完整的 40 位提交号上，行尾注释写对应版本号；任何一个都不用可变的版本标签。同一任务里的 Action 能读到发版 App 的私钥和令牌，标签被改指就能绕过规则集写 main 或偷走私钥。发版任务也不恢复其他 workflow 建的 Go 缓存，防止被篡改的缓存带进这个任务。
- C8：发版任务最长跑 30 分钟，超时就以失败结束。发版 App 令牌 1 小时过期，任务必须在过期前结束，不能留下 Release 已建、安装清单推不上去的半成品。
- C9：GoReleaser 本体钉在具体版本 `v2.20.6`，发版和 CI 的 GoReleaser 步骤都不用 `~> v2` 这类范围写法；仓库里其余 workflow（`ci.yml`、`pages.yml`）的 Action 也和 C7 一样钉在完整提交号上，行尾注释写版本号，不升级大版本。
- C10：所有发版任务共用同一个排队组：上一次发版没结束时，新推的标签触发的发版排队等它结束再开始，不取消正在跑的发版，也不取消还在排队的发版（一次推多个标签时每个都会发）。两次发版不会同时写安装清单。GitHub 按各次发版开始排队的时间先后执行，但不保证严格先后。

## 验收
- [ ] C1：发版流程里，换令牌这一步排在测试和编译步骤之前，用的是 `APP_CLIENT_ID` 变量和 `APP_PRIVATE_KEY` secret。
- [ ] C2：换令牌这一步失败时，后面的测试、编译、建 Release、推送步骤都不执行，整个流程显示失败。
- [ ] C3：换令牌时只申请 gitpane 这一个仓库、只申请内容读写权限，并且在任务结束时作废令牌。
- [ ] C4：Homebrew cask 和 Scoop 两段配置都用发版 App 令牌推送、使用 App 自己的提交身份；提交说明模板、目录、分支和改动前一样。
- [ ] C5：测试步骤、六个编译目标、预发布判断、`skip_upload: auto` 和改动前一样；`goreleaser check` 通过。
- [ ] C6：`gh api repos/0xBB2B/gitpane/rulesets/<id>` 显示 `bypass_actors` 只有发版 App（`actor_type` 是 `Integration`、`bypass_mode` 是 `exempt`），`required_status_checks` 是四个检查，`strict_required_status_checks_policy` 是 `false`。
- [ ] C7：`release.yml` 里所有 `uses:` 都是 `<owner>/<repo>@<40 位十六进制提交号>` 加行尾 `# v<版本号>` 注释，没有 `@v3`、`@v6`、`@v7` 这类标签写法；setup-go 步骤设了 `cache: false`。
- [ ] C8：`release.yml` 的发版任务有 `timeout-minutes: 30`。
- [ ] C9：`release.yml`、`ci.yml` 里所有 GoReleaser 步骤写 `version: v2.20.6`；`ci.yml`、`pages.yml` 里所有 `uses:` 都是 `<owner>/<repo>@<40 位十六进制提交号>` 加行尾 `# v<版本号>` 注释。
- [ ] C10：`release.yml` 的发版任务有固定名字的 `concurrency.group`（不含 `github.ref`），`cancel-in-progress: false`，`queue: max`。

## 验证路径
1. 合并前：跑 `goreleaser check` → 通过。
2. 合并前：查规则集 → 豁免对象和检查项符合 C6。
3. 合并前：本分支 PR 的四个检查没跑完时，用 `gh pr merge --auto` 合并 → PR 等检查通过后才合并。
4. 合并后：推下一个正式版本标签 → 流程成功；main 上新增两个安装清单提交，作者是发版 App 的机器人。
