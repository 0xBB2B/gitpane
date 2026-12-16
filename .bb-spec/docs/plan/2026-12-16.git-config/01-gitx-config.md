---
name: 01-gitx-config
description: gitx 层读写 user.name/user.email 两层配置与生效值，增删改远程，非仓库目录也能读写全局
---
# gitx：读写身份配置与远程

## 目标
gitx 包能读出 user.name、user.email 在仓库级、全局两层的值和 git 实际生效值及其来源层，能写入或删除某一层的值，能列出、新增、改地址、删除远程；全局读写在不是 Git 仓库的目录里也能执行。

## 业务规则（来源：PRD 01-identity、02-remote，TECH.md 第 1 项）
- 生效值和来源层交给 git 判定：执行 `git config --show-scope --get <键>`，输出形如 `global\t<值>`；来源层是 local、global 之外的（system、command 等）都归为"其他来源"。键没有生效值时 git 退出码为 1，这时结果是"没有生效值"，不算错误。
- 仓库级用 `--local`，全局用 `--global` 读这一层自己的值；这一层没设置（退出码 1）就是空，不算错误。
- 写入：`git config --local|--global <键> <值>`。值为空时改成删除：`git config --local|--global --unset <键>`；这一层本来没设置时 git 退出码为 5，视为成功（PRD 01 C12：同样显示「已删除…」，不报错）。
- 不在仓库里时，只能读写全局：命令在给定目录里执行（与现有 `Init` 一样用 cmd.Dir，不用 `-C`），不带 `--local`。
- 远程列表：每个远程的名字和地址，地址和 `git remote -v` 显示的完全一样（取 `git remote get-url <名字>` 或 `git config remote.<名字>.url`），带账号密码也原样返回。
- 新增 `git remote add <名字> <地址>`，改地址 `git remote set-url <名字> <地址>`，删除 `git remote remove <名字>`（git 会连带删掉 `refs/remotes/<名字>/…`）。git 报错时把 git 的报错原文原样返回（如 `fatal: 'bad name' is not a valid remote name`），经现有 `Describe` 能拿到这一行。
- 名字为空、地址为空的检查在界面层做，gitx 不做额外校验，交给 git 判定。
- 所有命令沿用现有的环境变量（GIT_TERMINAL_PROMPT=0、GIT_OPTIONAL_LOCKS=0、LC_ALL=C.UTF-8），用 30 秒超时的 `git()` 那一档。

## 涉及文件
- internal/gitx/config.go（新建）
- internal/gitx/config_test.go（新建）

## 函数清单
### internal/gitx/config.go
| 函数名 | 职责 |
|---|---|
| `Scope` 类型及常量 `ScopeLocal` / `ScopeGlobal` | 表示要读写的层 |
| `Identity` 结构 | 一个键（user.name 或 user.email）的仓库级值、全局值、生效值、生效值来源（local / global / 其他 / 没有） |
| `Remote` 结构 | 一个远程的名字和地址 |
| `ReadIdentity` | 在给定目录里读出 user.name、user.email 两个键的 `Identity`；inRepo 为假时只读全局和生效值 |
| `SetConfig` | 在给定目录里把某个键写到某一层；值为空时删除这一层的这个键，"本来没有"视为成功 |
| `(r *Repo) Remotes` | 按 `git remote` 的顺序列出所有远程及地址 |
| `(r *Repo) AddRemote` | 新增远程 |
| `(r *Repo) SetRemoteURL` | 改远程地址 |
| `(r *Repo) RemoveRemote` | 删除远程 |
| `configGet` | 内部：执行一次 config 读取，退出码 1 视为空值 |

## 协作关系
- `ReadIdentity`、`SetConfig` 是包级函数，用现有的 `run(ctx, dir, …)` 在给定目录执行，界面层在仓库里传仓库根，不在仓库里传启动目录。
- 远程四个方法走现有 `r.git(...)`。
- 外部依赖：系统 git（不低于 2.26，`--show-scope` 需要）。

## 验证方式
- 测试入口：gitx 包级函数 `ReadIdentity`、`SetConfig`，`Repo` 的 `Remotes`、`AddRemote`、`SetRemoteURL`、`RemoveRemote`。
- 测试输入：临时仓库（沿用 files_test.go 的 initFilesRepo 写法）；用 `t.Setenv("GIT_CONFIG_GLOBAL", <临时文件>)` 和 `t.Setenv("GIT_CONFIG_NOSYSTEM", "1")` 隔离全局与系统级配置；"其他来源"用 `GIT_CONFIG_COUNT=1`、`GIT_CONFIG_KEY_0=user.email`、`GIT_CONFIG_VALUE_0=ci@example.com` 注入。
- 预期结果：见下面各项；写入结果用 `git config --local|--global --get` 交叉核对。
- [ ] 只设全局 user.name=张三：仓库级为空、全局为「张三」、生效值「张三」、来源 global。
- [ ] 仓库级 Zhang San + 全局 张三：生效值 Zhang San、来源 local。
- [ ] 两层都没设、环境变量注入 user.email：两层为空，生效值 ci@example.com、来源为"其他"。
- [ ] 两层都没设、也没注入：来源为"没有"，不返回错误。
- [ ] `SetConfig` 写仓库级后 `git config --local user.name` 是新值；写全局同理。
- [ ] `SetConfig` 值为空：这一层被删除；对本来没设的层执行，不返回错误。
- [ ] 全局配置文件不可写（chmod 0444，Windows 跳过）时 `SetConfig` 返回错误，值不变。
- [ ] 在非仓库的临时目录里 `ReadIdentity`（只读全局）和 `SetConfig` 全局都成功。
- [ ] `AddRemote("origin", url)` 后 `Remotes` 返回 origin 和 url；地址 `https://u:tok@example.com/r.git` 原样返回。
- [ ] `AddRemote("bad name", …)` 返回的错误经 `Describe` 是 `fatal: 'bad name' is not a valid remote name`。
- [ ] `SetRemoteURL` 后 `git remote get-url origin` 是新地址。
- [ ] 建好 `refs/remotes/upstream/main` 后 `RemoveRemote("upstream")`，`git for-each-ref refs/remotes/upstream` 没有输出。
