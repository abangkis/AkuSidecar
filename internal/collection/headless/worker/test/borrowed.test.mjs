import test from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {cp, mkdir, mkdtemp, rm} from 'node:fs/promises';
import {basename, join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createBorrowedChrome, createBorrowedRPC} from '../borrowed.mjs';
import {validateBorrowedInit} from '../worker-runtime.mjs';

test('borrowed pages expose source-scoped operations without Chrome ownership', async () => {
  const calls = [];
  const browser = createBorrowedChrome(async (...args) => {
    calls.push(args);
    return args[1] === 'Runtime.evaluate' ? {result: {value: 42}} : {};
  }, {product: 'fixture'});
  const page = await browser.forSource('x');
  assert.equal(await page.evaluate('21*2'), 42);
  await page.navigate('https://x.com/home');
  await assert.rejects(page.send('Browser.close'));
  await assert.rejects(browser.forSource('linkedin'));
  assert.deepEqual(calls.map(call => call.slice(0, 2)), [['x', 'Runtime.evaluate'], ['x', 'Page.navigate']]);
  assert.equal('pid' in browser, false);
  await browser.close();
  await assert.rejects(page.evaluate('1'));
  assert.equal(calls.length, 2);
});

test('late borrowed RPC reply cannot resolve a later operation', async () => {
  const sent = [];
  const rpc = createBorrowedRPC(async message => { sent.push(message); });
  await assert.rejects(rpc.send('x', 'Runtime.evaluate', {}, 5), {code: 'capture_timeout'});
  const next = rpc.send('facebook', 'Runtime.evaluate', {}, 1000);
  rpc.receive({type: 'cdp_result', rpcId: sent[0].rpcId, ok: true, result: {stale: true}});
  rpc.receive({type: 'cdp_result', rpcId: sent[1].rpcId, ok: true, result: {fresh: true}});
  assert.deepEqual(await next, {fresh: true});
  rpc.close();
  await assert.rejects(rpc.send('x', 'Runtime.evaluate', {}));
});

test('Quiet entry initializes without the owned Chrome launcher or Headless entry', async t => {
  const build = fileURLToPath(new URL('../../../../../build/', import.meta.url));
  await mkdir(build, {recursive: true});
  const fixture = await mkdtemp(join(build, 'quiet-entry-'));
  t.after(() => rm(fixture, {recursive: true, force: true}));
  const excluded = new Set(['chrome.mjs', 'worker.mjs', 'windowed-identity.mjs', 'native-pilot', 'test']);
  await cp(new URL('../', import.meta.url), fixture, {
    recursive: true,
    filter: path => !excluded.has(basename(path)),
  });

  const bridgePath = process.env.AKU_QUIET_RPC_SMOKE_BRIDGE
    || fileURLToPath(new URL('../../../../../../AkuBridge/', import.meta.url));
  const chromeVersion = {product: 'fixture'};
  const requests = [
    {id: 1, type: 'init', chrome: process.execPath, profile: fixture, bridgePath},
    {id: 2, type: 'init', backend: 'browser_quiet_hidden', bridgePath, chromeVersion},
    {id: 3, type: 'shutdown'},
  ];
  const output = execFileSync(process.execPath, [join(fixture, 'quiet-worker.mjs')], {
    input: requests.map(request => JSON.stringify(request)).join('\n') + '\n',
    encoding: 'utf8', timeout: 10000, stdio: ['pipe', 'pipe', 'pipe'],
  });
  const [refused, initialized, stopped] = output.trim().split('\n').map(line => JSON.parse(line));
  assert.equal(refused.ok, false);
  assert.equal(refused.error.code, 'invalid_init');
  assert.equal(initialized.id, 2);
  assert.equal(initialized.ok, true);
  assert.equal(initialized.result.workerDriver.name, 'aku-quiet-worker');
  assert.equal(initialized.result.workerDriver.protocolVersion, 1);
  assert.deepEqual(initialized.result.chromeVersion, chromeVersion);
  assert.equal('pid' in initialized.result, false);
  assert.deepEqual(stopped, {id: 3, ok: true, result: {stopped: true}});
  assert.throws(() => validateBorrowedInit({backend: 'browser_quiet_hidden', bridgePath, chrome: 'C:/chrome.exe', chromeVersion}));
});
