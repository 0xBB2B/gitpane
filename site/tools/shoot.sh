#!/bin/bash
# 为网站的终端演示截取界面（每种语言 6 个：graph / switch / picker / graphf / changes / files），再转成 site/screens/*.json。
#
# 用法: site/tools/shoot.sh <gitpane 可执行文件> <演示仓库目录> [dark|light]
# 深色输出 site/screens/<语言>.json，浅色输出 site/screens/<语言>.light.json
# 需要 tmux、python3。演示仓库只支持 mkdemo.sh 建出来的仓库，因为脚本会点 feature/payment 的 fix 提交。
set -e
BIN=$(realpath "$1"); DEMO=$(realpath "$2"); THEME=${3:-dark}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
TMP=$(mktemp -d)
SOCK="$TMP/tmux.sock"
trap 'tmux -S "$SOCK" kill-server 2>/dev/null || true; rm -rf "$TMP"' EXIT
click(){ tmux -S "$SOCK" send-keys -t w -l $'\e[<0;'"$1"';'"$2"'M'; tmux -S "$SOCK" send-keys -t w -l $'\e[<0;'"$1"';'"$2"'m'; sleep 0.7; }
key(){ tmux -S "$SOCK" send-keys -t w "$@"; sleep 0.5; }
cap(){ tmux -S "$SOCK" capture-pane -p -e -N -t w > "$TMP/$1"; }
# 第一个匹配正则的屏幕行号（从 1 数）
rowof(){ tmux -S "$SOCK" capture-pane -p -t w | grep -n -m1 "$1" | cut -d: -f1; }
# 点屏幕上第一个匹配正则的行（x 列），找不到就报错退出
clickrow(){ local r; r=$(rowof "$2"); [ -n "$r" ] || { echo "找不到行: $2（语言 ${L}）" >&2; exit 1; }; click "$1" "$r"; }
# 点标签栏最右边的按钮（图谱页的「⎇ 全部分支 ▾」）：按显示宽度找到第 2 行最后一个字的位置
rclick(){ local x; x=$(tmux -S "$SOCK" capture-pane -p -t w | sed -n 2p | python3 -c "import sys,unicodedata as u;l=sys.stdin.read().rstrip();print(sum(2 if u.east_asian_width(c) in 'WF' else 1 for c in l)-1)"); click "$x" 2; }
for L in zh-CN zh-TW en ja ko; do
  tmux -S "$SOCK" kill-server 2>/dev/null || true; sleep 0.4
  LANG=C.UTF-8 tmux -u -S "$SOCK" -f /dev/null new-session -d -s w -x 128 -y 30 \
    sh -c 'cd "$1" && shift && exec env "$@"' sh "$DEMO" LANG=C.UTF-8 TERM=xterm-256color COLORTERM=truecolor GITPANE_THEME=$THEME XDG_CONFIG_HOME="$TMP/cfg" HOME="$TMP/cfg" "$BIN" --lang $L
  sleep 1.8
  key G; sleep 1; clickrow 30 'feature/payment.*fix'; cap $L-graph.ansi  # 图谱页，滚到最早，再选中 fix(payment) 那条提交
  key b; sleep 0.6; cap $L-switch.ansi; key Escape; sleep 0.5  # 分支切换面板
  rclick; sleep 0.5; click 10 6; click 10 7; key k; cap $L-picker.ansi  # 右上角的分支筛选面板，勾选两条分支
  key Enter; sleep 1; cap $L-graphf.ansi                     # 只看这两条分支的图谱
  key 2; sleep 1; key j; key j; key j; sleep 0.6; cap $L-changes.ansi  # 变更页，选中一个已暂存的文件
  key 3; sleep 1; key j; key Enter; key j; key j; key Enter; key j; sleep 2.5; cap $L-files.ansi  # 文件页，展开 internal/ order/，选中 order.go，等语法高亮上色
  echo "$L done"
done
tmux -S "$SOCK" kill-server 2>/dev/null || true
SUFFIX=""; [ "$THEME" = light ] && SUFFIX=".light"
python3 "$ROOT/site/tools/ansi2site.py" "$TMP" "$ROOT/site/screens" "$SUFFIX"
rm -rf "$TMP"
