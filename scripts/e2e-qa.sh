#!/usr/bin/env bash
# e2e-qa.sh — 完整问答链路验证（解析→检索→生成→引用溯源）
# 用法：bash scripts/e2e-qa.sh（自动启动 mock 模型端点与 Lite）
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
API=http://127.0.0.1:8080/api/v1
PASS=0; FAIL=0
ok() { echo "PASS: $1"; PASS=$((PASS+1)); }
bad() { echo "FAIL: $1"; FAIL=$((FAIL+1)); }

DATA_DIR=$(mktemp -d)
MOCK_PID=""; LITE_PID=""
cleanup() { kill "$MOCK_PID" "$LITE_PID" 2>/dev/null || true; rm -rf "$DATA_DIR"; }
trap cleanup EXIT

# 1. 启动 mock 模型端点与 Lite
python3 scripts/mock-openai-server.py >/tmp/mock-openai.log 2>&1 &
MOCK_PID=$!
(cd upstream && LGK_DATA_DIR="$DATA_DIR" SSRF_WHITELIST_EXTRA=127.0.0.1 ./WeKnora-lite >/tmp/e2e-lite.log 2>&1) &
LITE_PID=$!
sleep 8
if curl -sf -m 3 http://127.0.0.1:9000/v1/chat/completions -X POST -d '{}' >/dev/null; then ok "mock openai endpoint"; else bad "mock openai endpoint"; fi
if curl -sf -m 3 http://127.0.0.1:8080/health >/dev/null; then ok "lite health"; else bad "lite health"; fi

# 2. 注册/登录/模型配置/知识库初始化
TS=$(date +%s)
EMAIL="qa-$TS@lgk.local"
curl -s -X POST "$API/auth/register" -H 'Content-Type: application/json' -d "{\"username\":\"qa-$TS\",\"email\":\"$EMAIL\",\"password\":\"Test123456\",\"confirm_password\":\"Test123456\"}" >/dev/null
TOKEN=$(curl -s -X POST "$API/auth/login" -H 'Content-Type: application/json' -d "{\"email\":\"$EMAIL\",\"password\":\"Test123456\"}" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("data",{}).get("token") or d.get("token",""))')
if [ -n "$TOKEN" ]; then ok "auth"; else bad "auth"; fi
# 创建 chat 与 embedding 模型（mock 端点）
CHAT=$(curl -s -X POST "$API/models" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"mock-chat","type":"KnowledgeQA","source":"remote","parameters":{"base_url":"http://127.0.0.1:9000/v1","api_key":"mock","provider":"generic","interface_type":"openai"}}' | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("id") or d.get("data",{}).get("id",""))')
EMB=$(curl -s -X POST "$API/models" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"mock-emb","type":"Embedding","source":"remote","parameters":{"base_url":"http://127.0.0.1:9000/v1","api_key":"mock","provider":"generic","interface_type":"openai","embedding_parameters":{"model":"bge-m3","dimension":1024}}}' | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("id") or d.get("data",{}).get("id",""))')
KB=$(curl -s -X POST "$API/knowledge-bases" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"问答验证库","description":"完整链路"}' | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("data",{}).get("id") or d.get("id",""))')
curl -s -X PUT "$API/knowledge-bases/$KB" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"name\":\"问答验证库\",\"config\":{\"embedding_model_id\":\"$EMB\"}}" >/dev/null
# 设置默认 chat/embedding 模型（租户默认设置）
curl -s -X PUT "$API/tenants/kv/default-settings" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"chat_model_id\":\"$CHAT\",\"embedding_model_id\":\"$EMB\"}" >/dev/null

# 3. local-folder 数据源同步
DOC_DIR=$(mktemp -d)
printf '# 工艺手册\n\n设备 ZBK-9000 的额定工作压力为 1.6MPa，一次合格率目标为 98.5%%。\n' > "$DOC_DIR/process.md"
DS=$(curl -s -X POST "$API/datasource" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"knowledge_base_id\":\"$KB\",\"name\":\"本地文件夹\",\"type\":\"local-folder\",\"config\":{\"credentials\":{},\"settings\":{\"root_dir\":\"$DOC_DIR\"},\"resource_ids\":[]}}" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("id") or d.get("data",{}).get("id",""))')
curl -s -X POST "$API/datasource/$DS/sync" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"full_sync":true}' >/dev/null
sleep 6

# 4. 检索验证（BM25 + 术语归一化）
SEARCH=$(curl -s -X POST "$API/knowledge-bases/$KB/hybrid-search" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"query_text":"ZBK-9000 额定压力","top_k":5}')
if echo "$SEARCH" | grep -q 'ZBK-9000\|额定'; then ok "hybrid search（术语归一化命中）"; else bad "hybrid search: $SEARCH"; fi

# 5. 完整问答（SSE 流式）
SESSION=$(curl -s -X POST "$API/sessions" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"knowledge_base_id\":\"$KB\",\"title\":\"问答验证\"}" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("id") or d.get("data",{}).get("id",""))')
ANSWER=$(curl -s -N -m 30 -X POST "$API/knowledge-chat/$SESSION" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"query\":\"ZBK-9000 的额定工作压力是多少？\",\"knowledge_base_ids\":[\"$KB\"]}")
if echo "$ANSWER" | grep -q '1.6MPa'; then ok "QA answer contains 1.6MPa"; else bad "QA answer: $(echo "$ANSWER" | head -c 300)"; fi
# 引用溯源（knowledge_references / source_locators）
if echo "$ANSWER" | grep -q 'knowledge_references\|source_locators\|reference'; then ok "citations present"; else bad "citations missing"; fi
rm -rf "$DOC_DIR"

echo ""
echo "完整问答链路汇总: PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ]
