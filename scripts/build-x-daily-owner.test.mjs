import {spawnSync} from 'node:child_process';
import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,readFile,rm} from 'node:fs/promises';
import {resolve,join,dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createHash} from 'node:crypto';
import {buildNativeDailyOwnerPackage,buildMainBrowserTransportPackage} from './build-x-native-owner.mjs';
const project=resolve(dirname(fileURLToPath(import.meta.url)),'..');
test('daily owner package seals the distinct process/batch entry without execution',async t=>{
  const parent=join(project,'build');await mkdir(parent,{recursive:true});
  const root=await mkdtemp(join(parent,'test-daily-owner-'));
  t.after(async()=>{if(dirname(root)!==parent)throw new Error('invalid cleanup boundary');await rm(root,{recursive:true,force:true});});
  const result=await buildNativeDailyOwnerPackage(root);
  const manifest=JSON.parse(await readFile(result.manifest,'utf8')),bytes=await readFile(result.driver);
  assert.equal(manifest.dailyLifecycle,true);
  assert.equal(manifest.entry,'internal/collection/workerassets/native-pilot/daily-owner.mjs');
  assert.equal(createHash('sha256').update(bytes).digest('hex'),result.sha256);
  assert.match(bytes.toString(),/module\.runDailyOwner\(\)/u);
  assert(manifest.modules.some(row=>row.path.endsWith('/daily-owner-protocol.mjs')));
  assert(manifest.modules.some(row=>row.path.endsWith('/source-retry-policy.mjs')));
  assert(manifest.modules.some(row=>row.path.endsWith('/native-source-kernel.mjs')));
  assert(manifest.captureAssets.length>0);
});

test('main transport seals per-source assets without replacing the existing X bundle',async t=>{
  const parent=join(project,'build');await mkdir(parent,{recursive:true});
  const root=await mkdtemp(join(parent,'test-source-owner-package-'));
  t.after(async()=>{assert.equal(dirname(root),parent);await rm(root,{recursive:true,force:true});});
  const result=await buildMainBrowserTransportPackage(root);
  const manifest=JSON.parse(await readFile(result.manifest,'utf8'));
  assert.equal(manifest.mainLifecycle,true);
  assert.deepEqual(Object.keys(manifest.sourceCaptureAssets),['x','instagram']);
  for(const source of ['x','instagram'])assert(manifest.sourceCaptureAssets[source].some(row=>row.path===`AkuBridge/adapters/${source}-adapter.js`));
  assert.equal(new Set(manifest.captureAssets.map(row=>row.path)).size,manifest.captureAssets.length);
  for(const name of ['instagram-native-provider.mjs','instagram-native-session.mjs','native-source-kernel.mjs','source-owner-registry.mjs','source-retry-policy.mjs','instagram-bootstrap-budget.mjs',
    'instagram-bootstrap-corroboration.mjs','instagram-bootstrap-corroboration-policy.mjs','instagram-bootstrap-body-stream.mjs','instagram-document-watch.mjs',
    'instagram-bootstrap-corroboration-expression.mjs','main-bootstrap-corroboration-scope.mjs','main-transport-lifecycle.mjs','chrome-command-queue.mjs'])
    assert(manifest.modules.some(row=>row.path.endsWith('/'+name)));
  assert.equal(createHash('sha256').update(await readFile(result.driver)).digest('hex'),result.sha256);
});

test('Daily transports build with no read access to the legacy collector', async t => {
  const parent = join(project, 'build');
  await mkdir(parent, {recursive:true});
  const output = await mkdtemp(join(parent, 'daily-isolated-'));
  t.after(async () => {
    assert.equal(dirname(output), parent);
    await rm(output, {recursive:true, force:true});
  });
  const roots = [
    join(project, 'scripts'), join(project, 'internal/collection/workerassets'),
    join(project, 'internal/engine/x-manual-timing-policy.json'), resolve(project, '../AkuBridge'), output,
  ];
  const child = spawnSync(process.execPath, [
    '--permission', ...roots.map(dir => '--allow-fs-read=' + dir), '--allow-fs-write=' + output,
    join(project, 'scripts/stage-dev-x-assets.mjs'), output,
  ], {encoding:'utf8', windowsHide:true, timeout:30000});
  assert.ifError(child.error);
  assert.equal(child.status, 0, child.stderr);
  for (const name of ['x-daily-owner', 'main-browser-transport']) {
    const owner = JSON.parse(await readFile(join(output, name, 'manifest.json'), 'utf8'));
    assert.ok(owner.modules.every(m => !m.path.startsWith('internal/collection/headless/')));
    assert.ok(owner.captureAssets.every(a => !['worker/worker.mjs', 'worker/chrome.mjs',
      'worker/windowed-identity.mjs', 'worker/source-concurrent-adapter.mjs'].includes(a.path)));
    assert.ok(owner.captureAssets.some(a => a.path === 'worker/capture.mjs'));
    if (name === 'main-browser-transport') {
      assert.ok(owner.modules.some(m => m.path === 'internal/collection/workerassets/owned/chrome.mjs'));
    }
  }
});
