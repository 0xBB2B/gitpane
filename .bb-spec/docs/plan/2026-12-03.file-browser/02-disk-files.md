---
name: disk-files
description: gitx 新增读取磁盘目录（含忽略标记）和读取文件内容（1 MB 上限、二进制识别）的能力
---
# 读取磁盘目录与文件内容

## 目标
gitx 能列出工作区里某个目录的直接子项（目录在前、按名字排序、标记是否被 .gitignore 忽略），并能读取一个文件的前 1 MB、识别二进制文件、给出文件大小。

## 业务规则（来源：PRD browse-and-view）
- 列出磁盘上的全部文件和目录，包括 `.` 开头的、被 `.gitignore` 忽略的；不列出 `.git`（工作区根下的 `.git` 目录，以及 linked worktree 根下的 `.git` 文件）。
- 只读请求的那一个目录，不递归：根目录下有 10 万个文件的 `node_modules/` 时，列根目录不读取 `node_modules/` 里面。
- 同一层目录在前、文件在后，各自按名字排序（字节序）。
- 被 `.gitignore` 忽略的条目要带标记；被忽略目录里的子项一律视为被忽略（调用方传入父目录已被忽略时不再调用 git）。
- 判断忽略调用系统 git：`git check-ignore --stdin -z`，一次传入这一层的全部名字；没有任何条目被忽略时 git 退出码为 1，这不算错误。
- 读文件：大小超过 1 MB（1<<20 字节）时只读前 1 MB 并标明已截断，同时给出完整大小；前 8000 字节里含 NUL 字节的视为二进制，不返回内容，只返回大小（沿用 git 判断二进制的做法，和 gitx.go 里 UntrackedLines 用 NUL 判断一致）。
- 目录或文件读不了（如没有权限）时返回系统错误，错误文字里包含系统给出的原因（如 `permission denied`）；路径不存在时返回能被 `errors.Is(err, fs.ErrNotExist)` 识别的错误。
- 读 git 状态时不加锁的现有约定照旧：调用 git 都走 gitx 包内的 `run`（已设置 `GIT_OPTIONAL_LOCKS=0`、`GIT_TERMINAL_PROMPT=0`）。

## 涉及文件
- internal/gitx/files.go — 新建
- internal/gitx/files_test.go — 新建

## 函数清单
### internal/gitx/files.go
| 函数名 | 职责 |
|---|---|
| `Entry` 类型 | 目录子项：名字、相对仓库根的路径（`/` 分隔）、是否目录、是否被忽略 |
| `(r *Repo) ListDir` | 读一个相对路径目录的直接子项，跳过 `.git`，排序，标记忽略 |
| `(r *Repo) ignoredSet` | 调 `git check-ignore --stdin -z` 返回被忽略的路径集合；退出码 1 视为空集合 |
| `FileContent` 类型 | 读文件结果：文本内容、完整大小、是否二进制、是否截断 |
| `(r *Repo) ReadFile` | 读一个相对路径文件的前 1 MB，判断二进制 |

## 协作关系
`ListDir` → `os.ReadDir` + `ignoredSet` → 包内 `run`。`ReadFile` → `os.Open` + 限量读取。由 ui 包的文件页（plan file-tab）在异步 Cmd 里调用。

## 验证方式
- 测试入口：`gitx.Open(dir)` 后调用 `(*Repo).ListDir(rel, parentIgnored)` 和 `(*Repo).ReadFile(rel)`；没有 git 时 `t.Skip`。
- 测试输入：临时目录 `git init`，写入 `.gitignore`（内容 `node_modules/` 和 `.env`）、`.env`、`.github/ci.yml`、`main.go`、`b/`、`a/`、`a.go`、`c.go`、`node_modules/x.js`、空目录 `tmp/`、3 MB 文本文件、含 NUL 的 248 KB 文件、权限 000 的文件和目录（root 用户或 Windows 下跳过权限用例）。
- 预期结果：
- [ ] 列根目录：含 `.env`、`.github`、`.gitignore`、`main.go`，不含 `.git`；顺序为目录在前（`.github`、`a`、`b`、`node_modules`、`tmp`）后文件，各自按名字排序
- [ ] `node_modules` 和 `.env` 标记为被忽略，`main.go` 没有
- [ ] 以"父目录已忽略"列 `node_modules`：`x.js` 被标记忽略
- [ ] 列空目录 `tmp` 返回 0 项、无错误
- [ ] 仓库没有任何被忽略条目时列目录不报错
- [ ] 读 3 MB 文件：内容长度 1<<20，截断为真，大小为 3 MB
- [ ] 读含 NUL 文件：二进制为真，内容为空，大小 248 KB
- [ ] 读、列没有权限的文件 / 目录：错误文字含 `permission denied`
- [ ] 读不存在的路径：`errors.Is(err, fs.ErrNotExist)` 为真
