---
name: ruleset-exempt
description: 维护者建好发版 App 后，把它加为 main 规则集的唯一豁免对象（合并前完成）
---
# 把发版 App 设为规则集豁免

## 目标
main 的规则集「main 合并前必须通过 CI」（id 29796087）只豁免发版 App，其余要求不变。

## 业务规则（来源：PRD push-identity）
- C6：规则集的豁免对象只有发版 App 一个，`actor_type` 是 `Integration`，`bypass_mode` 是 `exempt`。四个必过检查 `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`goreleaser-check` 不变，`strict_required_status_checks_policy` 保持 `false`，作用范围仍是默认分支。
- 维护者自己的合并仍要等四个检查都通过：豁免对象里不能出现管理员角色，也不能出现 GitHub Actions 机器人（App 15368）。
- 前提：维护者已经在网页上建好发版 App，装到了 gitpane，并存好了 `APP_PRIVATE_KEY` 和 `APP_CLIENT_ID`。这一步只有维护者能做，没做完时本 plan 标 blocked，由主对话请维护者完成。
- 必须在本分支合并之前完成，否则合并后的第一次发版推不进 main。

## 涉及文件
无仓库文件，改的是 GitHub 上的仓库设置（规则集）。

## 成品定义
决策人：用户采纳 AI 建议
```json
// PUT repos/0xBB2B/gitpane/rulesets/29796087 的请求体
// <发版 App 的 App ID> 用 `gh api /apps/<发版 App 的 slug> -q .id` 查出
{
  "name": "main 合并前必须通过 CI",
  "target": "branch",
  "enforcement": "active",
  "conditions": {"ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []}},
  "bypass_actors": [
    {"actor_id": <发版 App 的 App ID>, "actor_type": "Integration", "bypass_mode": "exempt"}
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

## 函数清单
无（由主对话执行一次 `gh api`，不写代码）。

## 协作关系
- 执行前，主对话请维护者告知发版 App 的 slug（App 页面地址 `github.com/apps/<slug>` 里的那一段），再用 `gh api /apps/<slug> -q .id` 取 App ID。
- 所有 gh 命令前都要加 `GH_TOKEN=$(gh auth token --hostname github.com -u 0xBB2B || echo invalid)`。
- GitHub 返回 422 说明这个 App 不能作豁免（比如没装到 gitpane）：这一步停下，把原文报告给维护者，不改用其他豁免对象。

## 验证方式
- 测试入口：`gh api repos/0xBB2B/gitpane/rulesets/29796087` 和 `gh api repos/0xBB2B/gitpane/rules/branches/main`
- 测试输入：执行上面的 PUT 之后的线上状态
- 预期结果：只有一个豁免对象，就是发版 App；检查项不变
- [ ] `bypass_actors` 长度为 1，`actor_id` 等于发版 App 的 App ID，`actor_type` 为 `Integration`，`bypass_mode` 为 `exempt`
- [ ] `required_status_checks` 正好是那四个 context，`strict_required_status_checks_policy` 为 `false`，`enforcement` 为 `active`
- [ ] `rules/branches/main` 里仍有这条 `required_status_checks` 规则
