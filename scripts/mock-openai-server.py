#!/usr/bin/env python3
# mock-openai-server.py — OpenAI 兼容 mock 端点（端到端问答链路验证用）
# /v1/chat/completions：返回含引用的固定答案
# /v1/embeddings：返回 1024 维固定向量
# /v1/rerank：返回按原序的重排结果
import json
from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def _json(self, obj):
        raw = json.dumps(obj).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_POST(self):
        length = int(self.headers.get('Content-Length', 0))
        body = self.rfile.read(length)
        try:
            req = json.loads(body or b'{}')
        except Exception:
            req = {}
        if self.path == '/v1/chat/completions':
            content = '根据知识库文档：设备 ZBK-9000 的额定工作压力为 1.6MPa。[1]'
            self._json({
                'id': 'chatcmpl-mock', 'object': 'chat.completion',
                'choices': [{'index': 0, 'message': {'role': 'assistant', 'content': content}, 'finish_reason': 'stop'}],
                'usage': {'prompt_tokens': 100, 'completion_tokens': 30, 'total_tokens': 130},
            })
        elif self.path == '/v1/embeddings':
            inputs = req.get('input', [])
            if isinstance(inputs, str):
                inputs = [inputs]
            self._json({'object': 'list', 'data': [
                {'object': 'embedding', 'index': i, 'embedding': [0.01] * 1024} for i in range(len(inputs))
            ]})
        elif self.path == '/v1/rerank':
            docs = req.get('documents', [])
            self._json({'results': [{'index': i, 'relevance_score': 1.0 - i * 0.01} for i in range(len(docs))]})
        else:
            self.send_error(404)

if __name__ == '__main__':
    HTTPServer(('127.0.0.1', 9000), Handler).serve_forever()
