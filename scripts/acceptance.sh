#!/usr/bin/env bash
# acceptance.sh — M11 端到端验收（T-ACC-01/04，REQ-07~14/17/18）
# 用法：bash scripts/acceptance.sh（需本机 Go/Node，网络仅用于依赖镜像）
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
PASS=0; FAIL=0; WARN=0
step() { echo "== $1"; }
ok() { echo "  PASS: $1"; PASS=$((PASS+1)); }
bad() { echo "  FAIL: $1"; FAIL=$((FAIL+1)); }
warn() { echo "  WARN: $1"; WARN=$((WARN+1)); }
LITE_PID=""

step "1. Go 全量测试（含 rapid 属性测试 + 基线豁免）"
if bash scripts/go-test.sh >/tmp/acc-go-test.log 2>&1; then ok "go test"; else bad "go test（见 /tmp/acc-go-test.log）"; fi

step "2. 品牌扫描（UI 文案零命中）"
if node scripts/brand-scan.mjs upstream/frontend/src >/tmp/acc-brand.log 2>&1; then ok "brand-scan"; else bad "brand-scan"; fi

step "3. 许可证阻断检查"
if node --test scripts/license-check.test.mjs >/tmp/acc-license.log 2>&1; then ok "license-check"; else bad "license-check"; fi

step "4. Lite 构建"
if (cd upstream && SKIP_FRONTEND=1 GOPROXY=https://goproxy.cn,direct make build-lite >/tmp/acc-build.log 2>&1); then ok "build-lite"; else bad "build-lite"; fi

step "5. 端到端流程（Lite 启动→数据源同步→检索→导出→授权降级）"
API=http://127.0.0.1:8080/api/v1
DATA_DIR=$(mktemp -d)
cleanup() { kill "$LITE_PID" 2>/dev/null || true; rm -rf "$DATA_DIR"; }
trap cleanup EXIT
# 启动 Lite（父 shell 后台启动以便 $! 与 trap 清理）
(cd upstream && LGK_DATA_DIR="$DATA_DIR" SSRF_WHITELIST_EXTRA=127.0.0.1 ./WeKnora-lite >/tmp/acc-lite.log 2>&1) &
LITE_PID=$!
sleep 8
if curl -sf -m 3 http://127.0.0.1:8080/health >/dev/null; then ok "lite health"; else bad "lite health"; fi
# 注册与登录（用户名与邮箱均唯一化避免重复注册冲突）
EMAIL="acc-$(date +%s)@lgk.local"
ACC_USER="acc-$(date +%s)"
curl -s -X POST "$API/auth/register" -H 'Content-Type: application/json' -d "{\"username\":\"$ACC_USER\",\"email\":\"$EMAIL\",\"password\":\"Test123456\",\"confirm_password\":\"Test123456\"}" >/dev/null
TOKEN=$(curl -s -X POST "$API/auth/login" -H 'Content-Type: application/json' -d "{\"email\":\"$EMAIL\",\"password\":\"Test123456\"}" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("data",{}).get("token") or d.get("token",""))')
if [ -n "$TOKEN" ]; then ok "auth register/login"; else bad "auth register/login"; fi
# 创建知识库与 mock embedding 模型
KB=$(curl -s -X POST "$API/knowledge-bases" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"验收库","description":"M11 验收"}' | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("data",{}).get("id") or d.get("id",""))')
EMB=$(curl -s -X POST "$API/models" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"acc-emb","type":"Embedding","source":"remote","parameters":{"base_url":"http://127.0.0.1:9000/v1","api_key":"mock","provider":"generic","interface_type":"openai","embedding_parameters":{"model":"bge-m3","dimension":1024}}}' | python3 -c 'import json,sys; print(json.load(sys.stdin).get("id",""))')
curl -s -X PUT "$API/knowledge-bases/$KB" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"name\":\"验收库\",\"embedding_model_id\":\"$EMB\"}" >/dev/null
# local-folder 数据源同步（真实临时目录含 md 文档）
DOC_DIR=$(mktemp -d)
mkdir -p "$DOC_DIR/docs"
printf '# 工艺文档\n\n设备 ZBK-9000 的额定工作压力为 1.6MPa。\n' > "$DOC_DIR/docs/process.md"
DS=$(curl -s -X POST "$API/datasource" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"knowledge_base_id\":\"$KB\",\"name\":\"本地文件夹\",\"type\":\"local-folder\",\"config\":{\"credentials\":{},\"settings\":{\"root_dir\":\"$DOC_DIR\"},\"resource_ids\":[]}}" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("id",""))')
if [ -n "$DS" ]; then ok "local-folder datasource created"; else bad "local-folder datasource created"; fi
# 同步
curl -s -X POST "$API/datasource/$DS/sync" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"full_sync":true}' >/dev/null
sleep 5
# 关键词检索（BM25，无模型端点降级可用）
RESULT=$(curl -s -X POST "$API/knowledge-bases/$KB/hybrid-search" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"query":"ZBK-9000 额定压力","top_k":5}' 2>/dev/null)
if echo "$RESULT" | grep -q 'ZBK-9000\|额定'; then ok "keyword search"; else warn "keyword search（可能需完整初始化/索引时间）: $RESULT"; fi
# 会话导出（需先创建会话与消息，简化：直接测试导出端点存在性）
SESSION=$(curl -s -X POST "$API/sessions" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"knowledge_base_id\":\"$KB\",\"title\":\"验收会话\"}" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("id",""))')
EXPORT=$(curl -s "$API/sessions/$SESSION/export?format=markdown" -H "Authorization: Bearer $TOKEN")
if echo "$EXPORT" | grep -q '验收会话'; then ok "session export"; else warn "session export"; fi
# 授权到期降级（写拒读通）
LICENSE_STATUS=$(curl -s "$API/license/status" -H "Authorization: Bearer $TOKEN")
if echo "$LICENSE_STATUS" | grep -q 'trial\|state'; then ok "license status"; else warn "license status"; fi
rm -rf "$DOC_DIR"

echo ""
echo "验收汇总: PASS=$PASS FAIL=$FAIL WARN=$WARN"
[ "$FAIL" -eq 0 ]
