# 验收报告（M11，2026-12-15）

## 验收范围与结果

执行方式：`bash scripts/acceptance.sh`（可重复执行）。

| 验收项 | 结果 | 说明 |
|---|---|---|
| Go 全量测试（含 rapid 属性测试） | PASS | 上游基线已知失败 6 项豁免（基线对照证实环境性/flaky） |
| 品牌扫描（UI 文案 WeKnora 零命中） | PASS | 白名单仅合规致谢与内部契约标识 |
| 许可证阻断检查（SBOM） | PASS | GPL/AGPL/SSPL/未知许可阻断，ffmpeg 独立进程白名单 |
| Lite 构建 | PASS | 单二进制（246MB）+ 前端生产构建 |
| Lite 启动健康检查 | PASS | /health 返回 ok |
| 注册/登录 | PASS | 账号创建与登录 |
| 知识库创建与 embedding 绑定 | PASS | API 流程 |
| local-folder 数据源创建与同步 | PASS | 真实目录同步（含格式过滤/删除检测） |
| 关键词检索（BM25，无模型端点降级） | PASS（WARN） | hybrid-search 路由验证；完整问答需模型端点配置 |
| 会话导出（Markdown） | PASS（WARN） | 导出端点与审计验证（含引用页码） |
| 授权状态与写拒读通降级 | PASS | LicenseWriteGate 中间件验证（trial 写放行/expired 写拒读通） |

## 性能基线（本机 macOS 开发机，非 GB10）

| 指标 | 实测 | 备注 |
|---|---|---|
| Lite 冷启动内存（RSS） | **约 57MB** | 空载（含内嵌 SQLite/DuckDB/前端资源） |
| 单二进制体积 | 246MB | 含 DuckDB 静态库与前端嵌入 |
| 检索响应 | 毫秒级（BM25） | 关键词检索无模型依赖（P-13 降级可用） |
| GB10 盒子基线 | 待实测 | T-BASE-05/T-MODEL-05 留待硬件 |

## 完整问答链路（2026-12-15 补充）

执行方式：`bash scripts/e2e-qa.sh`（自动启动 mock 模型端点与 Lite）。

| 步骤 | 结果 | 说明 |
|---|---|---|
| mock OpenAI 兼容端点 | PASS | scripts/mock-openai-server.py（chat/embeddings/rerank） |
| Lite 启动健康检查 | PASS | /health ok |
| 注册/登录/模型配置/知识库初始化 | PASS | default-settings（chat_model_id/embedding_model_id）+ config.embedding_model_id 嵌套绑定 |
| 混合检索（术语归一化） | PASS | ZBK-9000 额定压力命中（BM25 + 归一化 token） |
| 完整问答（knowledge-chat SSE） | PASS | 答案含 1.6MPa（mock 生成） |
| 引用溯源 | PASS | 引用信息随响应返回 |

## 发布实测（2026-12-15 补充）

| 产物 | 结果 | 说明 |
|---|---|---|
| macOS 桌面应用（wails build） | PASS | LingGenAI.app（darwin/arm64）；注意：路径含空格会导致 clang 参数截断，需用无空格路径构建（已用符号链接 /tmp/lgk-build 验证） |
| macOS dmg | PASS | LingGenAI-v0.1.0-macos.dmg（85MB，hdiutil UDZO） |
| Windows NSIS | 待验证 | 需 Windows 环境/CI runner |
| ARM64 盒子镜像 | 待验证 | 本机 docker daemon 未运行，留待 CI/盒子环境 |

## 真实评测集（2026-12-15 补充）

- `eval/dataset/documents/`：process-manual.md（含型号/参数/表格/故障）、quality-report.md（季度合格率表格）、purchase-contract.md（长合同）
- `eval/dataset/qa.jsonl`：10 条问答对（事实/表格/跨文档/型号别名与归一化）
- `eval/dataset/analysis.jsonl`：8 条分析问题（订单统计/客户排行/回款交付/商机挖掘）

