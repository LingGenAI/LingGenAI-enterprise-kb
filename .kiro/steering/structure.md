# structure.md — 仓库结构与协作约定

## 目录职责（基于 WeKnora 工作树）

> 实际布局：仓库根为产品工程（spec/工具链/交付物），`upstream/` 为 WeKnora 工作树（fork 开发主体）；自研 Go 包与前端品牌配置位于工作树内，独立工具位于根目录。

```
upstream/     WeKnora 工作树：业务开发主体；上游既有文件修改须登记根 UPSTREAM_PATCHES.md
  cmd/        上游入口（server/desktop/download 等），desktop 安装包逻辑在此增强
  internal/   上游后端主体；自研代码集中于以下新增包：
    internal/datasource/connector/mail/      邮件 IMAP 连接器
    internal/datasource/connector/wecom/     企业微信连接器
    internal/datasource/connector/erpdb/     ERP/MES/CRM 只读库连接器
    internal/datasource/connector/restapi/   通用 REST 连接器
    internal/datasource/connector/localfolder/ 个人电脑受管文件夹连接器
    internal/analytics/      ChatBI：语义层、Text2SQL、指标计算、DuckDB 执行器
    internal/modelruntime/   模型运行时与模型资产（Ollama/vLLM/内嵌 ONNX）
    internal/licensing/      License 验签与状态机（与上游隔离）
    internal/terms/          专业术语词典与查询扩展增强
  frontend/   Vue3 + TS + TDesign：知识库、数据源、数据分析报表、授权管理 UI
  migrations/ 数据库迁移（含自研表，命名 lgk_ 前缀隔离）
  config/     配置（含模型清单 lgk_models.yaml 定制）
deploy/       盒子版部署：compose override、systemd unit、ARM64 脚本
desktop/      安装包打包脚本与资源（按上游桌面壳工具链）
licensing/    License 签发 CLI（开发者本地使用，私钥不入库）
scripts/      自研工具链：rebrand.mjs / brand-scan.mjs / license-check.mjs 等
build/        CI 模板（build/ci/ci.yml）、SBOM 产物、签名公证脚本
eval/         评测集与评测报告
branding/     品牌资产（logo-source.png 与衍生图标）
.kiro/        spec 与 steering，开发范式单一事实源
```
upstream/     WeKnora fork 基线：只通过 rebase/merge 跟进上游，禁止直接写业务代码
cmd/          上游入口（server/desktop/download 等），desktop 安装包逻辑在此增强
internal/     上游后端主体；自研代码集中于以下新增包：
  internal/datasource/connector/mail/      邮件 IMAP 连接器
  internal/datasource/connector/wecom/     企业微信连接器
  internal/datasource/connector/erpdb/     ERP/MES/CRM 只读库连接器
  internal/datasource/connector/restapi/   通用 REST 连接器
  internal/datasource/connector/localfolder/ 个人电脑受管文件夹连接器
  internal/analytics/      ChatBI：语义层、Text2SQL、指标计算、DuckDB 执行器
  internal/modelruntime/   本地模型运行时管理（Ollama/vLLM 探测、模型清单、健康监控）
  internal/licensing/      License 验签与状态机（与上游隔离）
  internal/terms/          专业术语词典与查询扩展增强
frontend/     Vue3 + TS + TDesign：知识库、数据源、数据分析报表、授权管理 UI
migrations/   数据库迁移（含自研表，命名 lgk_ 前缀隔离）
config/       配置（含模型清单 builtin_models.yaml 定制）
deploy/       盒子版部署：compose override、systemd unit、ARM64 脚本
desktop/      安装包打包脚本与资源（electron-builder 不适用，按上游桌面壳工具链）
licensing/    License 签发 CLI（开发者本地使用，私钥不入库）
build/        CI 工作流、签名公证脚本、SBOM 生成脚本
eval/         评测集与评测报告
.kiro/        spec 与 steering，开发范式单一事实源
```

## 分层规则

1. 自研连接器只依赖上游 `datasource` 连接器接口，不得绕过框架直写知识库表。
2. `internal/analytics` 对业务库只读，统一经 DuckDB 执行器；禁止在 Agent 工具之外散落 SQL 执行。
3. `internal/licensing` 不得修改上游核心校验逻辑，通过中间件/初始化钩子接入。
4. 上游文件修改点必须集中登记 `UPSTREAM_PATCHES.md`，便于跟进上游版本。
5. 桌面壳与安装包只负责生命周期与分发，业务逻辑一律在 `internal/`。

## 命名与提交

- 需求 `REQ-XX`、任务 `T-模块-序号`、正确性属性 `P-XX`，提交信息必须可追踪。
- 连接器类型标识：小写中划线（`mail-imap`、`wecom`、`erp-db`、`rest-api`、`local-folder`）。
- 自研配置项统一 `LGK_` 前缀环境变量，不污染上游变量。

## 文档语言

spec、注释、提交信息使用中文；标识符、API 字段、代码使用英文。
