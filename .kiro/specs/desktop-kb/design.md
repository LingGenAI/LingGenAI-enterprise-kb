# design.md — LingGenAI-enterprise-kb 知识库与经营分析技术设计（v2，2026-12-13）

## 1. 设计目标与选型依据

v2 修订：引入"算力盒子本地小模型"与"数据分析"需求后，底座由 AnythingLLM 改为 **WeKnora（MIT 主体，Go + Vue3）**，选型论证与 v1 修正说明见 `.kiro/steering/tech.md`。设计原则：**最大化复用上游原生能力**（混合检索、连接器框架、数据分析 Agent、dex OIDC、MCP、Lite 零依赖运行时），自研集中在六个增值子系统：

| 子系统 | 自研内容 | 需求 |
|---|---|---|
| 桌面分发 | Lite 桌面壳增强 + macOS/Windows 安装包流水线 | REQ-12 |
| ModelRuntime | 算力盒子部署、模型向导、状态监控、降级 | REQ-17 |
| 行业连接器 | mail-imap / wecom / erp-db / rest-api / local-folder（挂入上游 datasource 框架） | REQ-01~06 |
| 术语增强 | 术语词典、查询扩展、切片术语保护 | REQ-07/08 |
| Analytics | 分析数据集物化、语义层、Text2SQL、图表报表、商机挖掘 | REQ-18 |
| 授权分发 | Ed25519 License、状态机、私有仓库发布 | REQ-13/REQ-15 |
| 模型资产 | ModelAssets：内嵌 ONNX 推理、模型包下载/离线导入、完整性校验 | REQ-19 |
| 多模态 | 图片 OCR/VLM、音视频 ASR+抽帧+时间码溯源 | REQ-20 |
| 版本与交付 | LITE/ENT 门控与迁移、计费支付交付流程 | REQ-21/REQ-22 |

## 2. 总体架构（双形态，同一 codebase）

```mermaid
flowchart TB
    subgraph Client["客户端"]
        DeskApp["桌面应用<br/>Lite 单机模式 / 盒子连接模式<br/>cmd/desktop + 自研安装包"]
        Browser["浏览器客户端"]
    end
    subgraph Box["算力盒子（DGX Spark / GB10，ARM64 Linux）"]
        subgraph Std["WeKnora 标准版（Docker Compose）"]
            App["app（Go）<br/>知识库/空间/Agent/dex OIDC"]
            DocReader["docreader 解析"]
            PG[("PostgreSQL17<br/>pgvector+ParadeDB")]
            Redis[("Redis")] --- MinIO[("MinIO")]
            Neo4j[("Neo4j 可选<br/>知识图谱")]
        end
        subgraph Models["本地模型运行时"]
            Ollama["Ollama / vLLM<br/>OpenAI 兼容端点"]
            LLM["对话模型<br/>Qwen 14B~32B 量化"]
            Emb["bge-m3 Embedding"]
            Rerank["bge-reranker-v2-m3"]
        end
        Analytics["Analytics（自研 internal/analytics）<br/>语义层/Text2SQL/DuckDB/ECharts"]
        Duck[("DuckDB<br/>分析数据集物化")]
    end
    subgraph Lite["桌面单机（无盒子）"]
        LiteBin["WeKnora Lite 单二进制<br/>SQLite+sqlite-vec+FTS5+内存队列"]
        LocalOllama["本机 Ollama（可选）"]
    end
    subgraph Enterprise["企业环境"]
        Platform["企业智能体平台<br/>OIDC / OpenAI 兼容端点（可覆盖本地模型）"]
        Agent["企业平台 Agent"]
        Sources["邮件 / 企业微信 / 网盘 / ERP·MES·CRM / 个人电脑"]
    end
    License["licensing 自研<br/>Ed25519 License 中间件"]

    DeskApp --> LiteBin
    DeskApp & Browser -->|"内网 HTTPS"| App
    App --> DocReader & PG & Analytics
    App -->|"模型调用（默认本地）"| Ollama
    Ollama --> LLM & Emb & Rerank
    App -.可覆盖.-> Platform
    Analytics --> Duck
    Analytics -->|"只读抽取"| Sources
    App -->|"自研连接器挂入 datasource 框架"| Sources
    Agent -->|"MCP / REST + API Key"| App
    LiteBin --> LocalOllama
    App --> License
```

## 3. 子系统设计

### 3.1 桌面单机版与打包（REQ-12）

- **运行时**：直接复用 Lite 构建（`make build-lite`，`sqlite_fts5` build tag），数据目录经上游 `.env.lite` 约定重定向至系统应用数据目录；桌面壳基于上游 `cmd/desktop`（build tag `desktop`）增强。
- **自研打包流水线**：`desktop/` 下脚本产出 macOS `.app`→`.dmg`（双架构）与 Windows 安装包；首次启动引导选择"单机模式 / 连接盒子"，盒子模式仅保存地址与凭证，本地不建索引。
- **生命周期**：单实例锁、优雅退出、启动自检（SQLite integrity_check + 向量索引校验）、崩溃恢复；Lite 默认仅本机访问，局域网放行需显式开启并强制认证。
- **更新与备份**：更新检查默认关闭；备份 = 数据目录快照（SQLite 在线备份 API + 文件目录），恢复前自动校验版本兼容性。

### 3.2 ModelRuntime 模型运行时（REQ-17，internal/modelruntime）

LITE 无盒子场景的运行时差异见 3.9（内嵌 ONNX/llama.cpp），本节描述 ENT 盒子与统一路由抽象。

```go
type Runtime interface {
    Discover(ctx) ([]Endpoint, error)        // 探测本机/局域网 Ollama、vLLM
    Catalog() []ModelRecommendation          // 内置推荐清单（对话/嵌入/重排/分析）
    Pull(ctx, model string) (Progress, error) // 一键拉取（Ollama API）
    Health(ctx) ([]ModelHealth, error)       // 可用性/延迟/内存压力
    Route(purpose Purpose) (Endpoint, error) // 按用途路由，默认本地，可覆盖企业平台
}
```

- **推荐清单**（`config/lgk_models.yaml`，交付基线在 M0 实测冻结）：对话 Qwen 系列 14B~32B 量化（GB10 128GB 统一内存可承载，保留并发余量）、嵌入 bge-m3（中英双语、支持长文本）、重排 bge-reranker-v2-m3；小内存设备自动推荐 7B/8B 档。
- **登记机制**：拉取完成自动写入上游模型配置（复用 `builtin_models.yaml` 机制），Embedding 维度与模型绑定校验，禁止混用不同维度索引。
- **降级链**：本地端点故障 → 提示切换企业平台端点或更小模型 → 无可用 LLM 时进入"仅检索+原文预览"只读模式；任何降级不修改已入库数据。
- **盒子部署物**：`deploy/` 提供 compose override（ARM64 镜像固定 digest）、`weknora-lite.service` 增强版、显存/内存检查预检脚本；麒麟 ARM64 适配文档与实测记录。
- **性能基线**：M0 在 GB10 实测（1 万文档、10 并发）冻结 P95 首 token 延迟与吞吐基线，写入交付文档；CI 不做 GPU 测试，用仿真端点契约测试覆盖路由逻辑。

### 3.3 行业连接器（REQ-01~06，挂入上游 datasource 框架）

上游框架已提供：连接器注册、知识库级数据源配置、cron 调度（六段）、游标增量、删除检测、流式 checkpoint、限流退避、同步日志与目录映射。**自研连接器仅实现上游 Connector 接口**，框架层零改动。需求映射：local-folder→REQ-01、mail-imap→REQ-02、wecom→REQ-03、webdav→REQ-04、erp-db/rest-api→REQ-05。

| 连接器 | 实现要点 | 复用/参考 |
|---|---|---|
| `local-folder` | 受管文件夹监听（fsnotify + 防抖）、新增/修改/删除同步、大文件后台化 | 参考上游 Nextcloud 连接器的变更比较 |
| `mail-imap` | 文件夹级 UIDVALIDITY+lastUID 游标（UIDVALIDITY 变化触发全量）、过滤规则（时间/发件人/主题）、EML 解析、附件独立知识条目 + parent 关联、凭证失效告警 | go-imap v2 + eml 解析库（许可证审查后引入） |
| `wecom` | 微盘/文档：CorpID+Secret → access_token 缓存刷新、限流退避、最小权限声明；会话存档独立子模块，**合规证明门控默认禁用** | 参考上游 feishu 连接器的 token 管理 |
| `webdav` | 上游 Nextcloud 连接器即 WebDAV 实现，泛化出通用 WebDAV 模式（自定义端点）；SMB 走挂载目录 = local-folder | 直接扩展上游 |
| `erp-db` | MySQL/PG/SQLServer 只读强制（驱动级只读会话）、预置 SELECT 模板 + 参数绑定、字段→文档模板、增量字段校验、软删除标记 | database/sql + 各驱动（MIT/BSD 系列） |
| `rest-api` | 声明式分页（cursor/page）、鉴权头、JSON 字段映射；CSV/Excel 一次性导入为降级通道（上游已支持表格导入，复用） | 上游数据分析 Agent 的 csv/xlsx 通道 |

框架级补充（如上游缺失则最小补丁实现并登记 UPSTREAM_PATCHES.md）：任务互斥锁防重入、连续失败熔断、`(datasourceId, sourceId)` 幂等 upsert 与内容哈希去重、停用/删除二次确认。

### 3.4 解析、切片与术语增强（REQ-07/08，internal/terms + 最小上游补丁）

- **上游能力边界**：标准版多解析引擎（含高精度），Lite 仅 Simple 引擎——Lite 的扫描件/复杂版面通过可选 OCR 侧车或引导至盒子版解决，产品文档明示此差异。
- **页码锚点**：补丁保证 chunk 元数据携带 `pageStart/pageEnd` 与字符偏移（上游引用溯源已有基础，补齐定位精度）。
- **切片模板**：上游已有自适应三层分块、父子分块；新增"表格保护/术语保护"策略作为可配置切片器插件。
- **术语词典**：`lgk_term_entry`（术语/别名/缩写/型号/分类，空间级可选）；三个作用点——切片边界保护（Aho-Corasick）、查询侧同义扩展与归一化（接入上游 query_expansion/rewrite 管道）、关键词检索整词保留。
- **检索调优**：原生 `embedding_top_k / keyword_threshold / vector_threshold / rerank_top_k / rerank_threshold` 暴露为知识库级调优面板预设（中文术语场景默认档）；评测复用上游 evaluation 能力，补充"混合检索开关 A/B + 引用正确率"报告模板（REQ-08.5、REQ-16）。

### 3.5 企业平台集成与轻量权限（REQ-10/11）

- **模型**：上游 31 家厂商目录 + OpenAI 兼容 Provider 直接覆盖；`enterprise-platform` 作为预置 Provider 模板（一次填端点/Key，派生对话/嵌入/重排配置）。
- **认证**：OIDC 复用上游 dex 集成，配置企业平台为 dex connector；未配置走本地账号。
- **组织**：只读同步部门/用户用于空间授权，本地不做组织编辑；空间（共享空间）即授权单元，三级管理角色映射上游空间角色。
- **权限无旁路**：问答、数据分析、REST/MCP、文档预览统一经上游空间级检索隔离 + 自研分析权限过滤器；上游 Agent 的"提及不能绕过授权"语义保持不变。
- **对外集成**：上游 MCP Server + API Key（KB 范围受限 Key）直接供企业平台 Agent 调用；新增分析工具 `metric_query` 纳入同一鉴权。

### 3.6 Analytics 经营分析子系统（REQ-18，internal/analytics）

```
数据集定义 → 只读抽取（erp-db/rest-api/文件） → DuckDB 物化（增量刷新+版本）
     ↓
语义层（lgk_metric / lgk_dimension / 口径与同义词）
     ↓
Agent 工具（挂入上游 ReAct 框架，与 builtin-data-analyst 并列的"经营分析师"Agent）：
  metric_query（首选，语义层直出 SQL 模板）
  sql_query（Text2SQL 兜底，仅 SELECT）
  chart_render（ECharts 配置生成）
  report_export（Excel/PDF）
     ↓
答案 = 表格 + 图表 + SQL/口径说明 + 数据时效标注
```

- **执行器**：DuckDB Go 绑定，物化表带 `dataset_version`；查询强制只读（DuckDB `access_mode=READ_ONLY` 打开业务连接、物化库独立读写分离）、SQL 静态解析白名单（单语句 SELECT、禁 DDL/DML/ATTACH 外部）、行数上限与 context 超时熔断。
- **语义层**：指标 = 度量 + 聚合 + 过滤口径 + 时间维度约定（如"订单额=已审核订单含税金额，按下单日期"）；`metric_query` 优先于自由 Text2SQL，保证口径一致（P-16）；同义业务术语复用术语词典。
- **报表**：内置订单统计/客户排行/回款与交付模板；保存为 `lgk_report`（查询定义 + 图表配置 + 周期）；周期生成走上游任务调度；导出 Excel/PDF。
- **商机挖掘**：`opportunity_scan` 工具联合两类证据——结构化（DuckDB：沟通频次下降+订单下滑+回款异常等指标规则）与非结构化（知识库检索邮件/CRM 沟通摘要）；输出 `lgk_opportunity` 线索卡片（客户、触发规则、指标数值、引用列表、建议动作、状态），每条线索必须同时附数据依据与文档引用，禁止无证据断言。
- **大数据量可选后端**：Doris（上游已支持其向量后端，分析侧复用连接管理），数据集声明 `engine: duckdb|doris`，默认 duckdb。
- **权限**：数据集绑定空间；行级权限（可选）经语义层 `row_filter` 注入 SQL；分析结果与报表沿用空间授权。

### 3.7 授权子系统（REQ-13，internal/licensing + licensing/ CLI）

- **License 文件**：JSON 负载（`licenseId, licensee, product, versionRange, maxUsers, maxSpaces, features[analytics,kg,...], expiresAt, issuedAt`）+ Ed25519 签名，`.lgk-license` 离线导入。
- **接入点**：Go 中间件 + 启动钩子，不侵入上游核心；验签失败拒绝激活；时钟回拨检测（`lgk_license_state.lastSeenAt`）。
- **状态机**：trial / active / expired / invalid；超限/到期 → 写路径（采集、分析刷新、新建用户/空间）拒绝，读路径保留，数据零删除；试用限额（如 1 空间 / 1000 文档 / 分析数据集 2 个）。
- **签发 CLI**：私钥经环境变量/钥匙串注入，私钥与签发产物不入库；支持吊销列表随更新下发。

### 3.8 安全与合规（REQ-14）

- 数据全部本地（单机数据目录 / 盒子卷）；遥测默认关闭；外联逐项可见可关（模型端点、更新检查、Web 搜索、SearXNG 等上游外联默认裁剪）。
- 凭证加密：桌面用系统钥匙串派生密钥，盒子用密钥文件（0600）+ 可选 TPM/KMS 说明；审计覆盖登录/授权/采集/问答/分析/导出。
- SBOM（syft CycloneDX，Go + npm 双依赖树）+ CI 许可证阻断（禁 GPL/AGPL/SSPL）；上游 LICENSE、THIRD_PARTY_NOTICES 随分发物附带。
- **个人合规清单**：仅用个人设备与时间；不使用单位代码/数据/账号；收费前完成单位制度报备、软著登记与书面许可合同；企业微信会话存档以客户自身合规授权为前提。（工程提示，非法律意见。）

### 3.9 模型资产与内嵌推理（REQ-19，internal/modelruntime/assets）

**开箱即用核心决策：Embedding/Rerank 不依赖任何外部服务，LITE 安装即可索引。**

- **内嵌推理**：ONNX Runtime Go 绑定加载量化 ONNX 模型（bge 系列），CPU 推理；进程内调用 + 有界工作池（默认 2 线程档/4 线程档），索引吞吐让位于系统响应性；Rerank 与 Embedding 共用运行时。
- **对话模型兜底**：无 Ollama 且要求全离线时，以内嵌 llama.cpp 子进程（GGUF 7B Q4）提供 OpenAI 兼容端点；默认关闭，向导中显式启用。
- **ModelAssets 资产清单**（`config/lgk_assets.yaml`）：每项含 `name/purpose(edition)/filename/sha256/size/source_urls[private-release, modelscope]/min_ram`，版本随发布冻结。
- **获取通道**：① 安装包内置基础档（Embedding+Rerank 量化小模型，控制安装包体积 ≤500MB）；② 在线下载（私有 Release 默认，镜像源可切 ModelScope，断点续传+空间预检）；③ 离线包导入（zip + manifest + sha256，U 盘/内网分发）。加载前必校验，失败拒绝加载并告警（P-19）。
- **索引兼容**：`embedding_model_id + dimension` 写入索引元数据，更换模型触发"重建索引向导"（旧索引只读可用直至切换）。

### 3.10 多模态知识解析（REQ-20）

```
图片 → RapidOCR（内嵌 ONNX，双版本）→ 文本 chunk（保留原图引用+页码）
     → ENT 追加 VLM（Qwen2.5-VL/Qwen3-VL 7B，盒子端点）→ 语义描述 chunk
音视频（ENT）→ ffmpeg 独立进程（抽帧+音轨）→ whisper.cpp ASR（带时间戳分段）
     → 关键帧 OCR/VLM → 按时间轴合并为知识文档（lgk_media_segment 时间码）
```

- **溯源**：chunk 元数据扩展 `media_ref{page, timestamp_start/end, image_path}`，问答引用点击定位原图页或视频时间点（P-20）。
- **降级**：无 VLM → 仅 OCR；无 ASR 资产 → 音视频标记"待解析"进入待办，其他文档不受影响。
- **LGPL 合规**：ffmpeg 仅以独立二进制随包/按需下载，附对应源码获取说明与 LGPL 文本，禁止静态链接；登记 SBOM 并在许可证检查中对 ffmpeg 设白名单例外（仅限独立进程形态）。

### 3.11 版本门控与 LITE→ENT 迁移（REQ-21）

- **单 codebase 双版本**：构建标签 + License `edition: lite|ent` 双因子；功能注册表集中声明 `FeatureGate{multi-space, vlm, av-parse, knowledge-graph, doris}`，LITE 下入口隐藏而非报错。
- **LITE 资源基线**：4C8G 可用 / 8C16G 推荐（CPU-only）；索引后台限速，问答检索交互优先；M11 实测冻结基线。
- **迁移工具**：`lgk-migrate` 导出包（SQLite 数据 + 文件 + 术语/语义层/报表 + 授权配置）→ ENT 导入 + 校验报告（文档数/哈希/指标口径一致）。

### 3.12 计费、支付与交付（REQ-22）

- **License 负载扩展**：`{edition, sites, maxUsers, expiresAt, features[analytics,kg,multimodal], maintenanceUntil, licenseId, orderRef}`；续费/增购 = 换发 License，导入即生效，数据配置不动。
- **交付流水**（开发者侧 `licensing/` CLI + 本地台账，不在客户软件内）：订单登记（企业/版本/站点/模块/金额/收款方式）→ 收款确认 → 签发 License（绑定 orderRef）→ 仓库下载授权 → 激活回执（可选，客户自愿回传 licenseId 激活截图用于对账，软件不自动上报）。
- **支付通道**：对公转账（默认，合同+发票）；线上商户/第三方软件销售平台为可选，需经营主体；软件无支付模块、无联网计费核验。
- **续费提醒**：到期前 30 天 UI 提示续费联系方式（静态配置，不外联）。

### 3.13 与 LLM Wiki 方案的协同

- **内置**：ENT 启用上游 Wiki 模块作为"知识门户"（与 RAG/分析共享索引、权限、模型），Wiki Agent 复用本地模型；LITE 不含。
- **外部协同**：DeepWiki/OpenDeepWiki（MIT）的代码库 Wiki 产物经 local-folder/rest-api 连接器入库，服务研发密集型企业；PandaWiki（AGPL）、Wiki.js（AGPL）、Outline（BSL）仅数据层对接（导出同步），**不得作为组件集成**。
- **能力外供**：本产品检索/分析以 MCP/REST 暴露，可作为任意 Wiki/文档站点的问答后端。

### 3.14 品牌子系统（REQ-23）

- **品牌配置中心**：`frontend/src/config/branding.ts` 导出 `PRODUCT_NAME='LingGenAI'`、logo 组件、主题色（logo 主蓝提取）；所有页面标题、登录页、导航、关于页引用该配置；`document.title`、PWA manifest、桌面窗口标题、安装包显示名统一注入。
- **文案替换管线**：`scripts/rebrand` 扫描 frontend i18n 全语言文案、模板与通知文案执行替换并生成差异报告；替换仅作用用户可见文案层，**不改上游内部包名/接口标识**（降低 fork 跟进成本）；新增文案经 CI 扫描兜底。
- **CI 品牌扫描**：对 `frontend/dist`、桌面安装包资源执行关键词扫描，命中即失败；白名单仅 `about/license` 合规致谢文件（上游版权、MIT 全文、THIRD_PARTY_NOTICES）。
- **Logo 资产管线**：`branding/logo-source.png`（用户选定附件图：白底圆角方形、蓝色渐变双折带图形）→ 脚本衍生 favicon（16/32/48）、多尺寸 PNG（128/256/512）、macOS `.icns`、Windows `.ico`、安装包图标与启动画面；衍生尺寸只缩放不重绘，保持原图形。
- **版权与品牌边界**：MIT 允许修改 UI 品牌，但版权与许可声明义务保留在关于/许可页；对外宣传不使用"WeKnora"字样暗示官方关联，产品描述统一"LingGenAI（LingGenAI-enterprise-kb），基于开源 WeKnora 二次开发"（仅在许可/说明文档语境提及上游）。

## 4. 数据模型（自研表，`lgk_` 前缀，migrations/ 管理；上游表不改动）

```sql
-- 术语词典（REQ-07/08）
lgk_term_entry(id, space_id NULLABLE, term, aliases JSON, category,
               UNIQUE(space_id, term));

-- 分析数据集与语义层（REQ-18）
lgk_dataset(id, space_id, name, source_type /*erp-db|rest-api|file*/,
            source_ref JSON,        -- 复用连接器配置引用
            engine /*duckdb|doris*/ DEFAULT 'duckdb',
            table_name, schema JSON, refresh_cron, increment_field,
            dataset_version, last_refresh_at, last_status, last_error);
lgk_metric(id, space_id, name, code, expression, agg, filter_def JSON,
           time_dim, dimensions JSON, synonyms JSON, description);
lgk_report(id, space_id, name, definition JSON /*指标+维度+图表配置*/,
           schedule_cron, last_generated_at);
lgk_opportunity(id, space_id, customer_ref, rule_code, metrics JSON,
                evidence_refs JSON /*文档引用*/, suggestion, status,
                created_at);

-- 授权与审计（REQ-13/14）
lgk_license_state(id=1, payload_enc, status, activated_at, last_seen_at);
lgk_audit_event(id, actor_id, action, detail JSON, created_at);

-- 连接器自研扩展（如上游 datasource 表字段不足时补充）
lgk_connector_ext(datasource_id PK, extra JSON);  -- 邮件过滤规则等

-- 模型资产与多模态（REQ-19/20）
lgk_model_asset(id, name, purpose, filename, sha256, size, source,
                status /*available|downloading|failed*/, installed_at);
lgk_media_segment(id, knowledge_id, kind /*audio|video|image*/,
                  ts_start_ms, ts_end_ms, text, frame_refs JSON,
                  INDEX(knowledge_id, ts_start_ms));
```

上游知识条目/chunk 元数据通过补丁补充 `pageStart/pageEnd/charStart/charEnd`（登记 UPSTREAM_PATCHES.md）。

## 5. 正确性属性（Go rapid 属性测试）

| 编号 | 属性 | 需求 |
|---|---|---|
| P-01 | 幂等采集：任意 SourceDocument 流重复同步 N 次，知识条目数与首次相同 | REQ-02/06 |
| P-02 | 增量完备：任意增改删序列后，索引与源集合最终一致 | REQ-01/04 |
| P-03 | 权限无旁路：任意 query 与用户，问答/分析/MCP 返回内容 ⊆ 授权空间 | REQ-11/18.6 |
| P-04 | 授权降级：到期后写全拒、读全通、数据零变更 | REQ-13 |
| P-05 | 验签完备：License 负载任意字节翻转必验签失败 | REQ-13 |
| P-06 | 溯源可达：任意引用可映射回原文页码/区间且内容一致 | REQ-09 |
| P-07 | 切片完整且术语保护：切片拼接覆盖全文无空洞，切点不落入术语区间 | REQ-07 |
| P-08 | 融合确定性：相同召回输入，RRF 排序稳定且权重单调 | REQ-08 |
| P-09 | 故障隔离：任意连接器异常不影响其他任务与问答 | REQ-06 |
| P-10 | 只读强制：erp-db 任意配置仅生成单条 SELECT，无写关键字 | REQ-05 |
| P-11 | 去重正确：同来源同内容哈希全局唯一 | REQ-06 |
| P-12 | 崩溃一致性：任意写入阶段 kill，重启后无"有元数据无索引" | REQ-12 |
| P-13 | 降级可用：模型端点不可达时关键词检索与预览仍正确 | REQ-10/17 |
| P-14 | 权限即时性：撤权后任意后续请求不再返回被撤空间内容 | REQ-11 |
| P-15 | 分析只读与有界：任意自然语言输入，生成 SQL 必为单条 SELECT，执行带行数/超时上限 | REQ-18.3 |
| P-16 | 口径一致：同一指标经 metric_query 任意问法，生成 SQL 的度量与过滤口径等价 | REQ-18.2 |
| P-17 | 刷新幂等且时效可见：数据集重复刷新结果一致；刷新失败后所有相关回答带时效/失败标注 | REQ-18.1/18.7 |
| P-18 | 线索有据：任意商机线索输出，metrics 非空且 evidence_refs 可解析到已授权文档 | REQ-18.5 |
| P-19 | 资产完整：任意模型资产 sha256 不匹配或 manifest 缺失时拒绝加载，且已有索引不受影响 | REQ-19.3 |
| P-20 | 多模态溯源：任意多模态引用可定位到有效页码/时间码，时间码单调且落在媒体时长内 | REQ-20.3 |
| P-21 | 版本门控：LITE 授权下任意 ENT 功能调用路径均被拒绝且提示升级，数据不产生半写状态 | REQ-21.3 |

## 6. 风险与缓解

| 风险 | 等级 | 缓解 |
|---|---|---|
| 上游高速迭代，fork 跟进成本 | 高 | 自研代码以独立包+lgk_ 表隔离；上游补丁登记；季度跟进，大版本先评测后升级 |
| 本地小模型问答/Text2SQL 效果不达标 | 高 | M0 在 GB10 实测冻结模型档位与基线；metric_query 语义层优先降低自由 SQL 依赖；评测集 A/B 验证 |
| Windows 桌面壳不成熟（上游以 macOS 为主） | 中 | M1 先做 Windows 打包 POC 再排期；必要时桌面壳改用 Electron 仅作容器（Node 仅限工具链原则例外需 spec 修订） |
| 中文术语检索效果 | 中 | 术语词典+整词保留+混合检索调优；用 M0 评测集验证，不达标则启用自定义分词补丁 |
| 企业微信/网盘 API 客户环境差异 | 中 | 前置条件明示；local-folder/CSV 降级通道 |
| 个人合规（职务成果/兼职） | 高 | 执行 3.8 清单，收费前报备+软著+许可合同 |
| 授权私钥泄露 | 中 | 私钥离线保管；吊销列表随更新下发 |
| LITE CPU 推理性能不达标（嵌入/重排慢、7B 对话不可用） | 高 | M0 实测冻结模型档位；内嵌工作池限速；对话默认引导外部端点，本地对话明示硬件要求 |
| 模型包体积与分发带宽（内置+下载成本） | 中 | 基础档内置≤500MB、标准档按需下载；ModelScope 镜像；离线包通道 |
| ffmpeg LGPL 合规 | 中 | 仅独立进程分发+源码获取说明；SBOM 白名单例外登记；禁止静态链接 |
| 经营与税务合规（持续收费需经营主体） | 高 | 经营性收费前注册个体工商户/公司并依法开票纳税；完成单位报备后再商业化 |
