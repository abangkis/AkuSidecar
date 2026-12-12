import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createServer } from 'node:http';
import { resolve } from 'node:path';
import { launchChrome, workspace } from './chrome.mjs';
import { capture, collect, inject, loadScripts, parseOptions } from './capture.mjs';
import { summarizeCapture } from './result-contract.mjs';
import { sourceAssets } from '../../internal/collection/workerassets/shared/test/source-assets.mjs';
import { READER_HOME_SURFACE_EXPRESSION } from '../../internal/collection/workerassets/native-pilot/daily-reader-home-probe.mjs';
import { READER_HOME_SAMPLE_EXPRESSION } from '../../internal/collection/workerassets/native-pilot/shared/x-native-observation-policy.mjs';

const fixture = await readFile(new URL('fixtures/home-list.html', import.meta.url));
const server = createServer((req, res) => {
  if (req.url === '/denied') {
    res.writeHead(403);
    res.end();
    return;
  }
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end(fixture);
});
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
let browser;
try {
  const origin = 'http://127.0.0.1:' + server.address().port;
  const denied = summarizeCapture(await capture({ ...parseOptions([]), url: origin + '/denied' }));
  assert.deepEqual(denied.navigation, { state: 'denied', httpStatus: 403 });
  assert.equal(denied.extraction, 'not_started');
  assert.equal(denied.authenticatedUiObserved, null);
  assert.equal(denied.sampleCount, 0);
  assert.equal(denied.shutdownError, undefined);
  browser = await launchChrome();
  await browser.send('Network.setBlockedURLs', { urls: ['https://*'] });
  const localURL = origin + '/home';
  const assets = await sourceAssets(resolve(workspace, 'AkuBridge'), 'x');
  for (const [name, scripts] of [['standalone', await loadScripts('x')], ['worker', assets.filter(asset => asset.execute)]]) {
    await browser.send('Page.navigate', { url: localURL });
    await browser.evaluate("document.readyState === 'complete' || new Promise(r => addEventListener('load', r, {once:true}))");
    // Only the reader's URL argument is synthetic. All DOM and visibility checks use Chrome.
    const readHome = expression => browser.evaluate(`(location => ${expression})(new URL(document.baseURI + 'home'))`);
    assert.equal(await readHome(READER_HOME_SURFACE_EXPRESSION), 'timeline_post');
    assert.equal(await readHome(READER_HOME_SAMPLE_EXPRESSION), 'both');
    await inject(browser, scripts);
    const result = await collect(browser);
    assert.equal(result.discoveryStrategy, 'home_list_permalink');
    assert.deepEqual(result.posts.map(post => [post.id, post.author, post.text]), [
      ['101', 'Alice', 'First post. Related post'], ['202', 'Bob', 'Second post.'],
      ['30303', 'Carol', "Carol's own words."],
    ]);
    assert.equal(result.rejectionReasons.ambiguous_identity, 1);
    assert.equal(result.posts[0].quotedPost?.permalink, 'https://x.com/quoted/status/909');
    assert.equal(result.posts[0].quotedPost.text, 'Quoted body');
    const citationOnly = result.posts[1];
    assert.equal(citationOnly.quotedPost.text, 'Quoted reference: source');
    assert.equal(citationOnly.quotedPost.permalink, null);
    assert.equal(citationOnly.quotedPost.identityStatus, 'unknown');
    assert.equal(citationOnly.parentPermalink, null);
    const wrapped = result.posts[2];
    assert.equal(wrapped.permalink, 'https://x.com/carol/status/30303');
    assert.equal(wrapped.quotedPost?.permalink, 'https://x.com/dan/status/40404');
    assert.equal(wrapped.quotedPost.author, 'Dan');
    assert.equal(wrapped.quotedPost.text, "Dan's quoted words.");
    if (name === 'worker') {
      assert.equal(result.posts[0].presentation.primaryIdentity.source, 'home_list_anchor');
      assert.equal(result.sourceReadiness, 'feed_ready');
    }
    console.log(name + ' passed: three primary posts, wrapped article and quote attributed separately, ambiguous row rejected');
  }
} finally {
  try { await browser?.close(); } finally { await new Promise(resolve => server.close(resolve)); }
}
