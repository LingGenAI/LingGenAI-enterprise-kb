# UPSTREAM_PATCHES.md — 上游（WeKnora）修改点登记

> 规则：对 `upstream/` 树内上游既有文件的任何修改，必须先在此登记再动手；自研新增包（internal/analytics、internal/modelruntime、internal/licensing、internal/terms 等）无需登记。目的：控制 fork 跟进成本，升级上游时可逐条核对冲突。

| 编号 | 上游文件 | 修改内容 | 关联需求/任务 | 日期 | 状态 |
|---|---|---|---|---|---|
| UP-001 | go.mod / go.sum | 新增依赖 `pgregory.net/rapid`（属性测试框架）；`emersion/go-imap/v2`、`jhillyerd/enmime`（T-CON-03 生产 IMAP 客户端）；`go-sql-driver/mysql`、`jackc/pgx/v5`、`microsoft/go-mssqldb`、`DATA-DOG/go-sqlmock`（T-CON-07 只读库） | T-CORE-03 / T-CON-03 / T-CON-07 | 2026-12-14 | 已实施 |
| UP-002 | frontend/src 下 135+ 文件（i18n、views、components、stores、api 等） | 用户可见文案与派生命名 WeKnora→LingGenAI（`scripts/rebrand.mjs` 执行，含 `WeKnora_settings`→`LingGenAI_settings` 存储 key；首发无存量用户，变更随发布说明公布） | T-BRAND-02 / REQ-23 | 2026-12-13 | 已实施 |
| UP-003 | frontend/index.html、frontend/public/weknora-widget.js | 标题与嵌入脚本品牌文案替换（widget 文件名等内部标识保留） | T-BRAND-02 | 2026-12-13 | 已实施 |
| UP-004 | internal/types/datasource.go | 新增 `ConnectorTypeLocalFolder = "local-folder"` 常量 | T-CON-02 | 2026-12-14 | 已实施 |
| UP-005 | internal/container/container.go | import 并注册 localfolder 连接器（initConnectorRegistry） | T-CON-02 | 2026-12-14 | 已实施 |
| UP-006 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 local-folder 元数据 | T-CON-02 | 2026-12-14 | 已实施 |
| UP-007 | internal/types/datasource.go | 新增 `ConnectorTypeMailIMAP = "mail-imap"` 常量 | T-CON-03 | 2026-12-14 | 已实施 |
| UP-008 | internal/container/container.go | 注册 mail-imap 连接器（生产工厂 NewProductionClientFactory，go-imap v2 + enmime） | T-CON-03 | 2026-12-14 | 已实施 |
| UP-009 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 mail-imap 元数据 | T-CON-03 | 2026-12-14 | 已实施 |
| UP-010 | internal/datasource/connector/nextcloud/types.go、client.go | 新增 `dav_prefix` 配置覆盖（通用 WebDAV DAV 根路径），并纳入 scope 防串号 | T-CON-04 | 2026-12-14 | 已实施 |
| UP-011 | internal/types/datasource.go | 新增 `ConnectorTypeWebDAV = "webdav"` 常量 | T-CON-04 | 2026-12-14 | 已实施 |
| UP-012 | internal/container/container.go | 注册 webdav 连接器（复用 Nextcloud 实现） | T-CON-04 | 2026-12-14 | 已实施 |
| UP-013 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 webdav 元数据 | T-CON-04 | 2026-12-14 | 已实施 |
| UP-014 | internal/types/datasource.go | 新增 `ConnectorTypeWeCom = "wecom"` 常量 | T-CON-05 | 2026-12-14 | 已实施 |
| UP-015 | internal/container/container.go | 注册 wecom 连接器（微盘） | T-CON-05 | 2026-12-14 | 已实施 |
| UP-016 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 wecom 元数据 | T-CON-05 | 2026-12-14 | 已实施 |
| UP-017 | internal/types/datasource.go | 新增 `ConnectorTypeERPDB = "erp-db"` 常量 | T-CON-07 | 2026-12-14 | 已实施 |
| UP-018 | internal/container/container.go | 注册 erp-db 连接器（只读库） | T-CON-07 | 2026-12-14 | 已实施 |
| UP-019 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 erp-db 元数据 | T-CON-07 | 2026-12-14 | 已实施 |
| UP-020 | internal/types/datasource.go | 新增 `ConnectorTypeRESTAPI = "rest-api"` 常量 | T-CON-08 | 2026-12-14 | 已实施 |
| UP-021 | internal/container/container.go | 注册 rest-api 连接器 | T-CON-08 | 2026-12-14 | 已实施 |
| UP-022 | internal/datasource/connector.go | ConnectorMetadataRegistry 新增 rest-api 元数据 | T-CON-08 | 2026-12-14 | 已实施 |
| UP-023 | frontend/src/views/knowledge/settings/DataSourceEditorDialog.vue、datasourceIcons.ts、i18n 六语言 datasource.ts、Login.vue/UserMenu.vue/SystemInfo.vue/CliIntegrationLanding.vue/chunkingSamples.ts | 六连接器声明式表单与 settings 段、必填校验、rest-api 分页组装、连接器显示名与图标；修复 rebrand 误替换的产品链接为私有仓库地址 | T-CON-09 / T-BRAND-02 | 2026-12-14 | 已实施 |
| UP-024 | internal/infrastructure/chunker/splitter.go、heuristic_splitter.go | SplitterConfig 新增 `ProtectedTerms` 字段，Tier2 切片边界合并术语保护区间 | T-PARSE-02 | 2026-12-14 | 已实施 |
| UP-025 | internal/types/knowledgebase.go、application/service/knowledge_process.go、knowledge.go | ChunkingConfig 增加 ProtectedTerms 并透传；knowledgeService 注入 gormDB，解析入口加载术语词典 | T-PARSE-03 | 2026-12-14 | 已实施 |
| UP-026 | migrations/sqlite/000059_lgk_term_entry.{up,down}.sql、migrations/versioned/000145_lgk_term_entry.{up,down}.sql | 新增术语词典表 lgk_term_entry 迁移 | T-PARSE-03 | 2026-12-14 | 已实施 |
| UP-027 | internal/application/repository/retriever/sqlite/repository.go | 索引与查询统一追加归一化术语 token（tokenizeWithTerms/sanitizeFTS5QueryWithTerms），keywordsRetrieve 追加查询同义扩展 OR token | T-RET-01 / T-RET-04 | 2026-12-14 | 已实施 |
| UP-028 | internal/container/container.go、internal/container/terms_provider.go、sqlite/terms_provider.go | 容器注入 TermsProvider（kbTermsProvider：Terms/Expand 接口） | T-RET-01 / T-RET-04 | 2026-12-14 | 已实施 |
| UP-029 | internal/handler/session/handler.go、export.go（新增）、internal/router/routes_chat.go | SessionHandler 注入 AuditLogService；新增 GET /sessions/:id/export（Markdown/打印 HTML，导出写审计） | T-QA-03 | 2026-12-14 | 已实施 |
| UP-030 | internal/handler/audit_export.go（新增）、internal/router/routes_auth_tenant.go | 新增 GET /tenants/:id/audit-log/export（CSV/JSONL，导出写审计） | T-PLAT-06 | 2026-12-14 | 已实施 |
| UP-031 | migrations/sqlite/000060_lgk_directory_user.{up,down}.sql、migrations/versioned/000146_lgk_directory_user.{up,down}.sql | 新增目录用户只读缓存表 lgk_directory_user 迁移 | T-PLAT-03 | 2026-12-14 | 已实施 |
| UP-032 | cmd/desktop/main.go、single_instance.go（新增）、startup_check.go（新增）、prefs.go、app.go | 桌面启动注入单实例锁与 SQLite 完整性自检；新增 BoxMode/BoxURL 偏好与 App 绑定 | T-DESK-01 / T-DESK-02 | 2026-12-14 | 已实施 |
| UP-033 | frontend/src/utils/api-base.ts、frontend/src/views/auth/Login.vue、i18n 六语言 common.ts | API baseURL 支持盒子模式（lgk_box_url）；登录页新增连接算力盒子面板与文案 | T-DESK-02 | 2026-12-14 | 已实施 |
| UP-034 | internal/router/router.go、internal/router/modelruntime.go（新增）、internal/handler/modelruntime.go（新增） | 新增 GET /api/v1/modelruntime/status（端点健康/推荐清单/降级建议） | T-MODEL-03 | 2026-12-14 | 已实施 |
| UP-035 | migrations/sqlite/000061_lgk_analytics.{up,down}.sql、migrations/versioned/000147_lgk_analytics.{up,down}.sql | 新增 Analytics 四表（lgk_dataset/metric/report/opportunity）迁移 | T-BI-01~06 | 2026-12-14 | 已实施 |
| UP-036 | internal/agent/tools/definitions.go | AvailableToolDefinitions 注册 metric_query/sql_query/chart_render 分析工具 | T-BI-05 | 2026-12-14 | 已实施 |
| UP-037 | internal/router/router.go、internal/router/license.go（新增）、internal/middleware/license_gate.go（新增）、internal/handler/license.go（新增） | 授权管理器装配、写路径门控与状态/激活接口 | T-LIC-03 | 2026-12-14 | 已实施 |
| UP-038 | internal/handler/diagnostics.go（新增）、internal/router/router.go | 新增 GET /diagnostics/export（脱敏诊断包 zip） | T-ACC-03 | 2026-12-15 | 已实施 |
| UP-039 | internal/modelcontext/tool_policy.go | toolHandlePolicies 注册 metric_query/sql_query/chart_render | T-BI-05 | 2026-12-15 | 已实施 |
| UP-040 | cmd/desktop/wails.json | 桌面应用品牌配置（name/outputfilename/productName/companyName = LingGenAI） | T-BRAND-01 / T-DESK-03 | 2026-12-15 | 已实施 |
| UP-041 | upstream/.gitignore | 增加 `!.env.lite.example` 例外（上游 `.*` 规则导致 Lite 配置模板未入库、CI 打包失败） | T-REL-01 | 2026-12-16 | 已实施 |
| UP-042 | upstream/scripts/package-lite.sh | Lite 发行包与二进制命名 WeKnora-lite → LingGenAI-lite（发布资产品牌统一） | T-REL-01 / REQ-23 | 2026-12-16 | 已实施 |
| UP-043 | upstream/scripts/check-license-bundle.sh | 读取 licenses/sources/modules.tsv 时去除 CRLF 尾随 `\r`（Windows 检出导致校验误报 Invalid source checksum） | T-REL-03 | 2026-12-16 | 已实施 |
| UP-044 | cmd/desktop/{main.go,signing_key.go,main_bindings.go,prefs.go,update.go,desktop_env_test.go,prefs_test.go}、desktop/{package-windows.nsi,backup.sh}、scripts/{package-mac-app.sh,package-lite.sh,test-homebrew.sh} | 品牌整改：用户可见文案/数据目录/卸载路径 `WeKnora Lite` → `LingGenAI Lite`；NSIS 用 `/oname` 适配 wails 无扩展名产物；About 页保留上游 MIT 版权致谢 | T-BRAND-01 / REQ-23 | 2026-12-16 | 已实施 |

## 新增独立文件（不属上游修改，仅登记位置）

| 路径 | 用途 | 关联任务 |
|---|---|---|
| upstream/internal/analytics/ | ChatBI 自研包（骨架） | T-CORE-02 |
| upstream/internal/modelruntime/ | 模型运行时与模型资产自研包（骨架） | T-CORE-02 |
| upstream/internal/licensing/ | 授权验签自研包（骨架） | T-CORE-02 |
| upstream/internal/terms/ | 术语增强自研包（骨架） | T-CORE-02 |
| upstream/frontend/src/config/branding.ts | 品牌配置中心 | T-BRAND-01 |
| upstream/internal/datasource/connector/localfolder/ | 本地受管文件夹连接器（types/connector/sync + 单测/rapid 属性测试） | T-CON-02 |
| upstream/internal/datasource/connector/mail/ | IMAP 邮件连接器（UID 游标/过滤/附件子树/删除 reconcile + fake 测试） | T-CON-03 |
| upstream/internal/datasource/connector/webdav/ | 通用 WebDAV 连接器（Nextcloud 委托包装 + 类型测试） | T-CON-04 |
| upstream/internal/datasource/connector/wecom/ | 企业微信微盘连接器（token 管理/限流退避/指纹增量/删除 reconcile + httptest fake 测试） | T-CON-05 |
| upstream/internal/datasource/connector/erpdb/ | ERP/MES/CRM 只读库连接器（P-10 只读校验/驱动级只读/增量/软删除/字段映射 + sqlmock 测试） | T-CON-07 |
| upstream/internal/datasource/connector/restapi/ | 通用 REST API 连接器（声明式分页/鉴权头/JSON 路径映射/指纹增量 + httptest fake 测试） | T-CON-08 |
| upstream/internal/infrastructure/chunker/term_matcher.go、term_matcher_test.go、term_split_test.go | 术语匹配器（自研 Aho-Corasick）与表格/术语保护测试 | T-PARSE-02 |
| upstream/internal/sourceloc/p06_property_test.go | P-06 页码锚点与引用一致性属性测试 | T-PARSE-01 |
| upstream/internal/terms/ | 术语词典模型与服务（CRUD/ProtectedTerms/ExpandQuery + sqlite 测试） | T-PARSE-03 |
| upstream/internal/application/repository/retriever/sqlite/term_tokens.go、terms_provider.go、term_tokens_test.go、filter_test.go | 术语归一化 token 与查询扩展、权限过滤属性测试 | T-RET-01/02/04 |
| upstream/internal/container/terms_provider.go | kbTermsProvider（Terms/Expand 接口实现） | T-RET-04 |
| upstream/internal/eval/ | 评测 runner（Recall@K/引用正确率/P95/A/B 对比 + 测试） | T-RET-03 |
| upstream/internal/handler/session/export.go、export_test.go | 会话导出（Markdown/打印 HTML + 审计 + 测试） | T-QA-03 |
| upstream/config/lgk_models.yaml、internal/container/lgk_models_test.go | enterprise-platform 预置模型模板与加载验证 | T-PLAT-01 |
| upstream/internal/handler/audit_export.go、audit_export_test.go | 审计日志导出（CSV/JSONL + 测试） | T-PLAT-06 |
| upstream/internal/directory/ | 只读目录同步（REST 拉取 + 缓存 + 测试） | T-PLAT-03 |
| upstream/internal/application/repository/retriever/sqlite/p13_test.go | P-13 降级检索测试（无模型端点 BM25 可用） | T-PLAT-05 |
| upstream/internal/licensing/ | FeatureGate 版本功能门控（LITE/ENT/trial + P-21 测试） | T-VER-01 |
| upstream/internal/migration/、cmd/lgk-migrate/ | LITE→ENT 迁移工具（导出/导入/SHA256 校验 + 测试） | T-VER-03 |
| upstream/cmd/desktop/single_instance.go、startup_check.go、box_config_test.go、startup_check_test.go | 单实例锁与启动自检（含测试） | T-DESK-01 |
| upstream/desktop/package-macos.sh、package-windows.nsi、backup.sh | macOS/Windows 安装包与备份脚本 | T-DESK-03/05 |
| upstream/internal/modelruntime/ | 模型运行时（Ollama/vLLM Runtime、Wizard、ModelAssets、Status、ONNX 框架 + 测试） | T-MODEL-01/02/03/06/07 |
| upstream/config/lgk_models.local.yaml | 本地推荐模型清单（按内存分档） | T-MODEL-02 |
| upstream/deploy/ | ENT 盒子部署物（ARM64 compose override、systemd unit、preflight.sh） | T-MODEL-04 |
| upstream/internal/analytics/ | ChatBI（Executor/Dataset/Metric/Report/Opportunity + 测试） | T-BI-01~06 |
| upstream/internal/agent/tools/metric_query.go、sql_query.go、chart_render.go、metric_query_test.go | 经营分析工具（语义层/只读 SQL/图表渲染 + 测试） | T-BI-05 |
| upstream/internal/datasource/connector/nextcloud/dav_prefix_test.go | dav_prefix 覆盖与 scope 测试 | T-CON-04 |
| scripts/rebrand.mjs | UI 文案品牌替换脚本 | T-BRAND-02 |
| scripts/brand-scan.mjs | 构建产物品牌扫描（CI 阻断） | T-BRAND-03 |
| scripts/license-check.mjs | SBOM 许可证阻断检查 | T-CORE-04 |
| build/ci/ci.yml | CI 模板（go/前端测试、品牌扫描、SBOM） | T-CORE-03/04 |
