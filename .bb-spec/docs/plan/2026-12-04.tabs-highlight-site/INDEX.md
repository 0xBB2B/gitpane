# tabs-highlight-site 实施计划
## 阶段 1：gitpane 本身
- [01-tab-order](01-tab-order.md) — 标签改成 图谱/变更/文件，按键、Tab、启动页、文案跟着改
- [02-syntax-highlight](02-syntax-highlight.md) — 文件页后台算语法高亮，算好后原位上色
## 阶段 2：官网
- [03-screenshot-pipeline](03-screenshot-pipeline.md) — 一条命令建演示仓库、截全部截图 [依赖: 01-tab-order, 02-syntax-highlight]
- [04-demo-files-screen](04-demo-files-screen.md) — 演示加文件页和可点区域，按键 1/2/3 [依赖: 03-screenshot-pipeline]
