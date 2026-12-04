---
name: 04-demo-files-screen
description: 演示数据加 files 屏和可点区域，app.js 按键 1 图谱 2 变更 3 文件，提示语与悬停文案补「文件」
---
# 演示里的文件页

## 目标
官网演示能点标签「文件」或按 3 进入文件页，从文件页点标签或按 1 / 2 回到图谱 / 变更页；提示语和悬停提示写到文件页。

## 业务规则（来源：PRD 2026-12-04.site-files-screen / 01-demo-files-screen）
- C1 官网打开时显示图谱页（`site/app.js` 起始屏保持 `graph`）。
- C2 在变更页、图谱页、筛选后的图谱页点标签「文件」或按 3 → 文件页。
- C3 在文件页：点「变更」或按 2 → 变更页；点「图谱」或按 1 → 没有筛选的图谱页；按 3 → 不变。
- C4 文件页的可点区域只有标签「图谱」「变更」两处；在文件页按 b 不变。b 只在 graph、graphf 打开切换分支面板。
- C5 任何非面板屏按 2 → 变更页。在变更页、文件页按 1 → 图谱页；在 graph、graphf 按 1 → 不变。
- C6 两个面板（switch、picker）里按 1、2、3 不变，原有的 Esc / Enter / q / b 行为不变。
- 标签栏顺序由截图决定（gitpane 本身已是 图谱、变更、文件），可点区域的列位置按截图里标签文字的位置算。
- 「文件」标签在 5 种语言里依次是：文件、檔案、Files、ファイル、파일。
- C10 提示语 zh-CN：「这是 gitpane 真实输出的界面，不是图片。点标签「文件」「变更」「图谱」，图谱页底部橙色的「⇄ 切换分支」或右上角蓝色的「全部分支」看看，键盘上的 1、2、3、b、Esc 也能用。」其他 4 种语言照各自现有句式加上「文件」标签，按键写 1、2、3。
- C11 标签「文件」的悬停提示 / 读屏名（`to.files`）：zh-CN「切换到文件页」；zh-TW「切換到檔案頁」；en「Go to Files」；ja「ファイル画面へ」；ko「파일 화면으로」。
- C12 可点区域的样式、悬停描边、首次亮两下都沿用现有按钮，不新增样式。

## 涉及文件
- `site/tools/ansi2site.py`：修改
- `site/app.js`：修改
- `site/tools/gen_i18n.py`：修改
- `site/i18n.js`：由 gen_i18n.py 重新生成
- `site/screens/*.json`：由 03 的 regen.sh 重新生成

## 成品定义
`site/screens/<语言>[.light].json` 的数据格式（修改：新增 files 屏及其可点区域，新增可点目标 `files`）：

```jsonc
{
  "cols": 128,                 // 终端列数
  "rows": 30,                  // 终端行数
  "screens": {                 // 每屏 30 行，每行是一段 HTML（ansi2site.row_html 的输出）
    "files":   ["..."],        // 新增：文件页，展开 internal/order/ 并打开 order.go
    "changes": ["..."],
    "graph":   ["..."],
    "switch":  ["..."],
    "picker":  ["..."],
    "graphf":  ["..."]
  },
  "hot": {                     // 每屏的可点区域：r 行号（0 起）、c 起始列、w 宽度、to 目标屏
    "files":   [{"r": 1, "c": 0, "w": 0, "to": "graph"},   {"r": 1, "c": 0, "w": 0, "to": "changes"}],
    "changes": [{"r": 1, "c": 0, "w": 0, "to": "graph"},   {"r": 1, "c": 0, "w": 0, "to": "files"}],
    "graph":   [{"r": 1, "c": 0, "w": 0, "to": "changes"}, {"r": 1, "c": 0, "w": 0, "to": "files"},
                {"r": 28, "c": 0, "w": 0, "to": "switch"}, {"r": 1, "c": 0, "w": 0, "to": "picker"}],
    "graphf":  [{"r": 1, "c": 0, "w": 0, "to": "graph"},   {"r": 1, "c": 0, "w": 0, "to": "changes"},
                {"r": 1, "c": 0, "w": 0, "to": "files"},   {"r": 28, "c": 0, "w": 0, "to": "switch"},
                {"r": 1, "c": 0, "w": 0, "to": "picker"}],
    "switch":  [{"r": 28, "c": 0, "w": 0, "to": "back"}],
    "picker":  [{"r": 28, "c": 0, "w": 0, "to": "graphf"}]
  }
}
// c、w 的数值由 ansi2site.py 按标签文字在截图里的位置算出，上面的 0 只表示字段存在。
// to 的取值：files、changes、graph、graphf、switch、picker、back（back = 回到打开切换分支面板前的屏）。
```

## 函数清单
### site/tools/ansi2site.py
| 函数名 | 职责 |
|---|---|
| `LABELS` / `SCREENS`（常量） | 各语言加 `files` 标签文字；SCREENS 加 `files` |
| （按语言生成的主循环） | files 屏加「图谱」「变更」两个可点区域；changes 加「图谱」「文件」；graph、graphf 加「文件」 |
### site/app.js
| 函数名 | 职责 |
|---|---|
| keydown 处理 | 1 → files、changes 时到 graph，其他不变；2 → changes；3 → files；b 只在 graph、graphf 打开 switch |
### site/tools/gen_i18n.py
| 函数名 | 职责 |
|---|---|
| 网站文案常量 | 5 种语言的 `hint` 加「文件」、按键写 1、2、3；`to` 加 `files` |

## 协作关系
03 的 shoot.sh 截出 files 屏 → ansi2site.py 写 json（含 hot）→ app.js 读 json，按 `hot` 生成按钮，`aria-label` / `title` 取 i18n.js 的 `to[目标]`；gen_i18n.py 生成 i18n.js。

## 验证方式
- 测试入口：按 `.github/workflows/pages.yml` 的组装方式本地起静态服务，浏览器打开首页终端演示；以及读取生成的 json
- 测试输入：点可点区域；在演示区块上按 1 / 2 / 3 / b / Esc / Enter；切换浅色主题、5 种语言
- 预期结果：
  - [ ] 首屏是 graph。
  - [ ] 在 changes、graph、graphf 上点「文件」或按 3 → files。
  - [ ] 在 files 上：点「变更」/按 2 → changes；点「图谱」/按 1 → graph；按 3、按 b → 不变。
  - [ ] 在 changes 按 1 → graph；在 graphf 按 1 → 不变。
  - [ ] 在 switch、picker 里按 1、2、3 → 不变；Esc 照旧返回。
  - [ ] files 屏的 hot 恰有 2 项（to 为 graph、changes），每项 w > 0。
  - [ ] 鼠标停在「文件」上：zh-CN 的 title 是「切换到文件页」，其他语言是 C11 的句子。
  - [ ] 5 种语言的 hint 都含「文件」的对应写法和 1、2、3。
  - [ ] 浅色主题下 files 屏用 .light.json。
