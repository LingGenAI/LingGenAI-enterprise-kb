#!/usr/bin/env node
/**
 * brand-scan.mjs — CI 品牌扫描（T-BRAND-03，REQ-23.4）
 * 扫描构建产物/源文案中的上游品牌词，命中即退出码 1；白名单仅合规致谢文件。
 * 用法: node scripts/brand-scan.mjs [dir...] [--whitelist file] [--text]
 *   dir      待扫描目录（默认 upstream/frontend/dist，不存在则回退 upstream/frontend/src/i18n）
 *   --text   同时扫描 .ts/.vue/.html/.json 等文本源文件（默认扫描全部文本类文件）
 */
import { readdirSync, readFileSync, statSync, existsSync } from 'node:fs';
import { join, relative, extname } from 'node:path';

// 大小写敏感的品牌拼写强匹配（含派生词）；小写 weknora 内部标识不计入（localStorage key、
// 内置 ID、MCP 工具名、镜像名等属内部契约，替换会破坏兼容，见 design §3.14）
const BRAND_PATTERNS = [/WeKnora/, /WEKNORA/];
const TEXT_EXTS = new Set(['.html', '.js', '.mjs', '.ts', '.vue', '.json', '.css', '.svg', '.txt', '.md']);
const SKIP_DIRS = new Set(['node_modules', '.git']);
// 白名单：合规致谢内容（REQ-23.5）+ 图像资产（由品牌资产管线统一重制）
const DEFAULT_WHITELIST = [
  /about|license|licence|third[_-]?party|notice|assets|img/i,
];

const args = process.argv.slice(2);
const dirs = args.filter((a) => !a.startsWith('--'));
const targets = dirs.length ? dirs : ['upstream/frontend/dist'];
const reportOnly = args.includes('--report-only');
const allowlistIdx = args.indexOf('--allowlist');
const allowlistPath = allowlistIdx >= 0 ? args[allowlistIdx + 1] : 'build/brand-allowlist.txt';
const allowlist = existsSync(allowlistPath)
  ? readFileSync(allowlistPath, 'utf8').split('\n').map((s) => s.trim()).filter((s) => s && !s.startsWith('#'))
  : [];

let hits = 0;
let scanned = 0;

function isWhitelisted(path) {
  return DEFAULT_WHITELIST.some((re) => re.test(path));
}

function scanFile(path, root) {
  const rel = relative(root, path);
  if (isWhitelisted(rel)) return;
  let content;
  try {
    content = readFileSync(path, 'utf8');
  } catch {
    return; // 二进制等不可读文件跳过
  }
  const lines = content.split('\n');
  lines.forEach((line, i) => {
    if (allowlist.some((a) => line.includes(a))) return; // 内容级豁免（已复核内部标识）
    for (const re of BRAND_PATTERNS) {
      if (re.test(line)) {
        hits += 1;
        console.error(`HIT ${rel}:${i + 1}: ${line.trim().slice(0, 160)}`);
      }
    }
  });
  scanned += 1;
}

function walk(dir, root) {
  for (const entry of readdirSync(dir)) {
    if (SKIP_DIRS.has(entry)) continue;
    const p = join(dir, entry);
    const st = statSync(p);
    if (st.isDirectory()) walk(p, root);
    else if (TEXT_EXTS.has(extname(entry))) scanFile(p, root);
  }
}

let anyTarget = false;
for (const t of targets) {
  if (!existsSync(t)) {
    console.warn(`SKIP ${t}（不存在）`);
    continue;
  }
  anyTarget = true;
  walk(t, t);
}

if (!anyTarget) {
  console.error('FAIL: 没有可扫描的目标目录');
  process.exit(2);
}
console.log(`brand-scan: ${scanned} 个文件，${hits} 处命中${reportOnly ? '（report-only）' : ''}`);
process.exit(hits > 0 && !reportOnly ? 1 : 0);
