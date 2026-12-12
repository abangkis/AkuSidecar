import test from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {cp, mkdir, mkdtemp, rm} from 'node:fs/promises';
import {basename, join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createBorrowedChrome, createBorrowedRPC} from '../borrowed.mjs';
import {PassThrough} from 'node:stream';
import {runWorkerProtocol, validateBorrowedInit} from '../worker-runtime.mjs';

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
  const excluded = new Set(['test']);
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
  assert.deepEqual(Object.keys(initialized.result).sort(), ['chromeVersion', 'workerDriver']);
  assert.deepEqual(stopped, {id: 3, ok: true, result: {stopped: true}});
  assert.throws(() => validateBorrowedInit({backend: 'browser_quiet_hidden', bridgePath, chrome: 'C:/chrome.exe', chromeVersion}));
});

for (const finish of ['shutdown', 'disconnect']) {
  test('Quiet detaches local proxies without closing host Chrome on ' + finish, {timeout: 5000}, async () => {
    const input = new PassThrough();
    const output = new PassThrough();
    const assets = [];
    let page;
    let transcript = '';
    output.on('data', chunk => { transcript += chunk; });
    const running = runWorkerProtocol({
      input, output, errorOutput: new PassThrough(),
      sourceAssetsImpl: async (_, source) => { assets.push(source); return []; },
      captureImpl: async browser => {
        page = await browser.forSource('x');
        return {backend: browser.backend};
      },
    });
    const init = {type: 'init', backend: 'browser_quiet_hidden', bridgePath: process.cwd(), chromeVersion: {product: 'Host'}};
    const requests = [
      {...init, id: 1, backend: 'headless_worker'},
      {...init, id: 2, profile: 'private'},
      {...init, id: 3, chromeVersion: null},
      {...init, id: 4},
      {...init, id: 5},
      {id: 6, type: 'setIdleHold', held: true},
      {id: 7, type: 'capture', source: 'x', payload: {}, includeBrowserLifecycle: true},
    ];
    if (finish === 'shutdown') requests.push({id: 8, type: 'shutdown'});
    input.end(requests.map(row => JSON.stringify(row)).join('\n') + '\n');
    await running;
    const replies = transcript.trim().split('\n').map(line => JSON.parse(line));
    assert.equal(replies.length, requests.length);
    assert.deepEqual(replies.map(row => row.error?.code).slice(0, 6), [
      'invalid_init', 'invalid_init', 'invalid_init', undefined, 'already_initialized', 'invalid_request',
    ]);
    assert.deepEqual(assets, ['x', 'facebook']);
    assert.deepEqual(replies[6], {id: 7, ok: true, result: {backend: 'browser_quiet_hidden'}});
    if (finish === 'shutdown') assert.deepEqual(replies[7], {id: 8, ok: true, result: {stopped: true}});
    await assert.rejects(page.evaluate('1'), /Quiet operation is unavailable/);
  });
}
