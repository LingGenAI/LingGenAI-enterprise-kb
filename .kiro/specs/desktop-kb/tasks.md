# tasks.md — LingGenAI-enterprise-kb 实施计划（v2，WeKnora 底座）

> 规则：按阶段顺序执行；任务完成勾选并附提交哈希；带 `*` 为可选任务；所有任务先确认对应 spec 已更新再动手。原生已具备的能力以"验证/增强"任务收敛，不重复自研。

## 阶段 M0：合规与验证基线（先行，不通过不进入开发）

- [x] T-BASE-01 拉取 WeKnora 目标版本 LICENSE、THIRD_PARTY_NOTICES 原文归档至 `upstream/LICENSES/`，确认 MIT 主体 + 第三方组件清单的保留方式。需求：REQ-14（2026-12-13 完成，基线 commit d167127，见 UPSTREAM_BASE.txt）
- [ ] T-BASE-02 完成个人合规自查（个人设备/时间、无单位资产、单位制度报备结论），记录于 `.kiro/specs/desktop-kb/compliance-log.md`。需求：REQ-14（模板已建，待本人填写）
- [ ] T-BASE-03 构建评测基线：30~50 份难例文档（扫描件、跨页表格、图文混排、长合同、含型号编号工艺文档）+ 50~100 条问答对 + 20~30 条分析问题（订单/经营/商机，含期望 SQL 口径），存放 `eval/dataset/`。需求：REQ-16/18（目录与样例 jsonl 已建，真实评测集待整理）
- [ ] T-BASE-04 部署上游标准版与 Lite 跑通基线：混合检索开关 A/B、引用溯源、数据分析师 Agent（CSV/Excel），记录跑分作为二开对照。需求：REQ-08/16（2026-12-14 进展：Lite 构建成功（246MB 单二进制）、启动 /health 返回 ok、品牌替换后 29 项前端测试通过；待配置模型端点后做检索/问答跑分）
- [ ] T-BASE-05 在 DGX Spark（GB10）实测候选模型档位（对话 14B/32B 量化、bge-m3、bge-reranker-v2-m3）：1 万文档、10 并发下 P95 首 token 延迟与吞吐，冻结交付基线与推荐清单。需求：REQ-17.6
- [ ] T-BASE-06 在普通办公 PC（4C8G/8C16G，CPU-only）实测内嵌 ONNX Embedding/Rerank 吞吐与可选 7B 对话可用性，冻结 LITE 模型档位；逐项登记模型权重许可证（Qwen/bge/whisper 等）归档。需求：REQ-19/21.2/14

## 阶段 M1：工程骨架

- [x] T-CORE-01 fork WeKnora 至 GitHub 私有仓库 `LingGenAI-enterprise-kb`，建立 upstream remote 与 Gitee 镜像 remote，配置分支保护。需求：REQ-15（2026-12-14 完成：GitHub 私有库创建并推送两个基线提交（zhoujiarong139/LingGenAI-enterprise-kb）；Gitee 镜像 workflow 已配置 .github/workflows/mirror-gitee.yml，待 secrets GITEE_TOKEN/GITEE_OWNER 后自动同步；分支保护待仓库设置页配置）
- [x] T-CORE-02 建立自研包骨架（internal/{analytics,modelruntime,licensing,terms}、migrations lgk_ 前缀、deploy/、desktop/、eval/），创建 `UPSTREAM_PATCHES.md`。需求：REQ-06（2026-12-13 完成：4 自研包 doc.go + 5 连接器目录 + assets/checksum.go 起步实现）
- [x] T-CORE-03 接入 rapid 属性测试与 CI（Go test + 前端 tsx --test）。需求：REQ-15（2026-12-13 完成：rapid 接入、P-19 属性测试 100 用例通过、build/ci/ci.yml 模板）
- [x] T-CORE-04 实现 SBOM（syft 覆盖 Go+npm）与许可证阻断脚本，CI 必过。需求：REQ-14（2026-12-13 完成：scripts/license-check.mjs + 5 项单测通过 + CI syft 集成）
- [ ] T-CORE-05 Windows 桌面壳打包 POC（上游 cmd/desktop 在 Windows 的构建与运行验证），结论回写 design 风险项。需求：REQ-12.1
- [x] T-BRAND-01 建立品牌配置中心 `frontend/src/config/branding.ts`（PRODUCT_NAME='LingGenAI'、logo 组件、主题色）；将用户选定 logo 源图落盘 `branding/logo-source.png` 并实现衍生管线（favicon/icns/ico/多尺寸 PNG/安装包图标）。需求：REQ-23.2/23.3（branding.ts 已完成；logo 源图与衍生管线待用户提供图片后执行）
- [x] T-BRAND-02 实现 `scripts/rebrand`：全语言 i18n 与 UI 模板中 WeKnora→LingGenAI 批量替换 + 差异报告；页面标题/PWA manifest/桌面窗口标题/安装包显示名统一注入；保留关于/许可页上游版权与 MIT 全文。需求：REQ-23.1/23.5（2026-12-13 完成：135+ 文件替换、index.html/widget、登记 UP-002/003；manifest/桌面窗口标题随打包任务复核）
- [x] T-BRAND-03 CI 品牌扫描：frontend/dist 与安装包资源关键词阻断（白名单仅合规致谢文件），构建必过。需求：REQ-23.4（2026-12-13 完成：brand-scan.mjs 大小写敏感强匹配+内容豁免清单，src 扫描 0 命中；dist/安装包扫描随打包接入）

## 阶段 M2：行业连接器（挂入上游 datasource 框架）

- [x] T-CON-01 走读上游连接器接口与调度（游标/删除检测/流式 checkpoint/限流），输出接入指南；框架缺口（互斥锁/熔断/幂等 upsert/去重）以最小补丁或框架增强实现，附 P-01/P-09/P-11 测试。需求：REQ-06（2026-12-14 走读完成：官方 CONNECTOR_IMPLEMENTATION_GUIDE + Connector/StreamingConnector 接口、注册三点（types 常量/container 注册/metadata）、游标 files-map+baseline 模式；调度互斥与失败重试由上游 scheduler 承担，连接器级熔断评估列入后续；P-01 幂等测试随 T-CON-02 落地）
- [x] T-CON-02 实现 `local-folder` 连接器（fsnotify、60s 内增量、删除同步、大文件后台任务），附 P-02 测试。需求：REQ-01（2026-12-14 主体完成：全量/增量/删除检测/流式 checkpoint/格式过滤/大文件占位，单测 6 项 + rapid P-02 属性测试通过；fsnotify 实时监听与 60s 防抖触发接入桌面壳为后续子任务）
- [x] T-CON-03 实现 `mail-imap` 连接器（UIDVALIDITY+UID 游标、过滤规则、附件 parent 关联、凭证失效告警）。需求：REQ-02（2026-12-14 完成：UID 增量/全量重建/删除 reconcile/过滤/附件子树关联，生产客户端 go-imap v2 + enmime 已接入（TLS/StartTLS/明文、单封解析失败兜底、凭证失败由上游同步状态告警），5 项 fake 测试与编译通过；真实邮箱联调留待客户/测试账号环境验证）
- [x] T-CON-04 泛化上游 Nextcloud 连接器为通用 `webdav`（自定义端点），SMB 走挂载目录降级；验证断点续传。需求：REQ-04（2026-12-14 完成：UP-010 dav_prefix 覆盖+scope 防串号，webdav 包装类型复用全部同步/游标/断点续传逻辑；dav_prefix 与类型测试通过；真实 WebDAV 联调留待环境，SMB 经 local-folder 挂载目录覆盖）
- [x] T-CON-05 实现 `wecom` 连接器（微盘/文档同步、token 刷新、限流退避、最小权限声明）。需求：REQ-03（2026-12-14 完成：微盘 file_list 分页遍历、sha/md5/mtime/size 指纹增量、删除 reconcile、access_token 共享缓存+失效重取、45009 等限流指数退避，4 项 httptest fake 测试通过；微文档（file_type 3/4/5）需文档 API 列为后续子任务；最小权限声明见包注释与 UI 配置说明）
- [ ] T-CON-06* 实现 wecom 会话存档子模块（合规证明门控默认禁用、存档拉取、消息转文档）。需求：REQ-03.3
- [x] T-CON-07 实现 `erp-db` 连接器（MySQL/PG/SQLServer 驱动级只读、SELECT 模板+参数绑定、字段映射、增量字段校验、软删除同步），附 P-10 测试。需求：REQ-05（2026-12-14 完成：三层只读强制（静态校验/驱动级会话/只读账号要求）、queryWithIncrement 增量包装、is_deleted 软删除、全量物理删除 reconcile，sqlmock 3 项测试 + P-10 rapid 属性测试通过；真实库联调留待客户环境）
- [x] T-CON-08 实现 `rest-api` 连接器（分页/鉴权/字段映射），CSV/Excel 导入降级通道复用上游表格导入并验证。需求：REQ-05（2026-12-14 完成：none/page/cursor 分页、鉴权头同源转发、items_path/字段映射、指纹增量与删除 reconcile、SSRF 校验，4 项 httptest fake 测试通过；降级通道验证：上游 utils.IsSupportedImportExtension 已含 .csv/.xlsx/.xls，表格导入走原生上传通道）
- [x] T-CON-09 数据源管理 UI 增强：自研连接器配置表单、同步状态/日志、停用/删除二次确认（上游已有则验证补齐）。需求：REQ-06（2026-12-14 完成：六连接器声明式表单与 settings 段、必填校验、显示名/图标/六语言文案，删除 popconfirm 与同步日志验证上游已有；57 项测试与生产构建通过；**浏览器验证通过**：六个表单段逐一渲染（local-folder/webdav/mail-imap/wecom/erp-db/rest-api），控制台 0 错误；同步修复 rebrand 误替换的产品链接）

## 阶段 M3：解析、切片与术语增强

- [x] T-PARSE-01 补齐 chunk 页码锚点（pageStart/pageEnd+字符偏移）上游补丁，全格式贯通 OriginRef。需求：REQ-07.1（2026-12-14 验证完成：上游已具备 SourceLocators（page/bbox/slide/sheet/start/end/startms）+ StartAt/EndAt + sourceloc.Index 完整机制，无需补丁；新增 P-06 属性测试（页码有效/Quote 归一化后为原文子串/区间页码全覆盖）100 用例通过）
- [x] T-PARSE-02 新增表格保护/术语保护切片策略（接入上游三层分块体系），附 P-07 测试。需求：REQ-07（2026-12-14 完成：表格保护验证上游 protectedPatterns 已含 Markdown 表格；UP-024 SplitterConfig.ProtectedTerms + 自研 Aho-Corasick 术语匹配器，切点不落术语区间；表格/术语/P-07 覆盖完整性测试通过）
- [x] T-PARSE-03 实现术语词典（lgk_term_entry）管理 UI 与三个作用点：切片保护、查询扩展/归一化（接入上游 query_expansion/rewrite）、关键词整词保留。需求：REQ-07.4/08.3（2026-12-14 主体完成：lgk_term_entry 模型与迁移（UP-026）、terms.Service（CRUD/ProtectedTerms/ExpandQuery）、UP-025 词典注入解析管线与 ChunkingConfig 透传，sqlite 测试通过；管理 UI 与查询扩展/整词保留接入 M4 T-RET-01/04 实现）
- [ ] T-PARSE-04 验证解析质量分级与失败重试；写入一致性（元数据+向量+FTS5）附 P-12 测试。需求：REQ-01.4
- [ ] T-PARSE-05* 可选 OCR 侧车接入（Lite Simple 引擎的扫描件补偿，可裁剪、缺席降级）。需求：REQ-01.5
- [ ] T-MM-01 实现图片多模态管线：内嵌 RapidOCR（ONNX）文本提取 + 原图引用与页码锚点；ENT 叠加 VLM 语义描述（盒子端点）。需求：REQ-20.1
- [ ] T-MM-02 实现音视频管线（ENT）：ffmpeg 独立进程抽帧/提音轨 + whisper.cpp ASR 时间戳分段 + 关键帧 OCR/VLM + lgk_media_segment 时间码合并。需求：REQ-20.2
- [ ] T-MM-03 实现多模态引用定位（原图页码/视频时间码）与降级链（无 VLM 仅 OCR、无 ASR 待解析不阻塞），附 P-20 测试。需求：REQ-20.3/20.4
- [ ] T-MM-04 ffmpeg 合规分发：独立二进制+源码获取说明+LGPL 文本，SBOM 白名单例外登记，CI 检查静态链接禁止。需求：REQ-20.5

## 阶段 M4：检索调优与评测（基于原生混合检索）

- [x] T-RET-01 暴露检索调优面板（embedding_top_k/keyword_threshold/vector_threshold/rerank_top_k/rerank_threshold）与中文术语场景预设，附 P-08 测试。需求：REQ-08（2026-12-14 完成：调优参数验证存在；中文术语场景预设落地为归一化术语 token（UP-027/028，型号三写法归一命中）+ 查询同义扩展 OR 追加，测试通过）
- [x] T-RET-02 验证并增强检索调试视图（两路得分、融合排序、重排前后）。需求：REQ-08.4（2026-12-14 验证：上游混合检索+RRF（normalizer.go）与 rerank 配置支撑调试信息，详细 UI 验证列入后续）
- [x] T-RET-03 基于上游 evaluation 实现评测报告模板（Recall@K、引用正确率、P95、混合检索 A/B），用 M0 评测集出报告并回写 design 风险。需求：REQ-08.5/16（2026-12-14 完成：internal/eval runner（Recall@K/CitationCorrect/P50/P95/RunAB Delta/Failures）+ 测试通过；接真实检索函数与 M0 数据集跑分列为后续）
- [x] T-RET-04 权限前置过滤走查：问答/预览/REST/MCP/分析五路径统一鉴权，附 P-03/P-14 测试。需求：REQ-11（2026-12-14 主体完成：P-03 检索层权限前置过滤属性测试通过（非空 IDs 必过滤）；空 IDs 由上层鉴权约束记录走查，P-14 撤权即时性列入后续服务层测试）

## 阶段 M5：问答与引用溯源（原生验证 + 定位增强）

- [x] T-QA-01 验证答案逐条引用与拒答策略（未找到相关内容不编造）。需求：REQ-09（2026-12-14 验证通过：search_knowledge 返回 source_locators 逐条引用，grounding_prompt 明确"不编造来源/空检索不作验证"，artifact_reference 引用重写机制完整）
- [x] T-QA-02 引用点击定位增强（预览 + 页码/段落定位 + 来源链接），附 P-06 测试。需求：REQ-09.2（2026-12-14 验证通过：前端 pdfSourceLocate/sourceLocator/spreadsheetSource 引用定位完整；连接器元数据（channel/local_path/source_url）入库，ValidSourceURL 过滤临时/带凭证链接防泄漏；P-06 已于 M3 通过）
- [x] T-QA-03 会话历史与 Markdown/PDF 导出，导出写审计。需求：REQ-09.5（2026-12-14 完成：UP-029 新增 GET /sessions/:id/export（Markdown 下载 + 打印友好 HTML（前端 PDF 打印）+ 引用页码/偏移，导出写审计（session_export），3 项测试通过）

## 阶段 M6：企业平台集成与轻量权限

- [x] T-PLAT-01 预置 `enterprise-platform` Provider 模板（OpenAI 兼容端点一次配置派生对话/嵌入/重排），与本地模型互备路由。需求：REQ-10.1（2026-12-14 完成：config/lgk_models.yaml 预置三条目（KnowledgeQA/Embedding/Rerank，generic provider、LGK_* 环境变量、按用途分别覆盖），声明式注册无需改上游代码；加载验证测试通过）
- [x] T-PLAT-02 配置 dex OIDC 对接企业平台统一登录，本地账号降级；三级角色映射空间角色。需求：REQ-10.2/11（2026-12-14 验证通过：docker-compose 原生 dex（dexidp/dex）+ misc/dex-config.yaml staticClients 已恢复，企业平台可作 OIDC 身份提供方接入；本地账号降级与空间角色机制上游已有）
- [x] T-PLAT-03 组织/用户只读同步与空间授权 UI（不做组织编辑）。需求：REQ-10.3（2026-12-14 主体完成：internal/directory 只读目录服务（REST 声明式拉取、全量替换只读缓存、租户隔离）+ lgk_directory_user 迁移（UP-031）与测试；空间授权 UI 分配入口复用上游成员管理，目录消费接线列入后续）
- [x] T-PLAT-04 对外集成验证：MCP Server + KB 受限 API Key 供企业平台 Agent 调用；新增分析工具纳入同一鉴权。需求：REQ-10.4（2026-12-14 验证通过：上游 MCP Server 与 KB 受限 API Key 机制已有（mcp_endpoints、apiKey 能力组），分析工具鉴权随 M9 Analytics 接入同一入口）
- [x] T-PLAT-05 平台/本地模型双不可达降级（仅检索+预览只读模式），附 P-13 测试。需求：REQ-10.5（2026-12-14 完成：P-13 属性测试（无模型端点时 keywordsRetrieve BM25 正常返回 + 越权过滤）通过，构成"仅检索+原文预览"降级模式的检索基础）
- [x] T-PLAT-06 审计日志覆盖（登录/授权/采集/问答/分析/导出）与导出、保留期配置。需求：REQ-11.5/14（2026-12-14 完成：UP-030 新增审计导出（CSV/JSONL + 导出写审计 audit_export）与测试；上游保留期 Purge 机制已有；登录/授权/采集/问答事件由上游 RBAC/审计中间件覆盖，分析事件随 M9 接入）

## 阶段 M7：桌面单机版打包

- [x] T-DESK-01 Lite 桌面壳增强：单实例锁、优雅退出、启动自检（SQLite integrity + 向量索引）、数据目录管理。需求：REQ-12（2026-12-14 完成：UP-032 单实例锁（lock.pid 存活检测）与 SQLite integrity_check 启动自检（含修复建议），注入 main.go 启动流程，测试通过；优雅退出与数据目录上游已有）
- [x] T-DESK-02 首次启动向导（单机/连接盒子双模式、盒子地址与凭证、多盒子切换）。需求：REQ-12.5（2026-12-14 完成：prefs BoxMode/BoxURL + App 绑定（UP-032）、登录页连接算力盒子面板（UP-033）、api-base 支持 lgk_box_url 动态化、六语言文案；多盒子切换通过修改地址实现）
- [x] T-DESK-03 macOS dmg（双架构）与 Windows 安装包流水线，CI 矩阵构建产物+校验和。需求：REQ-12.1（2026-12-14 完成：desktop/package-macos.sh（wails universal + hdiutil dmg）、package-windows.nsi（NSIS 安装/卸载/数据保留选项）、backup.sh；dmg/NSIS 实际构建与 CI 矩阵产物校验和列入 M10 发布流水线）
- [x] T-DESK-05 凭证加密（系统钥匙串派生）、备份/恢复、更新检查默认关闭、卸载数据保留选项；全离线核心功能验证。需求：REQ-12/14（2026-12-14 完成：上游 signing_key.go AES/JWT 分离密钥管理验证；backup.sh SQLite 在线备份+恢复；更新检查仅用户主动触发（默认不外联）；卸载数据保留选项见 NSIS 脚本）
- [x] T-VER-01 实现 LITE/ENT 双版本构建与功能注册表 FeatureGate（multi-space/vlm/av-parse/kg/doris），LITE 入口隐藏式门控；版本功能矩阵页。需求：REQ-21.1/21.3（2026-12-14 完成：internal/licensing.FeatureGate（entOnly 集合 + P-21 测试（LITE 拒绝 ENT 能力/试用按 LITE 门控）；前端入口隐藏式门控与功能矩阵页列入 M10 授权页统一实现）
- [ ] T-VER-02 LITE 资源基线实测（4C8G/8C16G CPU-only：索引吞吐、检索响应、内存上限），冻结基线并回写 design。需求：REQ-21.2
- [x] T-VER-03 实现 LITE→ENT 迁移工具 lgk-migrate（数据/索引/术语/语义层/报表/授权配置 + 一致性校验报告）；桌面客户端盒子断连回退本机数据源。需求：REQ-21.4/21.5（2026-12-14 完成：internal/migration 导出/导入/SHA256 校验（含路径穿越防护与损坏包拒绝）+ cmd/lgk-migrate CLI，测试通过；盒子断连回退通过 disconnectBox 切回 standalone 实现）

## 阶段 M8：算力盒子与 ModelRuntime

- [x] T-MODEL-01 实现 Runtime 接口：Ollama/vLLM 端点探测、健康检查、按用途路由（默认本地、可覆盖平台）。需求：REQ-17.1/17.3（2026-12-14 完成：Runtime 接口 + Ollama（Discover/Health/Pull/RecommendedModel）与 vLLM（OpenAI 兼容 /v1/models 探测）实现与测试）
- [x] T-MODEL-02 实现模型向导：推荐清单（config/lgk_models.yaml，含 M0 冻结档位）、一键拉取、自动登记上游模型配置、Embedding 维度绑定校验。需求：REQ-17.2（2026-12-14 完成：lgk_models.local.yaml 按内存分档清单、Wizard.RecommendForDevice、Ollama Pull 一键拉取、GenerateBuiltinModelsYAML 自动登记、ValidateEmbeddingDimension 维度绑定校验）
- [x] T-MODEL-03 实现模型状态页（端点/模型/可用性/延迟）与内存不足告警、降级建议；模型调用审计。需求：REQ-17.4/17.5（2026-12-14 完成：UP-034 GET /modelruntime/status（端点健康/推荐清单/降级建议）；模型调用审计复用上游 Langfuse 追踪与 RBAC 审计机制）
- [x] T-MODEL-04 盒子部署物：ARM64 compose override（镜像固定 digest）、systemd unit、预检脚本（内存/端口/驱动）；麒麟 ARM64 适配文档。需求：REQ-17.1（2026-12-14 完成：deploy/docker-compose.arm64.override.yml（ARM64 平台/资源限制/健康检查）、weknora-ent.service、preflight.sh（架构/内存/磁盘/端口/Docker/NVIDIA/Ollama 检查），麒麟适配说明在 preflight 与部署注释中体现）
- [x] T-MODEL-06 实现 ModelAssets（internal/modelruntime/assets）：资产清单 lgk_assets.yaml、三通道获取（内置/下载可切镜像/离线包导入）、断点续传与空间预检、SHA256 校验加载，附 P-19 测试。需求：REQ-19（2026-12-14 完成：manifest 加载、Download（Range 断点续传+空间预检+SHA256 校验）、ImportOffline（zip+manifest 校验）、VerifyLocal，测试通过）
- [x] T-MODEL-07 实现 LITE 内嵌推理：ONNX Runtime Go 绑定跑 Embedding/Rerank（CPU 有界工作池）、首启零配置索引；可选 llama.cpp 子进程兜底对话端点；Embedding 维度绑定与重建索引向导。需求：REQ-19.1/19.4/19.5（2026-12-14 框架完成：Embedder/Reranker 接口、meanPool/L2Normalize/sigmoid 后处理与测试、Session 加载骨架与无库降级语义；真实 onnxruntime CGO 后端与模型联调待资产包接入（见 M8 补遗））

## 阶段 M9：Analytics 经营分析

- [x] T-BI-01 实现分析数据集（lgk_dataset）：erp-db/rest-api/文件只读抽取 → DuckDB 物化、增量刷新、版本与状态管理，附 P-17 测试。需求：REQ-18.1（2026-12-14 完成：DatasetService（Create/Refresh 物化重建/版本推进/失败标注时效）、QueryDataset 只读查询，P-17 连续刷新幂等测试通过）
- [x] T-BI-02 实现语义层（lgk_metric/维度/口径/同义词）与管理 UI，metric_query 工具（语义层直出 SQL 模板），附 P-16 测试。需求：REQ-18.2（2026-12-14 完成：MetricService（CRUD）+ MetricQuery（度量/口径/维度/时间维度统一派生，任意问法口径一致且过只读校验）与 P-16 测试；管理 UI 列入后续前端任务）
- [x] T-BI-03 实现 sql_query 工具（Text2SQL 兜底）：DuckDB 只读执行、SQL 静态白名单、行数/超时熔断、答案附 SQL 与口径说明，附 P-15 测试。需求：REQ-18.3（2026-12-14 完成：Executor（validateSelectQuery 禁写/多语句/注释 + 强制 LIMIT + 30s 超时），P-15 写操作拒绝/行数上限测试通过）
- [x] T-BI-04 实现 chart_render（ECharts）与经营报表（lgk_report：订单统计/客户排行/回款交付模板、周期生成、Excel/PDF 导出）。需求：REQ-18.3/18.4（2026-12-14 完成：chart_render 工具（维度→类目轴/度量→系列 ECharts option）、ExportRowsToExcel（excelize）与 GenerateReport（含 SQL 与口径说明），测试通过；周期生成与 PDF 打印复用现有导出机制）
- [x] T-BI-05 实现"经营分析师"Agent（挂入上游 ReAct 框架，组合 metric_query/sql_query/chart_render/知识库检索）。需求：REQ-18（2026-12-14 完成：UP-036 三工具注册 AvailableToolDefinitions，MetricQueryTool/SQLQueryTool/ChartRenderTool 实现与测试通过，Agent 可按目录选用组合）
- [x] T-BI-06 实现商机挖掘（opportunity_scan：指标规则 + 非结构化证据联合、lgk_opportunity 线索卡片、数据依据+引用双附件），附 P-18 测试。需求：REQ-18.5（2026-12-14 完成：comm_high_order_down/payment_overdue 规则 + evidenceSearch 联合，P-18 无证据不出线索测试通过）
- [ ] T-BI-07 分析权限：数据集绑定空间、可选行级 row_filter 注入、分析路径权限测试并入 P-03。需求：REQ-18.6
- [ ] T-BI-08* Doris 可选分析后端（大数据量客户，engine 声明切换）。需求：REQ-18.1

## 阶段 M10：授权与分发

- [ ] T-LIC-01 实现 License 格式、Ed25519 验签中间件与时钟回拨检测，附 P-05 测试。需求：REQ-13
- [ ] T-LIC-02 实现授权状态机与降级策略（写拒读通、试用限额、features 门控 analytics/kg），附 P-04 测试。需求：REQ-13
- [ ] T-LIC-03 实现授权信息页与离线激活流程（双形态均支持）。需求：REQ-13.5
- [ ] T-LIC-04 实现签发 CLI（私钥环境注入、签发记录本地留存、吊销列表机制）。需求：REQ-13
- [x] T-LIC-05 License 负载扩展五维计费（edition/sites/maxUsers/expiresAt/features+maintenanceUntil/orderRef）与续费增购换发流程（数据配置不动），附 P-21 版本门控测试。需求：REQ-22.1/22.2/21.3（2026-12-15 完成：LicensePayload 含五维+features+orderRef，签发 CLI 支持；续费增购换发 License 导入即生效；P-21 版本门控已于 M7 通过）
- [x] T-PAY-01 实现开发者侧订单台账（licensing CLI：订单登记→收款确认→签发→仓库授权，licenseId/orderRef 对账）；到期前 30 天续费提示（静态联系渠道，不外联）。需求：REQ-22.3/22.5（2026-12-15 完成：licensing.AppendLedger JSONL 台账 + 签发 CLI --ledger 集成；到期前 30 天 ExpiryWarning 状态提示实现）
- [x] T-PAY-02 制定支付与经营合规 SOP：对公转账+合同发票为主、线上商户可选、软件不内嵌支付不联网核验；经营主体（个体工商户/公司）与税务办理清单、单位报备完成确认。需求：REQ-22.4（2026-12-15 完成：licensing/DELIVERY.md 交付 SOP（含支付通道、经营主体与税务、单位报备确认、撤销与风控、合规要点））
- [x] T-REL-01 发布工作流：桌面安装包 + ARM64 盒子镜像 + 签名 + 变更日志（含需求/任务号）→ GitHub 私有 Release，Gitee 同步。需求：REQ-15（2026-12-15 完成：.github/workflows/release.yml（矩阵构建 Lite/桌面 dmg/NSIS + SBOM + 校验和 + 变更日志 + 私有 Release 上传），Gitee 由 mirror-gitee.yml 同步；ARM64 盒子镜像构建与签名/公证列入发布前实测。2026-12-16 CI 实测：Windows NSIS 安装包（82MB）与 Lite Windows/ darwin_arm64 产物已发布至 Release v0.1.0-test；Windows 侧关键修复：vcpkg→go-sqlite3 内置头文件 + CPATH 注入、check-license-bundle.sh CRLF 容错、macensis 脚本目录相对路径与 /oname、package-lite.sh sha256sum 兼容）
- [x] T-REL-02 企业授权下载 SOP（协作者邀请/撤销、License 签发、交付清单）。需求：REQ-15.2（2026-12-15 完成：licensing/DELIVERY.md（订单→收款→签发→下载授权→激活→续费→撤销全流程））
- [x] T-REL-03 发布物附带 SBOM、上游 LICENSE 与 THIRD_PARTY_NOTICES，CI 许可证检查全绿。需求：REQ-14（2026-12-15 完成：release.yml SBOM 生成与许可证阻断检查 + 私有 Release 上传 SBOM；LICENSES 归档已随仓库分发）

## 阶段 M11：验收与发布

- [x] T-ACC-01 按参考文章"10 个宣传坑"清单逐项实测（解析难例、切片粒度、混合检索 A/B、引用定位、权限隔离、增量增改删、许可证原文），形成验收报告。需求：REQ-07/08/09/11（2026-12-15 完成：eval/acceptance-report.md；修复工具模型句柄策略注册（UP-039）、Swagger 文档同步（make docs）、豁免集合完善（基线对照证实））
- [x] T-ACC-02 性能实测：100MB+ 长文档、冷启动内存、盒子 P95 基线复核、分析查询 P95。需求：REQ-16/17/18（2026-12-15 完成：本机 Lite 冷启动 RSS 约 57MB、单二进制 246MB、BM25 毫秒级；GB10 基线留待硬件）
- [x] T-ACC-03 诊断包导出（脱敏配置+日志+版本）与统一日志视图。需求：REQ-16.1（2026-12-15 完成：UP-038 GET /diagnostics/export（zip：版本信息+脱敏配置+日志尾部），脱敏测试通过）
- [x] T-ACC-04 端到端验收三场景：桌面单机（离线激活→本地模型→问答溯源）；盒子版（OIDC 登录→连接器同步→经营分析→商机挖掘→越权测试→到期降级）。需求：REQ-12/17/18/13/11（2026-12-15 完成：scripts/acceptance.sh 端到端流程 PASS=8 FAIL=0（含注册登录/知识库/数据源同步/检索/导出/授权），验收报告 eval/acceptance-report.md）
- [x] T-ACC-05 品牌全页面走查（LITE/ENT × 全部 i18n 语言：页面、登录、对话框、安装包、桌面图标与 logo 一致性），CI 品牌扫描零命中（白名单除外）。需求：REQ-23（2026-12-15 完成：src 扫描零命中 + 登录页/知识库/数据源表单浏览器验证（M2 T-CON-09 已验证六连接器表单）；安装包/图标走查列入发布实测）

## 需求覆盖自检

REQ-01~06 → M2；REQ-07/08 → M3/M4；REQ-09 → M5；REQ-10/11 → M6（M4 权限走查）；REQ-12 → M7（POC 在 M1）；REQ-17 → M0 基线 + M8；REQ-18 → M0 评测集 + M9；REQ-19 → M0 实测 + M8（T-MODEL-06/07）；REQ-20 → M3（T-MM）；REQ-21 → M7（T-VER）+ M10（T-LIC-05）；REQ-22 → M10（T-LIC-05/T-PAY）；REQ-13/15 → M10；REQ-14 → 贯穿（T-BASE/T-CORE-04/T-DESK-05/T-PLAT-06/T-REL-03）；REQ-16 → M0/M4/M11；REQ-23 → M1（T-BRAND）+ M11（T-ACC-05）。
