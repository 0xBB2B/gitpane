# 2026-12-16.git-config 实施计划
## 阶段 1：gitx 层
- [01-gitx-config](01-gitx-config.md) — 读写 user.name/user.email 两层配置与生效值，增删改远程
- [04-no-remote-hint](04-no-remote-hint.md) — 推送、拉取、打标签推送没有远程时提示按 C
## 阶段 2：界面
- [02-config-panel](02-config-panel.md) — 配置面板、用户名邮箱两层显示与修改、入口提示 [依赖: 01-gitx-config, 04-no-remote-hint]
- [03-config-remote](03-config-remote.md) — 面板里远程的新增、改地址、删除 [依赖: 02-config-panel]
