import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdir, mkdtemp, readFile, rm, writeFile} from 'node:fs/promises';
import {join} from 'node:path';
import test from 'node:test';
import {fileURLToPath, pathToFileURL} from 'node:url';
import {sourceAssets} from './source-assets.mjs';

const chrome = process.env.AKU_OFFLINE_CHROME;
const workspace = fileURLToPath(new URL('../../../../../../', import.meta.url));

async function exercise(scripts) {
  const location = new URL('https://www.linkedin.com/feed/');
  const window = {location, innerWidth, innerHeight, scrollY: 0, scrollX: 0};
  window.top = window;
  const chrome = {runtime: {onMessage: {addListener() {}}, sendMessage: async () => ({ok: false})}};
  for (const code of scripts) new Function('window', 'location', 'chrome', code)(window, location, chrome);
  const {probeSourceReadiness, captureVisibleSnapshot, expandSourceContent, restoreSourceContent} = window.fixture;
  const main = document.querySelector('main');
  const adapter = globalThis.AkuSourceAdapters.get('linkedin');
  const body = text => '<div data-testid="expandable-text-box">' + text + '</div>';
  const card = (id, author, html, style = '') => '<article data-view-name="feed-full-update" style="' + style + '"' +
    (id ? ' data-urn="urn:li:activity:' + id + '"' : '') + '><div class="update-components-actor__name">' +
    author + '</div>' + html + '</article>';
  const text = 'The same long authored post appears on both cards in this test.';
  const comment = '<section role="comment">' + body(text) + '</section>';
  const capture = async html => {
    main.innerHTML = html;
    const readiness = probeSourceReadiness('linkedin');
    const snapshot = await captureVisibleSnapshot('linkedin', {maxBlocksPerSnapshot: 8, maxBlockCharacters: 4000,
      qualityRetryBudget: 0, qualityRetrySettleMs: 1}, window, Date.now() + 3000, 'quiet', null);
    const headless = await globalThis.AkuWorkerExtractor.collect();
    return {state: readiness.state, visible: snapshot.visibleContainerCount,
      rejected: snapshot.candidateDiagnostics?.rejectedReasons, headless: headless.posts.map(p => p.text),
      blocks: snapshot.blocks.map(b => ({text: b.text, author: b.author, key: b.captureQuality.candidateKey,
        media: b.media.length, identity: b.captureQuality.identitySource}))};
  };
  const a = '1234567890123456789', b = '2234567890123456789';
  const link = '<a href="/feed/update/urn:li:activity:' + b + '/">time</a>';
  const result = {};
  const queries = new Map();
  const query = document.querySelectorAll;
  document.querySelectorAll = function(selector) {
    queries.set(selector, (queries.get(selector) || 0) + 1);
    return query.call(this, selector);
  };
  try {
    const discovery = adapter.discoverCandidates({compactText: String, uniqueElements: nodes => [...new Set(nodes)]});
    result.discovery = Object.keys(discovery.selectorCounts).map(selector => queries.get(selector));
  } finally {
    delete document.querySelectorAll;
  }
  result.conflict = await capture(card(a, 'Alice', body(text) + link));
  result.unverified = await capture(card(a, 'Alice', body(text) + '<a href="/feed/"></a>'.repeat(101)));
  result.profile = await capture(card(a, text, '<button>Like</button>'));
  result.comments = await capture(card(a, 'Alice', comment));
  result.words = await capture(card(a, 'Alice', comment + body('Do less')));
  result.control = await capture(card(a, 'Alice', body('Do less <button data-testid="expandable-text-button">See less</button>')));
  result.authors = await capture(card('', 'Alice', body(text)) + card('', 'Bob', body(text)));
  result.ids = await capture(card(a, 'Alice', body(text)) + card(a, 'Alice', body(text)) + card(b, 'Alice', body(text)));
  const image = '<div class="update-components-image"><img width="400" height="200" src="https://media.licdn.com/dms/image/demo"></div>';
  result.media = await capture(card(a, 'Alice', image));
  result.commentMedia = await capture(card(a, 'Alice', '<section role="comment">' + image + '</section>'));
  result.mixed = await capture(card(a, 'Alice', body(text) + '<section role="comment">' + image + '</section>'));
  result.contents = await capture(card(a, 'Alice', body(text), 'display:contents'));
  result.transparent = await capture('<div style="opacity:0">' + card(a, 'Alice', body(text)) + '</div>');
  result.hidden = await capture('<div hidden>' + card(a, 'Alice', body(text)) + '</div>');
  result.commentOnly = await capture(card(a, '', comment, 'display:contents'));
  result.nested = await capture(card(a, '', card(b, 'Bob', body(text)), 'display:contents'));
  main.innerHTML = card('', 'Alice', body(text));
  const detached = main.firstElementChild;
  result.missing = adapter.resolvePostIdentity(detached).status;
  detached.remove();
  result.detached = adapter.resolvePostIdentity(detached).status;
  for (const change of ['same', 'swap', 'lost']) {
    main.innerHTML = card(a, 'Alice', body('Short <button data-testid="expandable-text-button">See more</button>'));
    const root = main.firstElementChild, button = root.querySelector('button');
    let clicks = 0;
    button.onclick = () => {
      clicks++;
      button.previousSibling.nodeValue = clicks === 1 ? text : 'Short ';
      button.textContent = clicks === 1 ? 'See less' : 'See more';
    };
    const expansion = await expandSourceContent(root, 'linkedin', Date.now() + 2000);
    if (change === 'swap') root.dataset.urn = 'urn:li:activity:' + b;
    if (change === 'lost') root.removeAttribute('data-urn');
    await restoreSourceContent(expansion);
    result[change] = {clicks, state: expansion.state};
  }
  return result;
}

test('LinkedIn card ownership in Windowed and Headless capture', {skip: !chrome && 'Set AKU_OFFLINE_CHROME'}, async t => {
  const bridge = join(workspace, 'AkuBridge');
  const scripts = (await sourceAssets(bridge, 'linkedin')).filter(a => a.execute).map(a => a.content);
  scripts.push(await readFile(join(bridge, 'media-acquisition-engine.js'), 'utf8'));
  const source = await readFile(join(bridge, 'content-script.js'), 'utf8');
  scripts.push(source.replace(/\}\)\(\);\s*$/, 'window.fixture={probeSourceReadiness,captureVisibleSnapshot,expandSourceContent,restoreSourceContent};})();'));
  const dir = join(workspace, 'AkuSidecar', 'build', 'linkedin-card-ownership');
  await mkdir(dir, {recursive: true});
  const scratch = await mkdtemp(join(dir, 'dom-'));
  const profile = join(scratch, 'profile');
  const temp = join(scratch, 'temp');
  await mkdir(temp);
  t.after(async () => {
    for (const path of [profile, temp]) {
      await rm(path, {recursive: true, force: true, maxRetries: 3});
    }
  });
  const file = join(scratch, 'offline.html');
  const script = '(' + exercise.toString() + ')(' + JSON.stringify(scripts) +
    ').catch(e=>({error:e.stack})).then(r=>document.querySelector("pre").textContent=JSON.stringify(r))';
  await writeFile(file, '<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; script-src \'unsafe-inline\' \'unsafe-eval\'; style-src \'unsafe-inline\'">' +
    '<base href="https://www.linkedin.com/feed/"><main></main><pre></pre><script>' + script.replaceAll('</script', '<\\/script') + '</script>');
  const run = spawnSync(chrome, ['--headless','--dump-dom','--virtual-time-budget=20000','--disable-background-networking',
    '--disable-component-update','--no-first-run','--no-default-browser-check','--host-resolver-rules=MAP * ~NOTFOUND',
    '--window-size=1200,1000','--user-data-dir=' + profile,pathToFileURL(file).href],
    {encoding:'utf8',timeout:30000,maxBuffer:8*1024*1024,windowsHide:true,env:{...process.env,TEMP:temp,TMP:temp}});
  assert.equal(run.status, 0, String(run.error ?? run.stderr).slice(-900));
  const encoded = run.stdout.match(/<pre>([\s\S]*?)<\/pre>/)?.[1];
  assert.ok(encoded, 'Missing fixture result');
  const r = JSON.parse(encoded.replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&amp;','&'));
  assert.ok(!r.error, r.error);
  await writeFile(join(scratch, 'results.json'), JSON.stringify(r, null, 2));
  await t.test('discovery reads each of the seven selectors once', () => {
    assert.deepEqual(r.discovery, Array(7).fill(1));
  });
  await t.test('conflicting and unverified claims reject text fallback', () => {
    assert.equal(r.conflict.blocks.length, 0);
    assert.equal(r.conflict.rejected.ambiguous_identity, 1);
    assert.equal(r.unverified.rejected.identity_unverified, 1);
    assert.deepEqual(r.unverified.blocks, []);
    assert.deepEqual(r.unverified.headless, []);
    assert.equal(r.missing, 'missing');
    assert.equal(r.detached, 'unverified');
  });
  for (const name of ['profile','comments','commentMedia','conflict','transparent','hidden','commentOnly','nested']) {
    await t.test(name + ' cannot supply a post', () => {
      assert.deepEqual(r[name].blocks, []);
      assert.deepEqual(r[name].headless, []);
    });
  }
  for (const name of ['words','control']) await t.test(name + ' preserves authored words', () => {
    assert.deepEqual(r[name].blocks.map(b => b.text), ['Do less']);
    assert.deepEqual(r[name].headless, ['Do less']);
  });
  for (const name of ['authors','ids']) await t.test(name + ' preserve distinct posts', () => {
    assert.equal(r[name].blocks.length, 2);
    assert.equal(new Set(r[name].blocks.map(b => b.key)).size, 2);
  });
  await t.test('stable text keys retain the two authors', () => {
    assert.deepEqual(r.authors.blocks.map(b => b.author), ['Alice', 'Bob']);
    assert.deepEqual(r.authors.blocks.map(b => b.identity), ['stable_text', 'stable_text']);
  });
  await t.test('only authored media counts, with or without a caption', () => {
    assert.equal(r.mixed.blocks[0].media, 0);
    assert.equal(r.media.blocks[0].text, '');
    assert.equal(r.media.blocks[0].media, 1);
  });
  await t.test('visible descendants of a boxless card', () => {
    assert.equal(r.contents.state, 'feed_ready');
    assert.equal(r.contents.visible, 1);
    assert.equal(r.contents.blocks.length, 1);
    assert.equal(r.contents.headless.length, 1);
  });
  for (const name of ['transparent','hidden','commentOnly','nested']) await t.test(name + ' is not ready', () => {
    assert.notEqual(r[name].state, 'feed_ready');
    assert.equal(r[name].visible, 0);
  });
  await t.test('only the same card is restored', () => {
    assert.deepEqual(r.same, {clicks: 2, state: 'expanded_restored'});
    for (const name of ['swap','lost']) assert.deepEqual(r[name], {clicks: 1, state: 'expanded_restore_failed'});
  });
});
