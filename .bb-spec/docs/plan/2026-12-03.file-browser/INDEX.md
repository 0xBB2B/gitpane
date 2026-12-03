# file-browser 实施计划
## 阶段 1：骨架与数据
- [tab-order](01-tab-order.md) — 三个标签页、按键、帮助页、layout.json 新增 files 键
- [disk-files](02-disk-files.md) — gitx 读磁盘目录（含忽略标记）与读文件内容
## 阶段 2：文件页
- [file-tree](03-file-tree.md) — 左侧懒加载目录树、菜单、按钮栏、状态栏、刷新 [依赖: tab-order, disk-files]
- [file-content](04-file-content.md) — 右侧文件内容与各种异常状态 [依赖: file-tree]
## 阶段 3：工作区
- [worktree-in-files](05-worktree-in-files.md) — 文件页切换工作区并尽量打开同一个文件 [依赖: file-content]
