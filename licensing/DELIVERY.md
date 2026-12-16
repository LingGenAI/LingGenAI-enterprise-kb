# 企业授权下载与交付 SOP（T-REL-02，REQ-15.2/22.3）

## 交付流程（订单 → 收款 → 签发 → 下载授权 → 激活）

1. **订单登记**（开发者本地 `licensing/` 台账）：
   记录企业名称、版本（LITE/ENT）、站点数、用户数上限、增值模块、金额、收款方式、订单号（orderRef）。
2. **收款确认**：对公转账到账后（合同+发票流程），在台账标记 paidAt。
3. **License 签发**：
   ```bash
   LGK_PRIVATE_KEY_FILE=/path/to/private.key go run ./cmd/lgk-license sign \
     --licensee "示例企业" --edition ent --sites 1 --users 50 --days 365 \
     --order ORD-2026-001 --out "示例企业.lgk-license" --ledger licensing/ledger.jsonl
   ```
   私钥仅经环境变量传入，不入库；签发记录追加台账（licenseId 与 orderRef 对账）。
4. **仓库下载授权**：GitHub 私有库 `zhoujiarong139/LingGenAI-enterprise-kb` 添加企业账号为协作者（Read 权限）；Gitee 同步镜像同理。客户用其账号下载 Release 产物与源码。
5. **客户离线激活**：安装后在「设置 → 授权」导入 `.lgk-license` 文件（或 POST /api/v1/license/activate），验签通过后启用对应版本与模块。
6. **续费/增购**：换发新 License（新有效期/用户数），客户导入即生效，数据配置不动。

## 撤销与风控

- 撤销下载权限：移除仓库协作者。
- License 吊销：将 licenseId 加入吊销列表随更新下发（后续 T-LIC-04 吊销机制）。
- 试用到期：写操作禁用、读操作保留（不删除客户数据），提醒续费。

## 合规要点

- 经营性收费需注册经营主体（个体工商户/公司）并依法开票纳税（T-PAY-02）。
- 央国企技术人员须先完成单位兼职/职务成果报备（见 compliance-log.md）。
- 分发物保留上游 WeKnora LICENSE 与 THIRD_PARTY_NOTICES（SBOM 与许可证检查 CI 必过）。
