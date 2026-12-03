# 执行进度
| 序号 | Plan | 状态 | 完成时间 |
|---|---|---|---|
| 01 | tab-order | done | 2026-12-03 |
| 02 | disk-files | done | 2026-12-03 |
| 03 | file-tree | pending | — |
| 04 | file-content | pending | — |
| 05 | worktree-in-files | pending | — |
## 当前
准备执行 `03-file-tree.md`（Red）。
## 阻塞
（无）
## 重试与自修（每次记一条）
- disk-files 自修第 1 轮：Review 报 run 未复用、非普通文件（FIFO）卡死、子模块里 check-ignore 失败整层报错、指向目录的符号链接被当成文件（用户 2026-12-03 定：当作目录可展开）；同类位置 gitx.go:280 UntrackedLines；补 3 条测试缺口 — 完成，复查通过（另修正 TestListDirParentIgnoredSkipsGit 改用假 git 脚本）
- tab-order 补测试缺口（标签栏点击、图谱页按 b、文件页调比例按键）+ 修 view.go:75 过期注释 — 完成，复查通过
## 无关发现（发现一条记一条）
- README*.md:138 快捷键表仍写 Tab 1 2 切换 变更 / 图谱 — 交 /doc-update 收尾
- update.go:397 文件页按 z 会走变更页的 toggleAllFiles — 归 plan file-tree 处理
