# 发版用发版 App 推送安装清单：技术决策

## 技术选型
### 1. 发版时用 App 私钥换临时令牌
- 定下的：`actions/create-github-app-token@v3` — 用户采纳 AI 建议
- 候选：
  - actions/create-github-app-token（AI 推荐）：行为：GoReleaser 之前加一步，用 App 的 client ID 和私钥换出只能写 gitpane 的临时令牌，这一步失败时整次发版停下，任务结束后令牌自动作废；代价：工作流里多一个外部 Action，要跟着它的大版本升级；适用场景：在 GitHub Actions 里使用 GitHub App 身份
  - openssl + curl 脚本：行为：约 20 行 shell，用私钥签 JWT，再调接口换令牌；代价：签名格式、时间偏差、令牌作废都要自己处理和测试，私钥会出现在脚本里；适用场景：不允许引入任何第三方 Action 时
- 推荐理由：GoReleaser 官方文档讲 App 令牌时用的就是这个 Action，能和 `commit_author.use_github_app_token` 直接配合，私钥签名不用自己处理。
- 新技术七项：
  - actions/create-github-app-token · CI Action · 来源：Claude 提议
  - 用途：发版时把发版 App 的私钥换成短期安装令牌，交给 GoReleaser 推送 `Casks/` 和 `bucket/`
  - 现有手段为什么不够：workflow 自带的 GITHUB_TOKEN 是 GitHub Actions 机器人的身份，个人仓库不能把它设为规则集豁免（API 返回 422）
  - 替代方案为什么不选：自己写脚本签名，签名和令牌作废都要自己实现和测试，容易出错
  - 版本策略：用最新稳定版 v3.4.0（2026-11-18 发布），钉在完整提交号 `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc` 上，行尾注释 `# v3.4.0`。这一步拿得到 App 私钥，可变的 `@v3` 标签被改指就能偷走私钥（推送前 ocr 审查后由用户决定，2026-12-17）

## 数据结构
> /exec 收尾时从 plan「成品定义」搬入；/revise 改动时同步更新。

### [配置] .github/workflows/release.yml — 用户采纳 AI 建议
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

# 所有发版排成一队，正在跑的和排队中的都不取消：两次发版同时写安装清单，后跑完的旧版本会盖掉新版本；
# 默认只留 1 个排队中的发版，一次推多个标签时前面排队的会被顶掉，所以用 queue: max
concurrency:
  group: release
  cancel-in-progress: false
  queue: max

jobs:
  goreleaser:
    runs-on: ubuntu-latest
    # 发版 App 令牌 1 小时过期，超时前结束，不会留下 Release 建了、安装清单推不上去的半成品
    timeout-minutes: 30
    steps:
      # main 的规则集要求 CI 通过才能更新，只豁免发版 App；自带的 token 推不进 main。
      # 放在最前面：换不出令牌就在测试和编译之前失败，不会先建出 Release。
      # 本任务能读到发版 App 的私钥和令牌，所有 Action 都钉在完整提交号上，防止上游标签被改指
      - name: 换出发版 App 的令牌
        id: release-app
        uses: actions/create-github-app-token@f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc # v3.4.0
        with:
          client-id: ${{ vars.APP_CLIENT_ID }}
          private-key: ${{ secrets.APP_PRIVATE_KEY }}
          permission-contents: write

      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6.1.0
        with:
          fetch-depth: 0 # changelog 需要完整历史

      - uses: actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0
        with:
          go-version-file: go.mod
          cache: false # 不恢复其他 workflow 建的 Go 缓存，防止被篡改的缓存带进能拿到令牌的任务

      - name: Test
        run: go test ./...

      - uses: goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de # v7.3.0
        with:
          distribution: goreleaser
          version: v2.20.6
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          RELEASE_APP_TOKEN: ${{ steps.release-app.outputs.token }}
```

### [配置] .goreleaser.yaml 的 homebrew_casks、scoops — 用户采纳 AI 建议
```yaml
# .goreleaser.yaml 第 59-60 行的注释替换为：
# Homebrew cask 和 Scoop 清单都写回本仓库（Casks/、bucket/ 目录），不需要单独的 tap / bucket 仓库。
# main 有必过 CI 的规则集，只豁免发版 App，所以这两处用发版 App 的令牌（release.yml 换出的 RELEASE_APP_TOKEN）推送，
# 提交的作者和提交者由 GitHub 填成发版 App 的机器人并签名（use_github_app_token）。

# homebrew_casks[0] 与 scoops[0] 的 repository / commit_author 两段都替换为（其余字段不动）：
    repository:
      owner: "0xBB2B"
      name: gitpane
      branch: main
      token: "{{ .Env.RELEASE_APP_TOKEN }}"
    commit_author:
      use_github_app_token: true
```

### [配置] GitHub 规则集「main 合并前必须通过 CI」（id 29796087） — 用户采纳 AI 建议
```json
// PUT repos/0xBB2B/gitpane/rulesets/29796087 的请求体
// 发版 App：0xBB Release，App ID 6267373
{
  "name": "main 合并前必须通过 CI",
  "target": "branch",
  "enforcement": "active",
  "conditions": {"ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []}},
  "bypass_actors": [
    {"actor_id": 6267373, "actor_type": "Integration", "bypass_mode": "exempt"}
  ],
  "rules": [{
    "type": "required_status_checks",
    "parameters": {
      "strict_required_status_checks_policy": false,
      "do_not_enforce_on_create": false,
      "required_status_checks": [
        {"context": "test (ubuntu-latest)"},
        {"context": "test (windows-latest)"},
        {"context": "test (macos-latest)"},
        {"context": "goreleaser-check"}
      ]
    }
  }]
}
```
