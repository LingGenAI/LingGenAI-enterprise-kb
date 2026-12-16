# tech.md — 技术栈与选型结论（v2，2026-12-13 修订）

## 修订说明

v1 选定 AnythingLLM。在引入"算力盒子 + 本地小模型"与"数据分析（订单统计/经营分析/商机挖掘）"两项需求后，对 WeKnora 做了仓库级深入核查（LICENSE 原文、docs/LITE.md、datasource 连接器文档、Agent 文档、Makefile），发现其能力较参考文章基准（2026-10~11）已大幅演进，**v2 改选 WeKnora 为二次开发底座**。AnythingLLM 降级为备选（见文末）。

### 第一轮未推荐 WeKnora 的原因与修正

| v1 排除理由 | 本轮核查结果 |
|---|---|
| 项目年轻、生态与插件少 | **已不成立**：39k+ stars、持续高频迭代；内置 11+ 数据源连接器（飞书/Notion/Confluence/语雀/钉钉/Seafile/Nextcloud(WebDAV)/GitLab/RSS 等），含游标增量、删除检测、流式 checkpoint、限流退避 |
| 无桌面形态 | **已不成立**：Lite 单二进制（SQLite + sqlite-vec + FTS5 + 内存队列，零外部依赖）+ `cmd/desktop` 桌面壳（macOS .app 免登录）；官方尚未提供安装包需自行构建——这恰是本项目打包二开工作 |
| 仅 ReAct、能力单薄 | **已不成立**：原生混合检索（向量+BM25+RRF+Rerank）、父子分块、知识图谱（Neo4j 可选）、Wiki、评测（15-evaluation）、MCP Server/Client、API Key、dex OIDC、**内置数据分析师 Agent**（`builtin-data-analyst`：data_schema + data_analysis 工具，当前面向 CSV/Excel）、Apache Doris 后端 |
| 许可证 | 实测为 **MIT 主体 + 第三方组件声明**（GitHub 因非标准模板显示 other，LICENSE 原文确认可闭源商用，需保留声明） |

v1 仅做了元数据级核查便采信文章结论，属于评估不充分，本轮已修正。

## v2 选型对比（按新场景加权）

| 维度 | WeKnora（Go+Vue3） | AnythingLLM（Node+React） |
|---|---|---|
| 许可证 | MIT 主体 ✓ | MIT ✓ |
| 算力盒子 ARM64（DGX Spark/GB10） | 优：Go 交叉编译 + Makefile 原生 `linux/arm64`；Lite 有 systemd unit | 中：Node 可 ARM64，但 LanceDB/原生模块需逐一验证 |
| 本地模型（Ollama/OpenAI 兼容） | 优：31 家厂商目录，Embedding 支持 Ollama/BGE/GTE | 优：多 Provider |
| 混合检索/重排/引用溯源 | **原生具备**（Lite：FTS5+sqlite-vec；标准版：PG pgvector+ParadeDB），术语场景只需增强 | 仅向量，需从零自研双路+融合+FTS5 中文分词 |
| 连接器框架 | **原生成熟框架**，自研邮件/企微/ERP 连接器可直接挂入 `internal/datasource/connector/` | 插件机制较简，框架需自建 |
| 数据分析 | **已有数据分析师 Agent + Agent 工具框架 + 沙箱**，扩展 Text2SQL/语义层即可覆盖经营分析 | 无 BI 基础，Agent 技能需自建分析全链 |
| 企业平台集成 | dex OIDC + API Key + MCP + 共享空间 | 多 Provider + 简单角色，OIDC 需自研 |
| 桌面安装包成熟度 | 弱：桌面壳需自行构建 Windows/macOS 安装包 | **强：官方桌面产品成熟** |
| 权限协作 | 标准版多空间/共享空间 + 空间级隔离 | admin/manager/default 三级 |
| 个人开发者单栈成本 | Go（后端/连接器/桌面壳）+ Vue3/TS（前端），两类语言 | Node 前后端+Electron 同语言，略优 |

结论：桌面安装包成熟度是唯一明显劣势，且属于确定性工程工作（打包而非研究）；其余维度 WeKnora 全面覆盖或占优，二开总量显著更小。

## 目标部署形态（双形态，同一 codebase）

| 形态 | 组成 | 适用 |
|---|---|---|
| **桌面单机版** | WeKnora Lite 单二进制 + 桌面壳（SQLite+sqlite-vec+FTS5、内存队列、本地文件存储）→ 自研 macOS `.dmg` / Windows 安装包 | 个人/小团队、无盒子客户、试用演示 |
| **算力盒子版（企业主推）** | 标准版 Docker Compose（ARM64）部署于 DGX Spark 等盒子；本地 Ollama/vLLM 跑 LLM+Embedding+Rerank；桌面/浏览器客户端经内网访问；dex OIDC 接企业平台 | 多用户协作、多连接器持续同步、数据分析、知识库+经营洞察 |

## 技术栈清单

| 层 | 技术 | 说明 |
|---|---|---|
| 后端/连接器/桌面壳 | Go（沿用上游 go.mod 版本）+ CGO（sqlite_fts5） | 唯一后端语言 |
| 前端 | Vue 3 + TypeScript + Vite + TDesign | 沿用上游 frontend |
| 桌面打包 | 上游 `cmd/desktop` 壳 + 自研安装包流水线（macOS dmg / Windows） | 二开重点之一 |
| 嵌入式存储（Lite） | SQLite + sqlite-vec + FTS5 | 零外部依赖 |
| 服务端存储（盒子版） | PostgreSQL 17 + pgvector + ParadeDB（BM25）、Redis、MinIO；Neo4j 可选（知识图谱） | 沿用上游 compose |
| **分析引擎** | **DuckDB（MIT，嵌入式 OLAP，ARM64 支持，Go 绑定）** 为默认；Apache Doris 为大数据量可选后端 | 订单统计/经营分析的查询执行层 |
| 图表报表 | ECharts（Apache-2.0）+ Excel/PDF 导出 | 经营分析报表 |
| 模型运行时 | Ollama（默认，DGX Spark 官方支持）/ vLLM（可选），全部走 OpenAI 兼容端点 | LLM/Embedding/Rerank 全部可本地化 |
| 推荐本地模型 | 对话：Qwen 系列 14B~32B 量化（128GB 统一内存余量充足）；Embedding：bge-m3；Rerank：bge-reranker-v2-m3 | 交付时提供模型清单与一键拉取 |
| 企业平台对接 | dex OIDC + OpenAI 兼容端点 + MCP Server + API Key | 复用平台模型与账号 |
| 授权 | Ed25519 签名 License 文件 + 离线激活（自研，与上游隔离的模块） | 收费授权 |
| 测试 | Go test + testify + rapid（属性测试）；前端 tsx --test | 对应 design.md 正确性属性 |
| 发布 | GitHub Actions（linux/arm64 盒子镜像 + darwin/windows 桌面矩阵）→ 私有 Release；Gitee 镜像 | 企业授权下载 |

## 模型开箱即用与多模态技术方案（v3 新增）

### 内嵌推理（解决 LITE 无盒子、普通 PC 的模型问题）

| 组件 | 许可证（gh 实测） | 用途 |
|---|---|---|
| ONNX Runtime（onnxruntime Go 绑定） | MIT | LITE 内嵌跑 Embedding/Rerank/OCR，CPU 即可，零外部服务 |
| llama.cpp（独立子进程或 GGUF 服务端） | MIT | 可选本地对话模型运行时（无 Ollama 时的兜底内嵌方案） |
| Ollama | MIT | ENT 盒子默认模型服务；LITE 用户已有则直接复用 |
| RapidOCR（ONNX） | Apache-2.0 | 图片/扫描件 OCR，内嵌 CPU 推理 |
| whisper.cpp（独立子进程） | MIT | ENT 音视频 ASR（中文可选 large-v3-turbo 量化档） |
| ffmpeg（**独立进程调用**，不静态链接） | LGPL-2.1+ | 视频抽帧/音轨提取；以独立二进制+源码获取说明方式合规分发，登记 SBOM |

- **模型资产打包策略**：Embedding/Rerank 基础档模型（量化 ONNX，体积小）随安装包内置或首启后台下载；标准档（bge-m3/bge-reranker-v2-m3）与多模态模型走"模型资产包"通道——私有 Release / ModelScope 镜像 / 离线包导入三源可配，SHA256 校验后加载。
- **对话模型分层**：LITE 默认企业平台/云端 OpenAI 兼容端点（零本地算力要求），完全离线客户选本机 Ollama/llama.cpp 7B 量化档；ENT 全部本地盒子。
- **模型权重许可**：M0 逐项登记核验（Qwen 系列 Apache-2.0、bge 系列权重许可以官方模型卡为准），随 SBOM 归档。

### 多模态知识解析管线

- **图片**：OCR（RapidOCR，双版本可用）→ 文本入索引；ENT 叠加 VLM（Qwen2.5-VL/Qwen3-VL 7B，Apache-2.0）生成图像语义描述；chunk 保留原图引用与页码。
- **音视频（ENT）**：ffmpeg 抽帧/提音轨 → whisper.cpp ASR 生成带时间戳文本 → 关键帧 OCR/VLM 描述 → 合并为带时间码的知识文档；问答引用可定位到视频时间点。
- **降级链**：无 VLM（LITE）时图片仅 OCR；无 ASR 模型包时音视频标记"待解析"不阻塞其他文档。

## 关键工程决策

1. **底座改选 WeKnora**：原生覆盖混合检索、连接器框架、数据分析 Agent、OIDC、MCP，二开聚焦四个增值点——行业连接器（邮件/企业微信/ERP-MES-CRM）、专业术语增强、ChatBI 经营分析、授权与桌面分发。
2. **分析引擎默认 DuckDB 而非 Doris**：DuckDB 嵌入式零服务、列存向量化执行、可直接查询 Parquet/CSV/Excel 并 ATTACH 外部库，与 Lite/盒子双形态兼容；Doris 仅在客户数据量大（亿级行）时作为可选后端启用。
3. **模型全部走 OpenAI 兼容抽象**：本地 Ollama/vLLM 与企业平台端点可互换、可按用途（对话/嵌入/重排/分析）分别路由；默认全本地，数据不出域。
4. **数据分析复用 Agent 工具框架**：新增 `sql_query`/`metric_query`/`chart_render` 等工具挂入现有 ReAct 循环，不另起编排引擎；SQL 强制只读、静态校验、行数与超时熔断。
5. **AnythingLLM 保留为备选**：若未来桌面端成熟度成为首要瓶颈且数据分析需求减弱，可回退 v1 方案；其 MIT 代码仍可作为桌面打包参考。
