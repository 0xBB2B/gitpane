---
name: 02-config-panel
description: 按 C 打开的 git 配置面板：布局、用户名邮箱两层显示与修改、非仓库状态、入口提示与帮助页
---
# 配置面板与用户名、邮箱

## 目标
按大写 C 打开全屏「git 配置」面板，显示并修改 user.name、user.email 的仓库级和全局两层；状态栏、选择仓库面板、帮助页都能看到入口。远程组在本 plan 里只显示列表，新增、改地址、删除由 03-config-remote 做。

## 业务规则（来源：PRD 01-identity）
- 打开与关闭：大写 C 在图谱、变更、文件三页，「这里还不是 Git 仓库」界面，以及选择仓库面板里都能打开，面板盖住整屏；Esc、q、C、点「返回」关闭，回到打开前的界面（从选择仓库面板打开的回到选择仓库面板）。
- 第 1 行底色 bar：左边 ` git 配置 `（accent 底、on-accent 粗体）+ 当前目录路径（text-muted）；右边（warning）在仓库里写「N 个远程」或「没有远程」，不在仓库里写「这里不是 Git 仓库，只有全局配置」。
- 第 2 行操作提示（text-faint）：在仓库里「↑↓ 或单击选择 · 回车修改 · a 新增远程 · x 删除远程 · Esc 返回」，不在仓库里「↑↓ 或单击选择 · 回车修改 · Esc 返回」。
- 三组依次是「用户名  user.name」「邮箱  user.email」「远程  remote」，组间不空行。分组标题缩进 2 列，中文名 warning 粗体、键名 text-faint；光标跳过标题行，点标题没有反应。
- 用户名、邮箱各有「仓库级」「全局」两行（层名 text-muted）+ 值；没设写「（未设置）」（text-faint）。生效值来自哪一层，那一行就是生效行：前面 ` ● `，值 success 粗体，行右边「生效」。全局有值但被仓库级盖住：值 text 色，右边「已被仓库级覆盖」（text-faint）。
- 两层都没设、也没有生效值：标题右边「两层都没设置」（warning）。两层都没设、但有其他来源的生效值：标题右边「生效值来自其他配置：」（text-faint）+ 值（success 粗体），只能看。仓库级或全局有值、但生效值来自其他来源时：标题右边同样写「生效值来自其他配置：值」，有值的行右边写「已被其他配置覆盖」（text-faint），两行都不标「生效」。
- 打开时光标在第一个可选行；↑↓、j k 移动；单击一行只移光标；光标行 selected 底色，值或名字加粗。
- 列表状态按钮：「✎ 修改」（主按钮）「+ 新增远程」「✕ 删除远程」（危险按钮，只在光标停在远程行时出现）「返回」；不在仓库里只有「✎ 修改」「返回」。最后一行说明：在仓库里「仓库级的值优先于全局 · 把值清空再保存 = 删除这一层的配置」，不在仓库里「把值清空再保存 = 删除全局的这项配置」；有消息时显示消息。
- 修改：光标在用户名或邮箱某行，回车或点「✎ 修改」；光标在哪行就改哪层。第 2 行「回车保存 · 把值清空再保存 = 删除这一层的配置 · Esc 取消」；最后一行输入框，标签「user.name · 仓库级」/「user.name · 全局」（邮箱写 user.email，warning 粗体），预填这一层现在的值；按钮「✓ 保存到仓库级」或「✓ 保存到全局」、「取消」。Esc 或「取消」不保存回列表。
- 保存：非空回车 → 写入这一层，消息「已保存仓库级的 user.name」/「已保存全局的 user.name」（success），回列表并按新值重新显示。输入框为空时框里提示「已清空：回车后删除仓库级的 user.name」（层、键按实际），回车 → 删除这一层，消息「已删除仓库级的 user.name」，本来没设也一样。写入失败：最后一行显示 git 报错（danger），配置不变，回列表。
- 不在仓库里：只有用户名、邮箱两组，每组只有「全局」一行；没有远程组；a、x 无反应。全局没设、也没有生效值时，标题右边写「没有设置」（warning）。
- 远程组（本 plan 只显示）：每个远程一行，名字 branch 色 + 地址 text 色，地址原样显示；没有远程时一行「（没有远程，按 a 新增）」（text-faint）。
- 状态栏右边「C 配置」排在「? 帮助」前面，三个标签页和「这里还不是 Git 仓库」界面都有；点它等于按 C。选择仓库面板第 2 行提示末尾加「 · C 配置」。帮助页「通用」组 `o` 下面新增 `C`「查看 / 修改 git 配置（用户名、邮箱、远程）」。
- 所有新增文字在 zh-TW、en、ja、ko 四个 catalog 里都有译文。深色、浅色只换颜色。

## 涉及文件
- internal/ui/config.go（新建）
- internal/ui/config_test.go（新建）
- internal/ui/model.go（修改：Model 加配置面板状态字段）
- internal/ui/update.go（修改：按键、鼠标路由加配置面板分支；handleKey 加 "C"；选择仓库面板里按 C）
- internal/ui/view.go（修改：View() 路由加配置面板；状态栏 tail 加「C 配置」并登记点击区；帮助页通用组加 C）
- internal/ui/repos.go（修改：第 2 行提示末尾加「 · C 配置」；handleRepoKey 里 C 打开面板）
- internal/i18n/catalog_en.go、catalog_ja.go、catalog_ko.go、catalog_zh_tw.go（修改：新增文案译文）

## 函数清单
### internal/ui/config.go
| 函数名 | 职责 |
|---|---|
| `cfgState` 结构 | 面板状态：是否打开、光标、行列表、是否在仓库里、编辑中的行、读到的身份和远程、打开前是否在选择仓库面板 |
| `cfgRow` 结构 | 面板的一行：分组标题 / 身份行（键 + 层）/ 远程行 / 「没有远程」占位行 |
| `(m *Model) openConfig` | 按 C 时调用：记下来源界面，异步读身份和远程，打开面板 |
| `(m *Model) closeConfig` | 关闭面板，回到打开前界面 |
| `(m *Model) loadConfigCmd` | 返回异步读取身份（`gitx.ReadIdentity`）和远程（`Repo.Remotes`）的 tea.Cmd |
| `cfgLoadedMsg` | 读取完成的消息，带身份、远程或错误 |
| `(m *Model) buildConfigRows` | 按是否在仓库、身份、远程生成行列表 |
| `(m *Model) handleConfigKey` | 面板按键：列表状态下移动、回车、Esc/q/C；编辑状态交给 textinput |
| `(m *Model) handleConfigMouse` | 点行只移光标、点标题无反应、点按钮行按按钮 id 执行 |
| `(m *Model) beginConfigEdit` | 进入身份行的修改，设置输入框标签、预填值 |
| `(m *Model) saveConfigEdit` | 回车保存：调 `gitx.SetConfig`，按空值与否给出保存或删除消息，完成后重新读取 |
| `configButtons` | 按状态返回底部按钮 |
| `(m Model) viewConfig` | 渲染整个面板 |
| `configDir` | 返回读写配置用的目录：在仓库里是仓库根，不在仓库里是启动目录 |

### internal/ui/update.go、view.go、repos.go
| 函数名 | 职责 |
|---|---|
| Update 按键 / 鼠标路由 | 在 repoPicking 之前加 cfg 打开时的分支 |
| `handleKey` | 加 "C" → openConfig |
| `handleRepoKey` | 加 "C" → openConfig（关掉后回选择仓库面板） |
| `handleMouse` | 状态栏行点在「C 配置」区间 → openConfig |
| `View` | cfg 打开时渲染 viewConfig |
| 状态栏渲染 | tail 里在「? 帮助」前加「C 配置」，记下它的横向区间供点击判定 |
| `viewHelp` | 通用组 o 下面加 C |

## 协作关系
- openConfig → loadConfigCmd →（gitx.ReadIdentity、Repo.Remotes）→ cfgLoadedMsg → buildConfigRows。
- saveConfigEdit → gitx.SetConfig → 完成后 loadConfigCmd 重新读取，再 setMsg。
- 输入框复用 Model 唯一的 `m.input`（textinput），与提交、打标签同一套。
- 按钮用 view.go 现有 `button` / `place` / `hit` / `renderButtons`。分组标题、光标跳过标题的写法参照 picker.go 的 pickRow header 写法。

## 验证方式
- 测试入口：ui 包内用 `newRepoModel`、`press`、`runes`、`key`、`click`、`drain` 驱动 Model，`ansi.Strip(m.View())` 断言画面；非仓库用 m.repo 为空的 Model（参照 repos_test.go）。
- 测试输入：临时仓库；`isolateConfig` 之外再设 `GIT_CONFIG_GLOBAL=<临时文件>`、`GIT_CONFIG_NOSYSTEM=1`；需要时用 git 命令预设两层值或注入 GIT_CONFIG_COUNT。
- 预期结果：
- [ ] 三个标签页、非仓库界面、选择仓库面板按 C 都打开面板（画面含「git 配置」）；Esc、q、C、点「返回」都关闭，回到原界面；从选择仓库面板打开的关掉后仍是选择仓库面板。
- [ ] 有 2 个远程时第 1 行含「2 个远程」；没有远程含「没有远程」；非仓库含「这里不是 Git 仓库，只有全局配置」。
- [ ] 第 2 行提示两种状态各与规则一致。
- [ ] 只设全局 user.name：「仓库级」行「（未设置）」，「全局」行含「●」和「生效」；两层都设：「全局」行含「已被仓库级覆盖」。
- [ ] 两层都没设 user.email 时邮箱标题行含「两层都没设置」；注入 GIT_CONFIG_* 后含「生效值来自其他配置：ci@example.com」。
- [ ] 光标从用户名「全局」行按 ↓ 到邮箱「仓库级」行；点分组标题光标不动；单击某行只移光标不进入修改。
- [ ] 光标在用户名行时无「删除远程」按钮；非仓库只有「修改」「返回」。
- [ ] 在用户名「仓库级」行回车，画面含「user.name · 仓库级」和「保存到仓库级」；输入 Zhang San 回车后含「已保存仓库级的 user.name」，`git config --local user.name` 是 Zhang San。
- [ ] 清空后画面含「已清空：回车后删除仓库级的 user.name」；回车后含「已删除仓库级的 user.name」，`git config --local --get user.name` 退出码 1；对没设的层同样操作消息相同。
- [ ] Esc 取消修改后值不变。
- [ ] 全局配置文件只读（Windows 跳过）时保存全局，最后一行显示 git 报错，值不变。
- [ ] 非仓库面板只有两行「全局」、无远程组，按 a、x 画面不变。
- [ ] 状态栏含「C 配置」且在「? 帮助」左边；点「C 配置」打开面板。选择仓库面板第 2 行以「· C 配置」结尾。帮助页通用组 `o` 的下一行是 `C`。
- [ ] i18n 现有测试（catalog 键齐全、无多余键、占位符一致）通过；`--lang en` 下面板无简体中文残留。
