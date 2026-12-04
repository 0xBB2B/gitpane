---
name: 02-screenshot-pipeline
description: 演示仓库、官网演示数据、README 截图都由仓库里的脚本一条命令从零生成
date: 2026-12-04
---

# 一条命令重新生成截图

## 用户故事
### P1：作为维护者，我想要界面改了之后一条命令重新生成官网演示和 README 截图，以便不用每次手工重建演示仓库和截图环境

**用例（主路径）**
- 场景：维护者改了 gitpane 的界面，在一台没有演示仓库的 Mac 上更新截图。
- 操作：在仓库根目录编译出 gitpane，然后运行 `site/tools/` 下的那一条命令。
- 预期：命令自动建好演示仓库、截好全部画面、写好所有文件后正常结束；`git status` 只显示 `site/screens/` 和 `docs/screenshots/` 下的文件有变化。

**用例（用户本机有自己的 gitpane 设置）**
- 场景：维护者本机的 gitpane 保存过"关闭自动换行"和自定义的分栏比例。
- 操作：运行同一条命令。
- 预期：截出来的画面都是默认设置的样子（自动换行开启、默认分栏比例），和本机设置无关。

## 约束
- C1 一条命令从零生成：先建演示仓库 shop-api，再生成 `site/screens/` 下 5 种语言 × 深浅色共 10 份演示数据，以及 `docs/screenshots/` 下 5 种语言 × 3 张（changes、graph、picker）共 15 张 PNG。
- C2 演示仓库的内容固定：分支、提交说明、作者、合并、标签、已暂存 3 个和未暂存 3 个改动，与本次确认的截图一致；提交时间按运行当天往前推，使图谱里显示的"N 周前"与本次截图一致。
- C3 截图时 gitpane 读到的界面设置是一份全新的默认设置，与运行者本机保存的设置无关。
- C4 README 截图是带标题栏「gitpane — shop-api」和红黄绿三个圆点的窗口图，2 倍分辨率：changes、graph 为 128 列 × 30 行，picker 为 100 列 × 17 行；graph 图选中最早的提交并展开它的第一个文件 README.md；picker 图勾选 feature/payment 和 feature/cart。
- C5 生成过程中的临时文件（演示仓库、中间截图）都不留在仓库的受控文件里；命令结束后 `git status` 不出现未跟踪的新文件。
- C6 截图依赖的工具只用本机已有的 tmux、python3 和 Chrome，不新增需要安装的依赖。

## 验收
- [ ] C1 在没有演示仓库的情况下运行命令，10 份演示数据和 15 张 PNG 的修改时间都更新，命令退出码为 0。
- [ ] C2 生成的图谱页依次显示与本次确认截图相同的提交说明、分支标签、标签 v0.3.0 和"3 / 4 / 5 周前"。
- [ ] C3 本机预先保存一份"关闭自动换行"的设置后运行命令，生成的变更页、文件页仍是自动换行开启的样子。
- [ ] C4 生成的 PNG 尺寸：changes、graph 为 2314 × 1372，picker 为 1844 × 878；graph 图里 README.md 是展开的。
- [ ] C5 运行后 `git status --short` 只列出 `site/screens/` 和 `docs/screenshots/` 下的已有文件。
- [ ] C6 在只装了 tmux、python3、Chrome 的机器上命令能跑完。

## 验证路径
1. 删掉临时目录里的演示仓库，运行命令 → 退出码 0。
2. `git status --short` → 只有 `site/screens/*.json` 和 `docs/screenshots/*/*.png`。
3. 打开 `docs/screenshots/en/graph.png` → 带窗口外框，README.md 展开，提交时间显示 3～5 weeks ago。
4. 本机保存"关闭自动换行"后重跑 → 截图里的长行仍然折行显示。
