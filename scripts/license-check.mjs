#!/usr/bin/env node
/**
 * license-check.mjs — 分发物许可证阻断检查（T-CORE-04，REQ-14）
 * 输入：CycloneDX SBOM JSON（CI 由 syft 生成）。
 * 规则：禁止 GPL/AGPL/SSPL/未知许可进入分发物；ffmpeg(LGPL) 仅独立进程白名单例外。
 * 用法: node scripts/license-check.mjs --sbom build/sbom.cdx.json [--report]
 */
import { readFileSync } from 'node:fs';

const FORBIDDEN = [
  { re: /\bagpl\b/i, name: 'AGPL' },
  { re: /\bgpl[- ]?\d|gnu general public|\bgplv/i, name: 'GPL' },
  { re: /\bsspl\b/i, name: 'SSPL' },
  { re: /\blgpl\b/i, name: 'LGPL' },
  { re: /commons[ -]?clause|business source|\bbsl\b|elastic[- ]?2/i, name: '商用限制' },
];
// 独立进程例外清单（design §3.10，REQ-20.5）：仅允许这些组件以 LGPL 存在
const PROCESS_ISOLATED_WHITELIST = [/^ffmpeg/i];

function componentLicenses(c) {
  const out = [];
  for (const l of c.licenses || []) {
    if (l.license?.id) out.push(l.license.id);
    else if (l.license?.name) out.push(l.license.name);
    if (l.expression) out.push(l.expression);
  }
  return out;
}

export function checkSbom(sbom) {
  const violations = [];
  for (const c of sbom.components || []) {
    const name = c.name || '';
    const ids = componentLicenses(c);
    if (ids.length === 0) {
      violations.push({ name, reason: '许可证未知（需人工登记核验）' });
      continue;
    }
    const text = ids.join(' ');
    for (const f of FORBIDDEN) {
      if (f.re.test(text)) {
        const exempt = f.name === 'LGPL' && PROCESS_ISOLATED_WHITELIST.some((re) => re.test(name));
        if (!exempt) violations.push({ name, reason: `命中禁止许可 ${f.name}: ${text}` });
      }
    }
  }
  return violations;
}

const isMain = process.argv[1] && process.argv[1].endsWith('license-check.mjs');
if (isMain && !process.argv[1].endsWith('.test.mjs')) {
  const i = process.argv.indexOf('--sbom');
  if (i < 0) {
    console.error('用法: node scripts/license-check.mjs --sbom <cyclonedx.json>');
    process.exit(2);
  }
  const sbom = JSON.parse(readFileSync(process.argv[i + 1], 'utf8'));
  const violations = checkSbom(sbom);
  for (const v of violations) console.error(`VIOLATION ${v.name}: ${v.reason}`);
  console.log(`license-check: ${(sbom.components || []).length} 个组件，${violations.length} 处违规`);
  process.exit(violations.length ? 1 : 0);
}
