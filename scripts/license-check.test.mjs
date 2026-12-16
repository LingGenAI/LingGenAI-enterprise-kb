import { test } from 'node:test';
import assert from 'node:assert/strict';
import { checkSbom } from './license-check.mjs';

const c = (name, id) => ({ name, licenses: id ? [{ license: { id } }] : [] });

test('MIT/Apache/BSD 放行', () => {
  const sbom = { components: [c('vue', 'MIT'), c('ollama', 'MIT'), c('rapidocr', 'Apache-2.0')] };
  assert.deepEqual(checkSbom(sbom), []);
});

test('AGPL/GPL/SSPL 阻断', () => {
  const sbom = { components: [c('pandawiki', 'AGPL-3.0'), c('maxkb', 'GPL-3.0'), c('es', 'SSPL-1.0')] };
  assert.equal(checkSbom(sbom).length, 3);
});

test('未知许可需人工核验', () => {
  const sbom = { components: [c('mystery-lib', null)] };
  assert.equal(checkSbom(sbom).length, 1);
  assert.match(checkSbom(sbom)[0].reason, /未知/);
});

test('ffmpeg LGPL 独立进程白名单例外', () => {
  const sbom = { components: [c('ffmpeg', 'LGPL-2.1-or-later')] };
  assert.deepEqual(checkSbom(sbom), []);
});

test('其他 LGPL 组件仍阻断', () => {
  const sbom = { components: [c('some-qt-lib', 'LGPL-3.0')] };
  assert.equal(checkSbom(sbom).length, 1);
});
