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
  - 版本策略：最新稳定大版本，写 `@v3`（官方仓库最新是 v3.4.0，2026-11-18 发布），和项目里其他 Action 写大版本号的做法一致
