# 执行进度
| 序号 | Plan | 状态 | 完成时间 |
|---|---|---|---|
| 01 | tab-order | done | 2026-12-03 |
| 02 | disk-files | done | 2026-12-03 |
| 03 | file-tree | done | 2026-12-03 |
| 04 | file-content | pending | — |
| 05 | worktree-in-files | pending | — |
## 当前
准备执行 `04-file-content.md`（Red）。
## 阻塞
（无）
## 重试与自修（每次记一条）
- disk-files 自修第 1 轮：Review 报 run 未复用、非普通文件（FIFO）卡死、子模块里 check-ignore 失败整层报错、指向目录的符号链接被当成文件（用户 2026-12-03 定：当作目录可展开）；同类位置 gitx.go:280 UntrackedLines；补 3 条测试缺口 — 完成，复查通过（另修正 TestListDirParentIgnoredSkipsGit 改用假 git 脚本）
- file-tree 实现：测试自身 3 处错误由测试代理修正（G 行数、长路径截断、语言未恢复）；撤回实现对日文「（空）」译文的改动 — 完成
- file-tree 自修第 1 轮：刷新把视口拉回光标、折叠不清子目录展开状态、switchRepo 不清文件树、刷新请求叠加旧结果覆盖新结果；2 处 WHAT 注释；render.go buildSGR 未用 k.profile；补 4 条测试缺口 — 复查：5/6 通过，刷新叠加只修一半（代次只丢结果，不防进程叠加）
- file-tree 自修第 2 轮：上一轮刷新读取没回来时不发新一轮 — 完成，复查通过（遗留：enterWorktree 不清 m.files 会让 inflight 卡住，含 leaveGoneWorktree 路径，归 plan worktree-in-files）
- tab-order 补测试缺口（标签栏点击、图谱页按 b、文件页调比例按键）+ 修 view.go:75 过期注释 — 完成，复查通过
## 无关发现（发现一条记一条）
- README*.md:138 快捷键表仍写 Tab 1 2 切换 变更 / 图谱 — 交 /doc-update 收尾
- update.go:397 文件页按 z 会走变更页的 toggleAllFiles — 已在 plan file-tree 处理
- update.go clickRow 里未使用的 double 变量（`_ = double`）是原有死代码 — 未验证影响，5 分钟
- gitx/files.go:52 指向目录的软链接可展开，能列出仓库外目录（用户已选当作目录）— 记录
