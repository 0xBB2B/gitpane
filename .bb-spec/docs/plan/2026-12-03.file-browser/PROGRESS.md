# 执行进度
| 序号 | Plan | 状态 | 完成时间 |
|---|---|---|---|
| 01 | tab-order | done | 2026-12-03 |
| 02 | disk-files | done | 2026-12-03 |
| 03 | file-tree | done | 2026-12-03 |
| 04 | file-content | done | 2026-12-03 |
| 05 | worktree-in-files | done | 2026-12-03 |
## 当前
全部 plan 完成，进入收尾。
## 阻塞
（无）
## 重试与自修（每次记一条）
- disk-files 自修第 1 轮：Review 报 run 未复用、非普通文件（FIFO）卡死、子模块里 check-ignore 失败整层报错、指向目录的符号链接被当成文件（用户 2026-12-03 定：当作目录可展开）；同类位置 gitx.go:280 UntrackedLines；补 3 条测试缺口 — 完成，复查通过（另修正 TestListDirParentIgnoredSkipsGit 改用假 git 脚本）
- file-tree 实现：测试自身 3 处错误由测试代理修正（G 行数、长路径截断、语言未恢复）；撤回实现对日文「（空）」译文的改动 — 完成
- file-tree 自修第 1 轮：刷新把视口拉回光标、折叠不清子目录展开状态、switchRepo 不清文件树、刷新请求叠加旧结果覆盖新结果；2 处 WHAT 注释；render.go buildSGR 未用 k.profile；补 4 条测试缺口 — 复查：5/6 通过，刷新叠加只修一半（代次只丢结果，不防进程叠加）
- file-tree 自修第 2 轮：上一轮刷新读取没回来时不发新一轮 — 完成，复查通过（遗留：enterWorktree 不清 m.files 会让 inflight 卡住，含 leaveGoneWorktree 路径，归 plan worktree-in-files）
- file-content 实现：测试「两位数行号」与默认换行冲突，测试代理改为按行号查找 — 完成
- file-content 自修第 1 轮：按 ← / 鼠标点目录后右侧不回到提示；正文颜色应为 text；内容行与提示行排版未按 DESIGN.md 第 7 节（用户确认过的原型）；1 MB 短行文件每轮刷新重建 50 万行；补 ←/点目录、繁体已删除两条测试 — 完成，复查通过（另删掉无人使用的 dWarn）
- worktree-in-files 实现：测试点按钮坐标按字符数算（中文占 2 格）由主窗口改为 textWidth；补「无按钮时横线画到右端」断言 — 完成
- tab-order 补测试缺口（标签栏点击、图谱页按 b、文件页调比例按键）+ 修 view.go:75 过期注释 — 完成，复查通过
## 无关发现（发现一条记一条）
- README*.md:138 快捷键表仍写 Tab 1 2 切换 变更 / 图谱 — 交 /doc-update 收尾
- update.go:397 文件页按 z 会走变更页的 toggleAllFiles — 已在 plan file-tree 处理
- update.go clickRow 里未使用的 double 变量（`_ = double`）是原有死代码 — 未验证影响，5 分钟
- files.go:302 `text != "" || fc.Text != ""` 前半句多余 — 已在 file-content 自修清理
- view.go:432-441 标签栏右端按钮实际画在命中区域右移 1 格，最右一格点不中（原有提交 b5ea711，已实测）— 约 15 分钟
- 1 MB 每行很短的文件首次打开常驻约 238 MB（每行一个 dline 结构）— 未处理，需要另定是否优化
- gitx/files.go:52 指向目录的软链接可展开，能列出仓库外目录（用户已选当作目录）— 记录
