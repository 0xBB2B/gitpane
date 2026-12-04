#!/bin/bash
# 一键重新生成官网演示数据（site/screens/）和 README 截图（docs/screenshots/）。
# 用法: 在仓库根运行 site/tools/regen.sh
# 依赖: tmux、python3、go、Chrome（环境变量 CHROME 可指定路径）。临时文件都放在仓库外，结束时删除。
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
python3 "$HERE/render_png.py" --find-chrome
TMP=$(mktemp -d)
trap 'tmux -L ws kill-server 2>/dev/null || true; tmux -L wp kill-server 2>/dev/null || true; rm -rf "$TMP"' EXIT

cd "$ROOT"
go build -o "$TMP/gitpane" .
bash "$HERE/mkdemo.sh" "$TMP/shop-api" > /dev/null
bash "$HERE/shoot.sh" "$TMP/gitpane" "$TMP/shop-api" dark
bash "$HERE/shoot.sh" "$TMP/gitpane" "$TMP/shop-api" light
bash "$HERE/shoot_readme.sh" "$TMP/gitpane" "$TMP/shop-api" "$TMP/ansi"
python3 "$HERE/render_png.py" "$ROOT" "$TMP/ansi" "$ROOT/docs/screenshots"
