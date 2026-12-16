# LingGenAI-enterprise-kb

面向中小微企业的轻量化知识库 + 经营分析软件（收费许可授权），基于 MIT 许可的 WeKnora 二次开发（v2 选型，详见 `.kiro/steering/tech.md` 修订说明），按 kiro 风格 spec 范式开发。双版本：**LITE 轻量版**（普通企业 PC，CPU-only，内嵌 ONNX 跑 Embedding/Rerank，对话模型走企业平台/云端或本机 Ollama）与 **ENT 算力盒子版**（DGX Spark 等 ARM64 盒子，全模型本地化含 VLM/ASR 多模态）。

## 工程约束（所有协作者必须遵守）

1. **开发范式**：一切功能先改 `.kiro/specs/desktop-kb/` 下的 `requirements.md` / `design.md` / `tasks.md`，再写代码；任务完成必须回写 tasks.md 勾选状态。项目级约定见 `.kiro/steering/`。
2. **许可证红线**：只允许引入 MIT / Apache-2.0 / BSD / ISC 等允许闭源商用分发的依赖；禁止引入 GPL / AGPL / SSPL / 含附加商用限制条款的组件进入分发物。**唯一例外：ffmpeg（LGPL）仅允许以独立进程方式调用与分发**，附源码获取说明，禁止静态链接。模型权重许可证（Qwen/bge 等）须逐项登记核验。新增依赖必须登记到 `SBOM`（任务 T-REL-03）。
3. **合规红线**：不得复制任何所在单位的代码、文档、数据；不得使用工作设备与工作时段开发；所有上游代码保留原始版权与 LICENSE 声明。
4. **数据安全**：客户数据默认不出域；遥测默认关闭；任何外联（模型 API、更新检查、授权校验）必须可配置且可完全离线。
5. **技术栈**：Go（后端/连接器/桌面壳，沿用上游 go.mod 版本）+ Vue 3 / TypeScript / Vite / TDesign（前端）；Node.js 仅作前端构建工具链；DuckDB 为默认分析引擎；模型运行时为 Ollama/vLLM（外部组件）；禁止引入第二语言运行时作为必需组件（上游沙箱、OCR 等可选侧车除外，且必须可裁剪）。
6. **分发**：源码与安装包仅托管于 GitHub / Gitee 私有仓库，企业客户凭授权访问；发布产物必须带签名与授权校验。
7. **品牌**：UI 品牌统一为 **LingGenAI**，logo 使用 `branding/` 选定资产；所有用户可见页面禁止出现"WeKnora"字样（关于/许可页上游版权与 MIT 致谢为唯一白名单），CI 品牌扫描必过；新增页面必须引用 `frontend/src/config/branding.ts` 品牌配置。

## 目录结构（规划）

```
.kiro/steering/            项目级约定（product/tech/structure）
.kiro/specs/desktop-kb/    需求、设计、任务三文档
upstream/                  WeKnora 工作树（开发主体，保留 LICENSE 与 THIRD_PARTY_NOTICES）；
                           自研集中在 upstream/internal/{datasource/connector/*,analytics,modelruntime,licensing,terms}
                           与 upstream/frontend/src/config/branding.ts；上游既有文件修改须登记根 UPSTREAM_PATCHES.md
deploy/                    算力盒子版部署（ARM64 compose / systemd）
desktop/                   桌面安装包打包脚本与资源
licensing/                 授权签发与校验工具（私钥不入库）
scripts/                   自研工具链（rebrand / brand-scan / license-check）
build/                     CI 模板与 SBOM 产物
eval/                      评测集与评测报告
branding/                  品牌资产（logo 与衍生图标）
```

## 构建与测试（落地后更新为实际命令）

- 国内镜像约定：Go 依赖 `GOPROXY=https://goproxy.cn,direct`；npm 使用 `registry=https://registry.npmmirror.com`（frontend/.npmrc）；GitHub 大文件优先经国内镜像代理获取并抽样校验；模型资产默认 ModelScope 镜像可配。
- 构建 Lite：`make build-lite`（前端 + Go 单二进制）
- 盒子版：`docker compose up`（ARM64 镜像，模型走本地 Ollama）
- 桌面包：`scripts/package-lite.sh` 增强版（macOS dmg / Windows 安装包）
- 测试：`go test ./...`（含 rapid 属性测试）、前端 `tsx --test`；工具链 `node --test scripts/*.test.mjs`
- 需求追踪：代码提交信息引用任务号（如 `T-CON-02`）与需求号（如 `REQ-05`）。
