#!/usr/bin/env node
/**
 * rebrand.mjs — UI 文案品牌替换（T-BRAND-02，REQ-23.1）
 * 仅作用用户可见文案层（i18n/index.html/manifest/页面模板），不改上游内部包名与接口标识。
 * 用法:
 *   node scripts/rebrand.mjs --target upstream/frontend/src            # dry-run 差异报告
 *   node scripts/rebrand.mjs --target upstream/frontend/src --write    # 执行替换
 * 白名单：about/license/third_party 等合规致谢文件不替换。
 */
import { readdirSync, readFileSync, writeFileSync, statSync, existsSync } from 'node:fs';
import { join, relative, extname } from 'node:path';

const REPLACEMENTS = [
  // weknora:// 是后端 durable URI 协议标识，不随品牌改名
  { from: /\bWeKnora\b(?!:\/\/)/g, to: 'LingGenAI' },
  { from: /\bWEKNORA\b/g, to: 'LINGGENAI' },
  // 派生命名（前端自洽重命名：函数/接口/i18n key 等，字符串值不受影响）
  { from: /WeKnora(?=[A-Z_])/g, to: 'LingGenAI' },
  // 保留：WEKNORA_ 环境变量、BUILTIN_WEKNORA_ASSISTANT_ID 等后端契约标识（豁免清单处理）
];
const TEXT_EXTS = new Set(['.vue', '.ts', '.html', '.json', '.js', '.mjs', '.tsx']);
const SKIP_DIRS = new Set(['node_modules', 'dist', '.git']);
// 白名单：合规致谢文件 + 图像资产（svg/img 由品牌资产管线统一重制）
const WHITELIST = [/about|license|licence|third[_-]?party|notice|assets|img/i];

function argValue(flag, fallback) {
  const i = process.argv.indexOf(flag);
  return i >= 0 ? process.argv[i + 1] : fallback;
}
const target = argValue('--target', 'upstream/frontend/src');
const write = process.argv.includes('--write');

if (!existsSync(target)) {
  console.error(`目标不存在: ${target}`);
  process.exit(2);
}

const report = [];
function processFile(p, rel) {
  if (WHITELIST.some((re) => re.test(rel))) return;
  if (!TEXT_EXTS.has(extname(p))) return;
  const original = readFileSync(p, 'utf8');
  let updated = original;
  for (const r of REPLACEMENTS) updated = updated.replace(r.from, r.to);
  if (updated !== original) {
    const count = REPLACEMENTS.reduce((sum, r) => sum + ((original.match(r.from) || []).length), 0);
    report.push({ file: rel, count });
    if (write) writeFileSync(p, updated);
  }
}

function walk(dir) {
  for (const entry of readdirSync(dir)) {
    if (SKIP_DIRS.has(entry)) continue;
    const p = join(dir, entry);
    const rel = relative(target, p);
    const st = statSync(p);
    if (st.isDirectory()) {
      walk(p);
      continue;
    }
    processFile(p, rel);
  }
}
if (statSync(target).isDirectory()) walk(target);
else processFile(target, target.split('/').pop());

if (report.length === 0) {
  console.log('rebrand: 无命中，无需替换');
} else {
  for (const r of report) console.log(`${r.file}: ${r.count} 处`);
  console.log(`rebrand(${write ? 'write' : 'dry-run'}): ${report.length} 个文件，${report.reduce((s, r) => s + r.count, 0)} 处替换`);
}
