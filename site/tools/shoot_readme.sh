#!/bin/bash
# 截 README 用的 3 张图的终端原始输出：graph / changes（128x30），picker（100x17）
# 用法: shoot_readme.sh <gitpane 可执行文件> <演示仓库目录> <输出目录>
set -e
BIN=$(realpath "$1"); DEMO=$(realpath "$2"); OUT=$3; mkdir -p "$OUT"
TMP=$(mktemp -d)
SOCK="$TMP/tmux.sock"
trap 'tmux -S "$SOCK" kill-server 2>/dev/null || true; rm -rf "$TMP"' EXIT
click(){ tmux -S "$SOCK" send-keys -t w -l $'\e[<0;'"$1"';'"$2"'M'; tmux -S "$SOCK" send-keys -t w -l $'\e[<0;'"$1"';'"$2"'m'; sleep 0.7; }
key(){ tmux -S "$SOCK" send-keys -t w "$@"; sleep 0.5; }
cap(){ tmux -S "$SOCK" capture-pane -p -e -N -t w > "$OUT/$1"; }
start(){ # start 语言 列 行
  tmux -S "$SOCK" kill-server 2>/dev/null || true; sleep 0.4
  LANG=C.UTF-8 tmux -u -S "$SOCK" -f /dev/null new-session -d -s w -x "$2" -y "$3" \
    sh -c 'cd "$1" && shift && exec env "$@"' sh "$DEMO" LANG=C.UTF-8 TERM=xterm-256color COLORTERM=truecolor GITPANE_THEME=dark XDG_CONFIG_HOME="$TMP/cfg" HOME="$TMP/cfg" "$BIN" --lang $1
  sleep 1.8; }
rowof(){ tmux -S "$SOCK" capture-pane -p -t w | grep -n -m1 "$1" | cut -d: -f1; }
clickrow(){ local r; r=$(rowof "$2"); [ -n "$r" ] || { echo "找不到行: $2（语言 ${L}）" >&2; exit 1; }; click "$1" "$r"; }
rclick(){ local x; x=$(tmux -S "$SOCK" capture-pane -p -t w | sed -n 2p | python3 -c "import sys,unicodedata as u;l=sys.stdin.read().rstrip();print(sum(2 if u.east_asian_width(c) in 'WF' else 1 for c in l)-1)"); click "$x" 2; }
for L in zh-CN zh-TW en ja ko; do
  start $L 128 30
  key G; sleep 1; clickrow 70 'README.md'; sleep 0.5; cap $L-graph.ansi  # 最早的提交是多文件提交，默认折叠，点开第一个文件
  key 2; sleep 1; key j; key j; key j; sleep 0.6; cap $L-changes.ansi
  start $L 100 17
  rclick; sleep 0.5; click 10 6; click 10 7; key k; cap $L-picker.ansi
  echo "$L done"
done
