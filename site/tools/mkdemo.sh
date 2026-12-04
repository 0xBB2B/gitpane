#!/bin/bash
# 重建截图用的演示仓库 shop-api。用法: mkdemo.sh <目标目录>（旁边另建 <目标目录>.origin.git 作为远端）
set -e
OUT=${1:-}
[ -n "$OUT" ] || { echo "用法: mkdemo.sh <目标目录>" >&2; exit 1; }
case $OUT in /*) ;; *) OUT=$PWD/$OUT ;; esac
if [ -e "$OUT" ] && [ -n "$(ls -A "$OUT" 2>/dev/null)" ]; then echo "目标目录非空，拒绝执行: $OUT" >&2; exit 1; fi
if [ -e "$OUT.origin.git" ]; then echo "远端目录已存在，拒绝执行: $OUT.origin.git" >&2; exit 1; fi
mkdir -p "$OUT"; cd "$OUT"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git init -q -b main
git config user.name Mika; git config user.email mika@example.com; git config commit.gpgsign false
when(){ python3 -c 'import sys,datetime as d;n,t=sys.argv[1].split();print((d.datetime.now()-d.timedelta(days=int(n))).strftime("%Y-%m-%dT")+t+":00")' "$1"; }
c(){ # c 天数 作者 消息
  export GIT_AUTHOR_DATE=$(when "$1") GIT_COMMITTER_DATE=$(when "$1") GIT_AUTHOR_NAME=$2 GIT_COMMITTER_NAME=$2
  git add -A; git commit -q -m "$3"; }
m(){ # m 天数 作者 分支 消息
  export GIT_AUTHOR_DATE=$(when "$1") GIT_COMMITTER_DATE=$(when "$1") GIT_AUTHOR_NAME=$2 GIT_COMMITTER_NAME=$2
  git merge -q --no-ff "$3" -m "$4"; }
w(){ mkdir -p "$(dirname "$1")"; cat > "$1"; }

w README.md <<'X'
# shop-api

Order and payment service.
X
w go.mod <<'X'
module example.com/shop-api

go 1.24
X
w docs/old.md <<'X'
Draft notes, superseded by README.
X
w cmd/server/main.go <<'X'
package main

import (
	"log"
	"net/http"

	"example.com/shop-api/internal/order"
)

func main() {
	mux := http.NewServeMux()
	order.Register(mux)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
X
w internal/order/order.go <<'X'
package order

import (
	"encoding/json"
	"net/http"
)

type Order struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Register mounts the order endpoints on mux.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders/{id}", get)
}

func get(w http.ResponseWriter, r *http.Request) {
	o := Order{ID: r.PathValue("id")}
	_ = json.NewEncoder(w).Encode(o)
}
X
c "34 10:00" Mika "init: project skeleton"

cat >> README.md <<'X'

## Endpoints

- `GET /orders/{id}`
X
c "33 11:00" Ren "docs: list endpoints"

git switch -q -c feature/payment
w internal/payment/payment.go <<'X'
package payment

import "errors"

var ErrDeclined = errors.New("payment declined")

// Charge bills an order.
func Charge(orderID string, cents int64) error {
	if cents <= 0 {
		return ErrDeclined
	}
	return nil
}
X
c "30 10:00" Ren "feat(payment): charge orders"

git switch -q main
sed -i.bak 's/o := Order{ID: r.PathValue("id")}/o := Order{ID: r.PathValue("id"), Status: "created"}/' internal/order/order.go && rm internal/order/order.go.bak
c "29 11:00" Mika "fix(order): default status to created"

git switch -q feature/payment
w internal/payment/webhook.go <<'X'
package payment

import "net/http"

// Webhook receives gateway callbacks.
func Webhook(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
X
c "29 14:00" Ren "feat(payment): webhook endpoint"

git switch -q -c feature/cart main
w internal/cart/cart.go <<'X'
package cart

type Cart struct {
	Items []string
}

func (c *Cart) Add(id string) { c.Items = append(c.Items, id) }
X
c "28 10:00" Sora "feat(cart): cart model"

git switch -q feature/payment
sed -i.bak 's|^	return nil$|	return nil // TODO: call gateway|' internal/payment/payment.go && rm internal/payment/payment.go.bak
c "28 15:01" Ren "fix(payment): note gateway call"

git switch -q main
m "27 10:00" Mika feature/payment "Merge branch 'feature/payment'"
m "27 11:00" Mika feature/cart "Merge branch 'feature/cart'"
git tag v0.3.0

cat >> internal/cart/cart.go <<'X'

func (c *Cart) Empty() bool { return len(c.Items) == 0 }
X
c "26 10:00" Sora "feat(cart): Empty helper"

git switch -q -c feature/search
w internal/search/search.go <<'X'
package search

import "strings"

// Match reports whether name contains q, ignoring case.
func Match(name, q string) bool {
	return strings.Contains(strings.ToLower(name), strings.ToLower(q))
}
X
c "22 10:00" Sora "feat(search): name matching"
cat >> internal/search/search.go <<'X'

const PageSize = 20
X
c "22 11:00" Sora "feat(search): paginate results"

git switch -q main
sed -i.bak 's|ListenAndServe(":8080", mux)|ListenAndServe(addr(), mux)|' cmd/server/main.go && rm cmd/server/main.go.bak
c "22 12:00" Mika "chore: move listen address to env"

git init -q --bare "$OUT.origin.git"
git remote add origin "$OUT.origin.git"
git push -q -u origin main; git push -q origin feature/search

sed -i.bak 's|		return ErrDeclined|		return ErrDeclined // retried by caller|' internal/payment/payment.go && rm internal/payment/payment.go.bak
c "21 10:00" Ren "feat(payment): retry declined charges"

# 工作区：3 个已暂存、3 个未暂存
git rm -q docs/old.md
python3 - <<'X'
p="internal/order/order.go"; s=open(p).read()
s=s.replace('\to := Order{ID: r.PathValue("id"), Status: "created"}\n',
'''\tid := r.PathValue("id")
\tif id == "" {
\t\thttp.Error(w, "missing id", http.StatusBadRequest)
\t\treturn
\t}
\to := Order{ID: id, Status: "created"}
\tw.Header().Set("Content-Type", "application/json")
''')
open(p,"w").write(s)
X
w internal/payment/refund.go <<'X'
package payment

// Refund returns money for an order.
func Refund(orderID string, cents int64) error {
	return nil
}
X
git add internal/order/order.go internal/payment/refund.go
sed -i.bak 's|	order.Register(mux)|	order.Register(mux)\
	mux.HandleFunc("POST /payment/webhook", payment.Webhook)\
	log.Println("listening on", addr())|' cmd/server/main.go && rm cmd/server/main.go.bak
echo "- \`POST /payment/webhook\`" >> README.md
w internal/order/order_test.go <<'X'
package order

import "testing"

func TestDefaultStatus(t *testing.T) {
	o := Order{ID: "1", Status: "created"}
	if o.Status != "created" {
		t.Fatal(o.Status)
	}
}
X
git log --graph --oneline --all | head -20; git status --short
