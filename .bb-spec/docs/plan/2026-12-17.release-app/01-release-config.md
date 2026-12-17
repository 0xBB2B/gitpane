---
name: release-config
description: 发版流程先换发版 App 令牌，GoReleaser 用它推送 Homebrew cask 和 Scoop 清单、用 App 自己的提交身份
---
# 发版流程改用发版 App 令牌推送安装清单

## 目标
推 `v*` 标签后，发版流程先换出发版 App 的临时令牌，GoReleaser 用这个令牌、以 App 自己的身份，把 Homebrew cask 和 Scoop 清单推到 main。

## 业务规则（来源：PRD push-identity）
- 发版 App 是维护者自建的 GitHub App，只装在 gitpane 上，只有「仓库内容：读写」权限。它的私钥存在仓库 secret `APP_PRIVATE_KEY`，client ID 存在仓库变量 `APP_CLIENT_ID`。
- C1：推 `v*` 标签后，换令牌这一步排在测试、编译之前，用的是 `APP_CLIENT_ID` 变量和 `APP_PRIVATE_KEY` secret。
- C2：换不出令牌时（变量或 secret 缺失、写错、App 没装到 gitpane），后面的测试、编译、建 Release、推送都不执行，整个流程显示失败。这样不会留下 Release 发了、安装清单没更新的半成品。
- C3：令牌只能访问 gitpane 一个仓库，只申请内容读写权限，任务结束后作废。
- C4：Homebrew cask 和 Scoop 两段配置都用发版 App 令牌推送，提交作者是 App 自己的机器人身份（不再写 goreleaserbot）。提交说明模板、目录（`Casks/`、`bucket/`）、分支（main）都和改动前一样。
- C5：其余行为不变：先跑 `go test ./...`；六个编译目标；建 Release 和上传产物仍用 workflow 自带的 GITHUB_TOKEN；带 `-rc`、`-beta` 后缀的标签标成预发布、不推安装清单（`prerelease: auto`、`skip_upload: auto`）。CI 里不带令牌的 `goreleaser check` 和 `release --snapshot --clean --skip=publish` 照样能通过。
- 起因：main 有必过 CI 的规则集，只豁免发版 App。workflow 自带的 GITHUB_TOKEN 在个人仓库里不能设为豁免，推不进 main。

## 涉及文件
- `.github/workflows/release.yml`（修改）
- `.goreleaser.yaml`（修改）

## 成品定义
决策人：用户采纳 AI 建议
```yaml
# .github/workflows/release.yml 整份替换为：
# 推送 v* 标签（如 v0.1.0）时：换出发版 App 的令牌 → 跑测试 → GoReleaser 编译 6 个平台、建 GitHub Release、
# 用发版 App 的身份把 Homebrew cask（Casks/）和 Scoop 清单（bucket/）提交回本仓库的 main 分支。
name: release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write # 用自带的 token 创建 Release、上传产物

jobs:
  goreleaser:
    runs-on: ubuntu-latest
    steps:
      # main 的规则集要求 CI 通过才能更新，只豁免发版 App；自带的 token 推不进 main。
      # 放在最前面：换不出令牌就整次发版失败，不会留下 Release 发了、安装清单没更新的半成品。
      - name: 换出发版 App 的令牌
        id: release-app
        uses: actions/create-github-app-token@v3
        with:
          client-id: ${{ vars.APP_CLIENT_ID }}
          private-key: ${{ secrets.APP_PRIVATE_KEY }}
          permission-contents: write

      - uses: actions/checkout@v6
        with:
          fetch-depth: 0 # changelog 需要完整历史

      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod

      - name: Test
        run: go test ./...

      - uses: goreleaser/goreleaser-action@v7
        with:
          distribution: goreleaser
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          RELEASE_APP_TOKEN: ${{ steps.release-app.outputs.token }}
```

决策人：用户采纳 AI 建议
```yaml
# .goreleaser.yaml 第 59-60 行的注释替换为：
# Homebrew cask 和 Scoop 清单都写回本仓库（Casks/、bucket/ 目录），不需要单独的 tap / bucket 仓库。
# main 有必过 CI 的规则集，只豁免发版 App，所以这两处用发版 App 的令牌（release.yml 换出的 RELEASE_APP_TOKEN）推送。

# homebrew_casks[0] 与 scoops[0] 的 repository / commit_author 两段都替换为（其余字段不动）：
    repository:
      owner: "0xBB2B"
      name: gitpane
      branch: main
      token: "{{ .Env.RELEASE_APP_TOKEN }}"
    # 作者和提交者都由 GitHub 填成发版 App 的机器人，并由 GitHub 签名
    commit_author:
      use_github_app_token: true
```

## 函数清单
无（只改声明式配置，成品见上）。

## 协作关系
- `release.yml` 第一步调用 `actions/create-github-app-token@v3`：不写 `owner` 和 `repositories` 时，令牌默认只授权当前仓库；任务结束时默认作废令牌。它的输出 `token` 通过环境变量 `RELEASE_APP_TOKEN` 交给 GoReleaser。
- GoReleaser 的 `homebrew_casks`、`scoops` 用 `repository.token` 调 GitHub 接口写 `Casks/gitpane.rb`、`bucket/gitpane.json`。Release 本身仍用 `GITHUB_TOKEN`。
- `ci.yml` 的 `goreleaser-check` 任务不带 `RELEASE_APP_TOKEN`：`check` 和 `--skip=publish` 的试打包不会用到这个值。规划时已用 docker 实测，两者都通过。

## 验证方式
- 测试入口：仓库里的两个配置文件，加上 GoReleaser 的命令行（docker 镜像 `goreleaser/goreleaser:latest`）。
- 测试输入：改动后的 `.github/workflows/release.yml`、`.goreleaser.yaml`；不设置 `RELEASE_APP_TOKEN` 环境变量。
- 预期结果：
  - 检查脚本对配置文本的断言全部通过；
  - `goreleaser check` 通过；
  - `goreleaser release --snapshot --clean --skip=publish` 通过，并生成 `dist/homebrew/Casks/gitpane.rb` 和 `dist/scoop/bucket/gitpane.json`。
- 检查脚本放在 `.bb-spec/.cache/release-check/`，不进 git。项目没有 YAML 解析库，规则也不允许为此引入，所以用 shell 加 grep 判断。
- [ ] release.yml：第一个 step 使用 `actions/create-github-app-token@v3`，排在 checkout、Test、goreleaser 之前；入参是 `vars.APP_CLIENT_ID`、`secrets.APP_PRIVATE_KEY`、`permission-contents: write`；不出现 `owner:`、`repositories:`、`skip-token-revoke`
- [ ] release.yml：goreleaser 步骤的 env 同时有 `GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}` 和来自换令牌步骤输出的 `RELEASE_APP_TOKEN`
- [ ] release.yml：仍有 `run: go test ./...`，`args: release --clean` 不变，触发条件仍是 `v*` 标签
- [ ] .goreleaser.yaml：`homebrew_casks`、`scoops` 两段都有 `token: "{{ .Env.RELEASE_APP_TOKEN }}"` 和 `use_github_app_token: true`，不再有 `goreleaserbot`、`bot@goreleaser.com`
- [ ] .goreleaser.yaml：两段的 `commit_msg_template`、`directory`、`branch: main`、`skip_upload: auto` 和 `prerelease: auto` 都和改动前逐字相同
- [ ] 两个文件里都没有「自带的 token 就够」「不需要额外的 PAT」这类注释
- [ ] `goreleaser check` 和不带令牌的 snapshot 试打包都通过
