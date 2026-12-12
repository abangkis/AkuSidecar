import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdir, mkdtemp, readFile, realpath, rm, writeFile } from 'node:fs/promises';
import { basename, dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { registeredScriptsForSources } from '../../AkuBridge/source-access-policy.js';
import { sourceAssets } from '../internal/collection/workerassets/shared/test/source-assets.mjs';
import { projectDOMShadow } from '../internal/collection/workerassets/shared/observation.mjs';

const workspace = fileURLToPath(new URL('../../', import.meta.url));
const bridge = join(workspace, 'AkuBridge');
const chrome = process.argv[2] ?? 'C:/Program Files/Google/Chrome/Application/chrome.exe';
const output = process.argv[3];
const baselinePath = process.argv[4];

function timestamp(handle, id, label = 'Fixture time') {
  return `<a href="https://x.com/${handle}/status/${id}"><time datetime="2026-01-02T03:04:00Z">${label}</time></a>`;
}

function legacy(id, { text = 'Legacy fixture body', extra = '', handle = 'legacy', authorHeader } = {}) {
  const dateLink = authorHeader === undefined ? timestamp(handle, id) : '';
  return `<article data-testid="tweet"><div data-testid="User-Name">${authorHeader ?? handle}</div>${dateLink}` +
    `<div data-testid="tweetText">${text}</div>${extra}</article>`;
}

function wrapped(id, { text = 'Wrapped fixture body', extra = '', handle = 'wrapped', author = handle } = {}) {
  return `<div role="link" data-href="/${handle}/status/${id}"><article class="group/post">` +
    `<div class="x-middot-group"><a href="https://x.com/${handle}">${author}</a></div>` +
    `<div dir="auto" class="whitespace-pre-wrap">${text}</div>${extra}</article></div>`;
}

// Sanitized from the same X post appearing with a 6h/7h legacy header and a wrapped profile label.
const resurfaceId = '1234500000000000011';
const resurfaceHandle = 'fixture_author';
const resurfaceAuthor = 'Fixture Author · T3 2026';
const resurfaceText = 'The same post links a chart comparing usage in a coding tool.';
const resurfaceLegacy = age => legacy(resurfaceId, {
  text: resurfaceText,
  authorHeader: `<a href="/${resurfaceHandle}">${resurfaceAuthor}</a> ` +
    `<a href="/${resurfaceHandle}">@${resurfaceHandle}</a> · ${timestamp(resurfaceHandle, resurfaceId, age)}`,
});

const placeholder = '<div role="link" data-href="/pending/status/1234500000000000009"><article></article></div>';
const wrappedPost = wrapped('1234500000000000002');
const quoteId = '1234500000000000004';
const quote = `<div role="link" data-testid="quoteTweet"><div data-testid="User-Name">quote</div>` +
  `${timestamp('quote', quoteId)}<div data-testid="tweetText">Quoted fixture body</div></div>`;
const wrappedLongId = '1234500000000000010';
const wrappedLongPermalink = `https://x.com/wrapped/status/${wrappedLongId}`;
const wrappedExcerpt = 'A short excerpt ending before the rest of the post.';
const wrappedFullText = `${wrappedExcerpt} ${'The rest of the post is now visible. '.repeat(12).trim()}`;
const showMoreButton = '<button type="button" class="text-brand hover:underline">Show more</button>';
const wrappedLong = wrapped(wrappedLongId, { text: `<span>${wrappedExcerpt}</span> ${showMoreButton}`, extra: showMoreButton });
const authoredShowMore = 'These are the words the author wrote: Show more';
const cases = [
  ['legacy', legacy('1234500000000000001')],
  ['wrapped_without_time', wrappedPost],
  ['mixed_layouts', legacy('1234500000000000001') + wrappedPost + placeholder],
  ['legacy_quote', legacy('1234500000000000003', { extra: quote })],
  ['wrapped_quote', wrapped('1234500000000000003', {
    extra: wrapped(quoteId, { handle: 'quote', text: 'Quoted fixture body' }),
  })],
  ['resurface_legacy_6h', resurfaceLegacy('6h')],
  ['resurface_legacy_7h', resurfaceLegacy('7h')],
  ['resurface_wrapped', wrapped(resurfaceId, { handle: resurfaceHandle, author: resurfaceAuthor, text: resurfaceText })],
  ['media_only', legacy('1234500000000000005', { text: '',
    extra: '<div data-testid="tweetPhoto"><img width="240" height="135" src="https://pbs.twimg.com/media/synthetic.png"></div>',
  })],
  ['placeholder', placeholder],
  ['hydration_before', '<div aria-busy="true">' + placeholder + '</div>'],
  ['hydration_after', wrappedPost],
  ['conflicting_identity', legacy('1234500000000000006', { extra: timestamp('other', '1234500000000000007') })],
  ['wrapper_timestamp_agreement', wrapped('1234500000000000002', { extra: timestamp('wrapped', '1234500000000000002') })],
  ['wrapper_timestamp_conflict', wrapped('1234500000000000002', { extra: timestamp('other', '1234500000000000007') })],
  ['quote_cannot_identify_owner', '<article data-testid="tweet"><div data-testid="User-Name">owner</div>' +
    '<div data-testid="tweetText">Owner body</div>' + quote + '</article>'],
  ['quote_identity_conflict', legacy('1234500000000000003', { extra: wrapped(quoteId, {
    handle: 'quote', text: 'Quoted fixture body', extra: timestamp('other', '1234500000000000007'),
  }) })],
  ['quote_direct_link', legacy('1234500000000000003', { extra: `<div data-testid="quoteTweet">
    <a href="/quote/status/${quoteId}">Quoted post</a><div data-testid="tweetText">Quote body</div></div>` })],
  ['quote_authored_link', legacy('1234500000000000003', { extra: `<div data-testid="quoteTweet">
    <div data-testid="tweetText"><a href="/quote/status/${quoteId}">A link in the quote body</a></div></div>` })],
  ['wrapped_show_more_feed', wrappedLong, { replacement: wrappedFullText }],
  ['wrapped_show_more_detail', wrappedLong, { route: wrappedLongPermalink, replacement: wrappedFullText }],
  ['wrapped_show_more_stalled', wrappedLong, { route: wrappedLongPermalink }],
  ['wrapped_authored_show_more', wrapped(wrappedLongId, { text: `<span>${authoredShowMore}</span>`, extra: showMoreButton }), {}],
  ['wrapped_quote_show_more', wrapped(wrappedLongId, {
    extra: wrapped(quoteId, { handle: 'quote', text: `<span>${wrappedExcerpt}</span> ${showMoreButton}` }),
  }), {}],
  ['empty', '<p>No posts to display</p>'],
  ['login_required', '<input name="password" aria-label="Fixture password">'],
  ['challenge_required', '<section id="challenge-running">Fixture challenge</section>'],
];

const capturedTimestampCases = JSON.parse(await readFile(join(bridge, 'test/fixtures/x-wrapped-timestamp-cases.json'), 'utf8'));
const escapeHTML = value => String(value).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('"', '&quot;');
const timestampFixture = (block, header = '', extra = '') => {
  const route = new URL(block.permalink).pathname;
  const handle = route.split('/')[1];
  return `<div role="link" data-href="${route}"><article class="group/post">` +
    `<div class="x-middot-group"><a href="https://x.com/${handle}">${escapeHTML(block.author)}</a>${header}</div>` +
    `<div dir="auto" class="whitespace-pre-wrap">${escapeHTML(block.text)}</div>${extra}</article></div>`;
};
const selected = capturedTimestampCases.cases.map(value => value.occurrences[0]);
const ownerBlock = selected[0].block;
const quotedBlock = selected[1].block;
const nativeTime = '<time datetime="2026-11-12T08:59:21.397Z">1h</time>';
const timeSpec = { timestamp: true, capturedAt: selected[0].capturedAt,
  provenance: 'Reconstructed DOM; relative header and contrasting quote times are synthetic. Original normalized evidence retained separately.' };
const quoteWith = header => timestampFixture(quotedBlock.quotedPost, header);
const absoluteURL = ownerBlock.permalink;
const absoluteAnchor = (text, url = absoluteURL) => `<a href="${url}">${text}</a>`;
const absoluteSpec = { ...timeSpec, route: absoluteURL, capturedAt: '2026-11-15T12:54:28.005Z' };
const absoluteBody = (text, extra = '', header = '') => timestampFixture(ownerBlock, header, absoluteAnchor(text) + extra);
const detailBody = text => absoluteBody(text).replace(/^<div role="link" data-href="[^"]+">/, '<div data-navigation-stop>');
cases.push(
  ['timestamp_token_gremlin_reconstructed_1h', timestampFixture(ownerBlock, '<span>1h</span>'), timeSpec],
  ['timestamp_chinese_author_reconstructed_1h', timestampFixture(quotedBlock, '<span>1h</span>', quoteWith('<span>3h</span>')), { ...timeSpec, capturedAt: selected[1].capturedAt }],
  ['timestamp_quote_only_relative', timestampFixture(quotedBlock, '', quoteWith('<span>3h</span>')), timeSpec],
  ['timestamp_quote_only_native', timestampFixture(quotedBlock, '<time datetime="invalid"></time>', quoteWith(nativeTime)), timeSpec],
  ['timestamp_wrapped_native_no_anchor', timestampFixture(ownerBlock, nativeTime + '<span>3h</span>'), timeSpec],
  ['timestamp_legacy_native_precedence', legacy('1234500000000000001', { authorHeader: '<a href="/legacy">Legacy</a><span>1h</span>' })
    .replace('</article>', timestamp('legacy', '1234500000000000001') + '</article>'), timeSpec],
  ['timestamp_conflicting_relative', timestampFixture(ownerBlock, '<span>1h</span><span>2h</span>', quoteWith(nativeTime)), timeSpec],
  ['timestamp_conflicting_native', timestampFixture(ownerBlock, nativeTime + '<time datetime="2026-11-12T07:00:00Z"></time>', quoteWith('<span>1h</span>')), timeSpec],
  ['timestamp_unsupported_localized', timestampFixture(ownerBlock, '<span>1小时前</span>', quoteWith('<span>1h</span>')), timeSpec],
  ['timestamp_authored_body_not_time', timestampFixture({ ...ownerBlock, text: '1h' }, '', '<span>1h</span>'), timeSpec],
  ['timestamp_neighbor_not_time', timestampFixture(ownerBlock) + timestampFixture({ ...ownerBlock, permalink: 'https://x.com/other/status/1234500000000000099' }, '<span>1h</span>'), timeSpec],
  ['timestamp_profile_name_not_time', timestampFixture({ ...ownerBlock, author: '1h' }), timeSpec],
  ['timestamp_missing_original', timestampFixture(ownerBlock), timeSpec],
  ['timestamp_quote_identity_conflict', timestampFixture(ownerBlock, '<span>1h</span>',
    timestampFixture({ ...quotedBlock.quotedPost, permalink: ownerBlock.permalink }, nativeTime)), timeSpec],
);
cases.push(
  ['absolute_detail_date_identity', detailBody('9:30 PM · Nov 14, 2026 GMT+07:00'), absoluteSpec],
  ['absolute_detail_no_zone', detailBody('9:30 PM · Nov 14, 2026'), absoluteSpec],
  ['absolute_explicit_offset', absoluteBody('9:30 PM · Nov 14, 2026 GMT+07:00', quoteWith('<span>3h</span>')), absoluteSpec],
  ['absolute_utc', absoluteBody('9:30 PM · Nov 14, 2026 UTC'), absoluteSpec],
  ['absolute_numeric_offset', absoluteBody('9:30 PM · Nov 14, 2026 -03:30'), absoluteSpec],
  ['absolute_seconds', absoluteBody('12:00:01 AM · Nov 14, 2026 Z'), absoluteSpec],
  ['absolute_no_zone', absoluteBody('9:30 PM · Nov 14, 2026', quoteWith('<span>3h</span>')), absoluteSpec],
  ['absolute_abbreviation', absoluteBody('9:30 PM · Nov 14, 2026 EST'), absoluteSpec],
  ['absolute_invalid_date', absoluteBody('9:30 PM · Feb 30, 2026 UTC'), absoluteSpec],
  ['absolute_invalid_clock', absoluteBody('13:30 PM · Nov 14, 2026 UTC'), absoluteSpec],
  ['absolute_invalid_offset', absoluteBody('9:30 PM · Nov 14, 2026 +14:01'), absoluteSpec],
  ['absolute_unknown_offset', absoluteBody('9:30 PM · Nov 14, 2026 -00:00'), absoluteSpec],
  ['absolute_conflicting', absoluteBody('9:30 PM · Nov 14, 2026 UTC', absoluteAnchor('10:30 PM · Nov 14, 2026 UTC')), absoluteSpec],
  ['absolute_quote_only', timestampFixture(quotedBlock, '', timestampFixture(quotedBlock.quotedPost, '', absoluteAnchor('9:30 PM · Nov 14, 2026 UTC', quotedBlock.quotedPost.permalink))), { ...absoluteSpec, route: quotedBlock.permalink }],
  ['absolute_body_not_time', timestampFixture({ ...ownerBlock, text: '' }).replace('<div dir="auto" class="whitespace-pre-wrap"></div>', `<div dir="auto" class="whitespace-pre-wrap">${absoluteAnchor('9:30 PM · Nov 14, 2026 UTC')}</div>`), absoluteSpec],
  ['absolute_wrong_route', absoluteBody('9:30 PM · Nov 14, 2026 UTC'), { ...absoluteSpec, route: 'https://x.com/other/status/1234500000000000099' }],
  ['absolute_feed_not_time', absoluteBody('9:30 PM · Nov 14, 2026 UTC'), timeSpec],
  ['absolute_media_link_not_time', timestampFixture(ownerBlock, '', absoluteAnchor('9:30 PM · Nov 14, 2026 UTC', absoluteURL + '/photo/1')), absoluteSpec],
  ['absolute_wrong_owner', timestampFixture(ownerBlock, '', absoluteAnchor('9:30 PM · Nov 14, 2026 UTC', 'https://x.com/other/status/1234500000000000099')), absoluteSpec],
  ['absolute_nested_article', timestampFixture(ownerBlock, '', '<article>' + absoluteAnchor('9:30 PM · Nov 14, 2026 UTC') + '</article>'), absoluteSpec],
  ['absolute_noon', absoluteBody('12:00 PM · Nov 14, 2026 UTC'), absoluteSpec],
  ['absolute_valid_leap', absoluteBody('1:00 AM · Feb 29, 2024 UTC'), absoluteSpec],
  ['absolute_native_precedence', absoluteBody('9:30 PM · Nov 14, 2026 UTC', '', nativeTime), absoluteSpec],
  ['absolute_relative_precedence', absoluteBody('9:30 PM · Nov 14, 2026 UTC', '', '<span>1h</span>'), absoluteSpec],
  ['absolute_unzoned_relative_preserved', absoluteBody('9:30 PM · Nov 14, 2026', '', '<span>1h</span>'), absoluteSpec],
);
const preservedRelativeForms = [['now',0],['1s',1000],['2m',120000],['3h',10800000],['4d',345600000],['2w',1209600000]];
for (const [label] of preservedRelativeForms) cases.push([
  'absolute_preserves_relative_' + label, absoluteBody('9:30 PM · Nov 14, 2026 UTC', '', `<span>${label}</span>`), absoluteSpec,
]);

function browserBaseline({ cases, assets, gate, mode }) {
  const out = document.getElementById('result');
  const main = document.querySelector('main');
  const location = new URL('https://x.com/home');
  const window = { location, innerWidth, innerHeight, scrollX: 0, scrollY: 0, scrollTo() {} };
  let receive;
  const chrome = { runtime: { onMessage: { addListener(fn) { receive = fn; } } } };
  globalThis.AkuWorkerCapturePolicy = { allowContentExpansion: false };
  for (const code of assets) new Function('window', 'chrome', 'location', code)(window, chrome, location);
  const shadow = globalThis.AkuXDOMShadow;
  let shadowCalls = 0;
  let shadowMutations = 0;
  if (shadow) {
    const observer = new MutationObserver(() => {});
    observer.observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
    globalThis.AkuXDOMShadow = { ...shadow, assess(sample) {
      observer.takeRecords();
      shadowCalls++;
      const result = shadow.assess(sample);
      shadowMutations += observer.takeRecords().length;
      return result;
    } };
  }
  const ready = new Function(gate + '\nreturn isSourceCaptureReady;')();
  const request = (message) => new Promise((resolve) => receive(message, null, resolve));
  const compactPost = (post, includeTime = false) => ({
    id: post.platformId ?? (post.id ? `x:status:${post.id}` : null),
    permalink: post.permalink,
    identity: post.presentation?.primaryIdentity?.status ?? post.identityComparison?.sharedDecision ?? null,
    author: post.author,
    text: post.text,
    media: post.media?.length ?? 0,
    quoteId: post.quotedPost?.permalink?.match(/\/status\/(\d+)$/)?.[1] ?? null,
    quoteText: post.quotedPost?.text ?? null,
    ...(includeTime ? { publishedAt: post.publishedAt ?? null,
      timestampSource: post.presentation?.timestampSource,
      timestampEstimated: post.presentation?.timestampEstimated,
      timestampPrecision: post.presentation?.timestampPrecision,
      timestampText: post.presentation?.timestampText ?? null,
      timestampCapturedAt: post.presentation?.timestampCapturedAt ?? null,
      quotePublishedAt: post.quotedPost?.publishedAt ?? null,
      quoteTimestamp: post.quotedPost?.presentation ?? null } : {}),
  });

  async function sampleWindowed(name, expansionCase) {
    const { readiness } = await request({ type: 'AKU_BROWSER_PROBE_SOURCE_READY', source: 'x' });
    const windowed = {
      adapter: readiness.adapterVersion,
      readiness: readiness.state,
      diagnosis: readiness.diagnosis,
      readinessRejections: readiness.candidateRejections ?? null,
      captureInvoked: ready(readiness),
      posts: [],
      sharedDOMShadow: readiness.sharedDOMShadow,
    };
    if (windowed.captureInvoked) {
      const result = await request({ type: 'AKU_BROWSER_COLLECT_VISIBLE', payload: {
        source: 'x', scrolls: 0, restoreScroll: false, qualityRetryBudget: 0, sourceFreshness: {},
        sourceReadiness: readiness,
      } });
      if (!result.ok) throw new Error(`${name}: Windowed capture failed: ${result.message ?? result.code}`);
      const { blocks, qualityReports } = result.observation.snapshots[0];
      if (JSON.stringify(result.observation.coverage.sharedDOMShadow) !== JSON.stringify(readiness.sharedDOMShadow)) {
        throw new Error(`${name}: Windowed observation lost shadow diagnostics`);
      }
      windowed.posts = blocks.map(block => compactPost(block, expansionCase?.timestamp));
      if (expansionCase) windowed.completeness = blocks.map(block => block.presentation.textCompleteness);
      windowed.quality = qualityReports.map(({ verdict, issues }) => ({
        verdict, issues: issues.map(({ field, code }) => `${field}:${code}`),
      }));
    }
    return windowed;
  }

  async function sampleHeadless(expansionCase) {
    const snapshot = await globalThis.AkuWorkerExtractor.collect();
    return {
      adapter: snapshot.adapterVersion,
      readiness: snapshot.sourceReadiness ?? (snapshot.challengeDetected ? 'challenge_required' : null),
      candidateCount: snapshot.candidateCount,
      rejections: snapshot.rejectionReasons,
      posts: snapshot.posts.map(post => compactPost(post, expansionCase?.timestamp)),
      sharedDOMShadow: snapshot.sharedDOMShadow,
      ...(expansionCase ? { completeness: snapshot.posts.map(post => post.textCompleteness),
        textStatus: snapshot.posts.map(post => post.textStatus) } : {}),
    };
  }

  async function run() {
    const rows = [];
    const NativeDate = globalThis.Date;
    for (const [name, body, expansionCase] of cases) {
      if (expansionCase?.timestamp) {
        const fixedNow = NativeDate.parse(expansionCase.capturedAt);
        globalThis.Date = class extends NativeDate {
          constructor(...values) { super(...(values.length ? values : [fixedNow])); }
        };
      } else globalThis.Date = NativeDate;
      location.href = expansionCase?.route ?? 'https://x.com/home';
      globalThis.AkuWorkerCapturePolicy = { allowContentExpansion: Boolean(expansionCase && !expansionCase.timestamp) };
      main.innerHTML = body;
      let clicks = 0;
      if (expansionCase) {
        const textButton = main.querySelector('article > .whitespace-pre-wrap > button');
        for (const button of main.querySelectorAll('button')) button.addEventListener('click', () => {
          clicks++;
          if (button === textButton && expansionCase.replacement) button.parentElement.textContent = expansionCase.replacement;
        });
      }
      const result = mode === 'windowed' ? await sampleWindowed(name, expansionCase) : await sampleHeadless(expansionCase);
      if (expansionCase) result.expansionClicks = clicks;
      rows.push({ name, result });
    }
    out.textContent = JSON.stringify({ rows, shadowCalls, shadowMutations });
  }
  const start = () => run().catch(error => {
    out.textContent = JSON.stringify({ error: String(error.stack ?? error) });
  });
  if (document.readyState === 'complete') start();
  else globalThis.addEventListener('load', start, { once: true });
}

const windowedFiles = registeredScriptsForSources(['x']).find(script => script.id === 'aku-source-x-feed').js;
const headless = (await sourceAssets(bridge, 'x')).filter(asset => asset.execute);
const digest = (content) => createHash('sha256').update(content).digest('hex');
const windowed = await Promise.all(windowedFiles.map(async relative => ({
  relative: `AkuBridge/${relative}`, content: await readFile(join(bridge, relative), 'utf8'),
})));
for (const asset of headless.filter(asset => asset.relative.startsWith('AkuBridge/'))) {
  assert.equal(asset.content, windowed.find(file => file.relative === asset.relative)?.content, asset.relative);
}
const runtimePath = 'AkuBridge/shared-dom-engine/browser-runtime.js';
const windowedRuntime = windowed.find(asset => asset.relative === runtimePath);
const headlessRuntime = headless.find(asset => asset.relative === runtimePath);
assert.ok(windowedRuntime && headlessRuntime, 'Both loaders must carry the shared browser artifact');
assert.equal(digest(windowedRuntime.content), headlessRuntime.sha256);
const workerSource = await readFile(join(bridge, 'service-worker.js'), 'utf8');
const gate = workerSource.match(/^function isSourceCaptureReady\(readiness\) \{[\s\S]*?^\}/m)?.[0];
assert.ok(gate, 'Windowed service-worker readiness gate');
const scratchDirectory = join(workspace, 'AkuSidecar', 'build', 'shared-dom-x-baseline');
await mkdir(scratchDirectory, { recursive: true });
const scratchRoot = await realpath(scratchDirectory);
const scratch = await mkdtemp(join(scratchRoot, 'shared-dom-x-baseline-'));

async function runFixture(mode, assets, fixtureCases = cases) {
  const label = `${mode}${fixtureCases === cases ? '' : '-previous-adapter'}`;
  const fixture = join(scratch, `${label}.html`);
  const spec = { cases: fixtureCases, mode, assets: assets.map(asset => asset.content), gate };
  const script = `try { (${browserBaseline.toString()})(${JSON.stringify(spec)}); } catch (error) {
    document.getElementById('result').textContent = JSON.stringify({error: String(error.stack || error)});
  }`.replaceAll('</script', '<\\/script');
  await writeFile(fixture, `<!doctype html><meta charset="utf-8"><title>Synthetic X DOM baseline</title>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline' 'unsafe-eval'; style-src 'unsafe-inline'">
<style>article { min-height: 32px; }</style>
<base href="https://x.com/home"><main></main><pre id="result"></pre><script>${script}</script>`);
  const run = spawnSync(chrome, ['--headless', '--dump-dom', '--virtual-time-budget=15000',
    '--disable-background-networking', '--disable-component-update', '--no-first-run', '--no-default-browser-check',
    '--host-resolver-rules=MAP * ~NOTFOUND', '--window-size=1200,1000',
    `--user-data-dir=${join(scratch, `${label}-profile`)}`, pathToFileURL(fixture).href],
  { encoding: 'utf8', timeout: 25_000, maxBuffer: 8 * 1024 * 1024, windowsHide: true });
  assert.equal(run.status, 0, String(run.error ?? run.stderr).slice(-1_200));
  const serialized = run.stdout.match(/<pre id="result">([\s\S]*?)<\/pre>/)?.[1];
  assert.ok(serialized, `Browser fixture did not produce a result: ${run.stdout.slice(-1500)} ${run.stderr.slice(-500)}`);
  const data = JSON.parse(serialized.replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&amp;', '&'));
  assert.ok(!data.error, data.error);
  assert.equal(data.rows.length, fixtureCases.length);
  assert.equal(data.shadowCalls, fixtureCases.length);
  assert.equal(data.shadowMutations, 0);
  return data;
}

try {
  const windowedResult = await runFixture('windowed', windowed);
  const headlessResult = await runFixture('headless', headless);
  const data = {
    timestampFixtureProvenance: capturedTimestampCases,
    reconstructedDOMNotice: timeSpec.provenance,
    rows: windowedResult.rows.map(({ name, result }, index) => {
      assert.equal(name, headlessResult.rows[index].name);
      return { name, windowed: result, headless: headlessResult.rows[index].result };
    }),
    shadowCalls: windowedResult.shadowCalls + headlessResult.shadowCalls,
    shadowMutations: windowedResult.shadowMutations + headlessResult.shadowMutations,
  };
  // An explicit local revision can demonstrate the original omission. Normal
  // regressions remain independent of Git history and future HEAD changes.
  const previousRevision = process.env.AKU_X_TIMESTAMP_PREVIOUS_REVISION;
  if (previousRevision) {
    assert.match(previousRevision, /^[a-f0-9]{40}$/i);
    const previous = spawnSync('git', ['show', `${previousRevision}:adapters/x-adapter.js`], { cwd: bridge, encoding: 'utf8', windowsHide: true });
    assert.equal(previous.status, 0, previous.stderr);
    const reportedShapes = cases.filter(([name]) => name.endsWith('_reconstructed_1h'));
    const previousAssets = assets => assets.map(asset => asset.relative === 'AkuBridge/adapters/x-adapter.js'
      ? { ...asset, content: previous.stdout } : asset);
    data.previousAdapterRevision = previousRevision;
    data.previousAdapterControl = {};
    for (const [mode, assets] of [['windowed', windowed], ['headless', headless]]) {
      const control = await runFixture(mode, previousAssets(assets), reportedShapes);
      assert.equal(control.shadowMutations, 0);
      for (const row of control.rows) assert.equal(row.result.posts[0].publishedAt, null, `${mode}: old adapter ${row.name}`);
      data.previousAdapterControl[mode] = control;
    }
  }
  const get = name => data.rows.find(row => row.name === name);
  for (const { name, windowed, headless } of data.rows) {
    if (name !== 'wrapped_show_more_feed') assert.deepEqual(headless.posts, windowed.posts, name);
    assert.equal(headless.readiness, windowed.readiness, name);
  }
  const feedExpansion = get('wrapped_show_more_feed');
  assert.equal(feedExpansion.windowed.posts[0].text, wrappedFullText);
  assert.equal(feedExpansion.windowed.expansionClicks, 1);
  assert.deepEqual(feedExpansion.windowed.completeness, ['expanded']);
  assert.equal(feedExpansion.headless.posts[0].text, wrappedExcerpt);
  assert.equal(feedExpansion.headless.expansionClicks, 0);
  assert.deepEqual(feedExpansion.headless.completeness, ['partial']);
  assert.deepEqual(feedExpansion.headless.textStatus, ['requires_permalink_capture']);
  for (const mode of ['windowed', 'headless']) {
    const absolute = get('absolute_explicit_offset')[mode].posts[0];
    assert.equal(get('absolute_detail_date_identity')[mode].posts[0].publishedAt, '2026-11-14T14:30:00.000Z');
    assert.equal(get('absolute_detail_no_zone')[mode].posts[0].timestampSource, 'unavailable');
    assert.equal(get('absolute_detail_no_zone')[mode].posts[0].timestampText, '9:30 PM · Nov 14, 2026');
    assert.equal(absolute.publishedAt, '2026-11-14T14:30:00.000Z');
    assert.equal(absolute.timestampSource, 'absolute_date_anchor');
    assert.equal(absolute.timestampPrecision, 'minute');
    assert.equal(absolute.timestampEstimated, false);
    assert.equal(absolute.quotePublishedAt, '2026-11-15T09:54:28.005Z');
    assert.equal(get('absolute_utc')[mode].posts[0].publishedAt, '2026-11-14T21:30:00.000Z');
    assert.equal(get('absolute_numeric_offset')[mode].posts[0].publishedAt, '2026-11-15T01:00:00.000Z');
    assert.equal(get('absolute_seconds')[mode].posts[0].publishedAt, '2026-11-14T00:00:01.000Z');
    assert.equal(get('absolute_seconds')[mode].posts[0].timestampPrecision, 'second');
    assert.equal(get('absolute_noon')[mode].posts[0].publishedAt, '2026-11-14T12:00:00.000Z');
    assert.equal(get('absolute_valid_leap')[mode].posts[0].publishedAt, '2024-02-29T01:00:00.000Z');
    for (const [label, age] of preservedRelativeForms) {
      const prior = get('absolute_preserves_relative_' + label)[mode].posts[0];
      assert.equal(prior.publishedAt, new Date(Date.parse(absoluteSpec.capturedAt) - age).toISOString());
      assert.equal(prior.timestampSource, 'relative_text_estimate');
    }
    for (const name of ['absolute_no_zone', 'absolute_abbreviation', 'absolute_invalid_date', 'absolute_invalid_clock',
      'absolute_invalid_offset', 'absolute_unknown_offset', 'absolute_conflicting', 'absolute_quote_only',
      'absolute_body_not_time', 'absolute_wrong_route', 'absolute_feed_not_time', 'absolute_media_link_not_time',
      'absolute_wrong_owner', 'absolute_nested_article']) {
      assert.equal(get(name)[mode].posts[0].publishedAt, null, `${mode}: ${name}`);
    }
    assert.equal(get('absolute_no_zone')[mode].posts[0].timestampSource, 'unavailable');
    assert.equal(get('absolute_no_zone')[mode].posts[0].quotePublishedAt, '2026-11-15T09:54:28.005Z');
    assert.equal(get('absolute_no_zone')[mode].posts[0].timestampText, '9:30 PM · Nov 14, 2026');
    assert.equal(get('absolute_conflicting')[mode].posts[0].timestampSource, 'conflicting_absolute_time');
    assert.equal(get('absolute_native_precedence')[mode].posts[0].publishedAt, '2026-11-12T08:59:21.397Z');
    assert.equal(get('absolute_native_precedence')[mode].posts[0].timestampSource, 'native_datetime');
    for (const name of ['absolute_relative_precedence', 'absolute_unzoned_relative_preserved']) {
      assert.equal(get(name)[mode].posts[0].publishedAt, '2026-11-15T11:54:28.005Z');
      assert.equal(get(name)[mode].posts[0].timestampSource, 'relative_text_estimate');
    }
    const token = get('timestamp_token_gremlin_reconstructed_1h')[mode].posts[0];
    assert.equal(token.publishedAt, '2026-11-12T08:59:21.397Z');
    assert.equal(token.timestampSource, 'relative_text_estimate');
    assert.equal(token.timestampEstimated, true);
    assert.equal(token.timestampPrecision, 'hour');
    assert.equal(token.timestampText, '1h');
    assert.equal(token.timestampCapturedAt, timeSpec.capturedAt);
    const chinese = get('timestamp_chinese_author_reconstructed_1h')[mode].posts[0];
    assert.equal(chinese.author, quotedBlock.author);
    assert.equal(chinese.text, quotedBlock.text);
    assert.equal(chinese.publishedAt, '2026-11-12T08:59:22.839Z');
    assert.equal(chinese.timestampCapturedAt, selected[1].capturedAt);
    assert.equal(chinese.quotePublishedAt, '2026-11-12T06:59:22.839Z');
    assert.equal(chinese.quoteTimestamp.timestampEstimated, true);
    assert.equal(chinese.quoteTimestamp.timestampText, '3h');
    const native = get('timestamp_wrapped_native_no_anchor')[mode].posts[0];
    assert.equal(native.publishedAt, '2026-11-12T08:59:21.397Z');
    assert.equal(native.timestampSource, 'native_datetime');
    assert.equal(native.timestampEstimated, false);
    assert.equal(native.timestampPrecision, 'exact');
    assert.equal(get('timestamp_legacy_native_precedence')[mode].posts[0].publishedAt, '2026-01-02T03:04:00.000Z');
    for (const name of ['timestamp_quote_only_relative', 'timestamp_quote_only_native', 'timestamp_conflicting_relative',
      'timestamp_conflicting_native', 'timestamp_unsupported_localized', 'timestamp_authored_body_not_time',
      'timestamp_neighbor_not_time', 'timestamp_profile_name_not_time', 'timestamp_missing_original']) {
      assert.equal(get(name)[mode].posts[0].publishedAt, null, `${mode}: ${name}`);
      assert.equal(get(name)[mode].posts[0].timestampEstimated, false, `${mode}: ${name}`);
    }
    assert.equal(get('timestamp_quote_only_relative')[mode].posts[0].quotePublishedAt, '2026-11-12T06:59:21.397Z');
    assert.equal(get('timestamp_quote_only_native')[mode].posts[0].quotePublishedAt, '2026-11-12T08:59:21.397Z');
    assert.equal(get('timestamp_conflicting_native')[mode].posts[0].timestampSource, 'conflicting_native_time');
    assert.equal(get('timestamp_conflicting_relative')[mode].posts[0].timestampSource, 'conflicting_relative_time');
    const invalidQuote = get('timestamp_quote_identity_conflict')[mode].posts[0];
    assert.equal(invalidQuote.publishedAt, token.publishedAt);
    assert.equal(invalidQuote.quoteId, null);
    assert.equal(invalidQuote.quotePublishedAt, null);
    const detail = get('wrapped_show_more_detail')[mode];
    assert.equal(detail.posts[0].text, wrappedFullText);
    assert.equal(detail.expansionClicks, 1);
    assert.deepEqual(detail.completeness, ['expanded']);
    const stalled = get('wrapped_show_more_stalled')[mode];
    assert.equal(stalled.posts[0].text, wrappedExcerpt);
    assert.equal(stalled.expansionClicks, 1);
    assert.deepEqual(stalled.completeness, ['partial']);
    assert.equal(get('wrapped_authored_show_more')[mode].posts[0].text, authoredShowMore);
    assert.equal(get('wrapped_authored_show_more')[mode].expansionClicks, 0);
    assert.equal(get('wrapped_quote_show_more')[mode].posts[0].quoteText, wrappedExcerpt);
    assert.equal(get('wrapped_quote_show_more')[mode].expansionClicks, 0);
  }
  for (const mode of ['windowed', 'headless']) {
    assert.equal(get('legacy')[mode].posts[0].id, 'x:status:1234500000000000001');
    const firstCapture = get('resurface_legacy_6h')[mode].posts[0];
    assert.equal(firstCapture.author, resurfaceAuthor);
    assert.deepEqual(get('resurface_legacy_7h')[mode].posts[0], firstCapture);
    assert.deepEqual(get('resurface_wrapped')[mode].posts[0], firstCapture);
    assert.equal(get('legacy_quote')[mode].posts[0].quoteId, quoteId);
    assert.equal(get('wrapped_quote')[mode].posts[0].quoteId, quoteId);
    assert.equal(get('wrapped_without_time')[mode].posts[0].permalink, 'https://x.com/wrapped/status/1234500000000000002');
    assert.equal(get('mixed_layouts')[mode].posts.length, 2);
    assert.equal(get('media_only')[mode].posts[0].media, 1);
    assert.equal(get('placeholder')[mode].posts.length, 0);
    assert.equal(get('hydration_before')[mode].posts.length, 0);
    assert.equal(get('hydration_after')[mode].posts.length, 1);
    assert.equal(get('conflicting_identity')[mode].posts.length, 0);
    assert.equal(get('wrapper_timestamp_conflict')[mode].posts.length, 0);
    assert.equal(get('wrapper_timestamp_agreement')[mode].posts.length, 1);
    assert.equal(get('quote_cannot_identify_owner')[mode].posts.length, 0);
    assert.equal(get('quote_identity_conflict')[mode].posts[0].quoteId, null);
    assert.equal(get('quote_direct_link')[mode].posts[0].quoteId, quoteId);
    assert.equal(get('quote_authored_link')[mode].posts[0].quoteId, null);
    assert.equal(get('login_required')[mode].readiness, 'login_required');
    assert.equal(get('challenge_required')[mode].readiness, 'challenge_required');
  }
  assert.equal(get('placeholder').windowed.readiness, 'feed_hydrating');
  assert.equal(get('hydration_after').windowed.readiness, 'feed_ready');
  assert.equal(get('conflicting_identity').headless.rejections.ambiguous_identity, 1);
  const expectedShadowCodes = {
    absolute_detail_date_identity: 'no_valid_candidates', absolute_detail_no_zone: 'no_valid_candidates',
    legacy: 'ready', wrapped_without_time: 'ready', mixed_layouts: 'ready', legacy_quote: 'ready',
    wrapped_quote: 'ready', resurface_legacy_6h: 'ready', resurface_legacy_7h: 'ready', resurface_wrapped: 'ready',
    media_only: 'ready', placeholder: 'no_valid_candidates',
    hydration_before: 'hydrating', hydration_after: 'ready', conflicting_identity: 'no_valid_candidates',
    wrapper_timestamp_agreement: 'ready', wrapper_timestamp_conflict: 'no_valid_candidates',
    quote_cannot_identify_owner: 'no_valid_candidates', quote_identity_conflict: 'ready',
    quote_direct_link: 'ready', quote_authored_link: 'ready',
    timestamp_quote_identity_conflict: 'no_valid_candidates',
    wrapped_show_more_feed: 'ready', wrapped_show_more_detail: 'ready', wrapped_show_more_stalled: 'ready',
    wrapped_authored_show_more: 'ready', wrapped_quote_show_more: 'ready',
    empty: 'empty_unverified', login_required: 'login_required', challenge_required: 'challenge_required',
  };
  for (const { name, windowed, headless } of data.rows) {
    assert.equal(windowed.sharedDOMShadow.code, expectedShadowCodes[name] ?? (/^(timestamp_|absolute_)/.test(name) ? 'ready' : undefined), name);
    assert.deepEqual(headless.sharedDOMShadow, windowed.sharedDOMShadow, name);
    assert.deepEqual(projectDOMShadow(headless).sharedDOMShadow, headless.sharedDOMShadow, name);
  }
  assert.equal(get('placeholder').windowed.sharedDOMShadow.rejections.missing_required_field, 1);
  assert.equal(get('mixed_layouts').windowed.sharedDOMShadow.counts.accepted, 2);
  assert.equal(get('conflicting_identity').windowed.sharedDOMShadow.rejections.identity_conflict, 1);
  let baselineSha256;
  if (baselinePath) {
    const baseline = await readFile(resolve(baselinePath), 'utf8');
    const before = new Map(JSON.parse(baseline).rows.map(row => [row.name, row]));
    const comparable = ({ adapter, sharedDOMShadow, posts, ...result }) => ({
      ...result, posts: posts.map(({ permalink, ...post }) => post),
    });
    for (const name of ['legacy', 'legacy_quote', 'media_only', 'empty', 'login_required', 'challenge_required']) {
      for (const mode of ['windowed', 'headless']) {
        assert.deepEqual(comparable(get(name)[mode]), comparable(before.get(name)[mode]), `${name} ${mode}`);
      }
    }
    baselineSha256 = digest(baseline);
  }
  const assets = [...new Map([...windowed, ...headless].map(asset => [asset.relative, asset])).values()];
  const report = JSON.stringify({
    scope: 'offline real DOM, production in-page paths, no navigation to X',
    baselineSha256,
    browserArtifact: { windowedSha256: digest(windowedRuntime.content), headlessSha256: headlessRuntime.sha256 },
    assets: Object.fromEntries([...assets, { relative: 'AkuBridge/service-worker.js', content: workerSource }]
      .map(({ relative, content }) => [relative, digest(content)])),
    ...data,
  }, null, 2) + '\n';
  if (output) await writeFile(resolve(output), report, { flag: 'wx' });
  else process.stdout.write(report);
} finally {
  const resolved = await realpath(scratch);
  assert.equal(dirname(resolved), scratchRoot);
  assert.ok(basename(resolved).startsWith('shared-dom-x-baseline-'));
  await rm(resolved, { recursive: true, force: true, maxRetries: 3, retryDelay: 200 });
}
