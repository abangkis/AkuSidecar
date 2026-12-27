// Accountless rendering/interaction fixture. Run under the Go-owned process tree.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile, writeFile, mkdir } from "node:fs/promises";
import { resolve, join } from "node:path";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";
import { readFrontendAppSource } from "../test/fixtures/frontend-source.mjs";

const [chromePath, root, artifacts, sourcePath] = process.argv.slice(2);
assert.ok(chromePath && root && artifacts);
await mkdir(artifacts, { recursive: true });
const web = resolve(import.meta.dirname, "../internal/httpapi/web");
const app = sourcePath ? await readFile(sourcePath, "utf8") : readFrontendAppSource();
const extracted = app.includes('import { createTimelineFeedbackUI } from "./timeline-feedback.js";');
function source(from, to) {
  const start = app.indexOf(from), end = app.indexOf(to, start + from.length);
  assert.ok(start >= 0 && end > start, from);
  return app.slice(start, end);
}
const functions = source("function feedbackButton(", "function logInteractionTrace(")
  + source("function buildActions(", "function timelineContentContextAnchor(")
  + source("async function api(", "async function bridgeApi(")
  + source("function enforceCurrentSidecarEpoch(", "async function fetchFromSidecar(")
  + source("async function fetchFromSidecar(", "\nsyncRunButtons();")
  + (extracted ? source("const timelineFeedbackUI =", "const timelineScrollIdle =") : source("async function sendFeedback(", "function openMedia("));
const html = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/styles.css"></head>
<body style="padding:24px"><main style="max-width:760px;margin:auto"><h1>Timeline feedback QA</h1><p>Synthetic local post. No account or capture is used.</p>
<article class="presentable-item"><div class="item-presentation-toolbar">X · Synthetic author · Brief</div><div class="brief-layout" style="padding:18px"><h2>A bounded local update</h2><p>More/Less changes preference feedback while this card stays in place.</p></div></article>
<p id="notice" role="alert"></p><div style="height:1600px"></div></main><script type="module">
${extracted ? 'import { createTimelineFeedbackUI } from "/timeline-feedback.js";' : ""}
${extracted && !sourcePath ? 'import { createTimelineVisibility } from "/timeline-visibility.js";' : ""}
const state = { bootstrap: { instanceEpoch: "fixture-epoch" }, sidecarEpochReloading: false };
// buildActions normally receives these bindings from createTimelineActions.
const openInvestigation = null;
window.qa = { errors: [], invalidations: 0, traces: [] };
function invalidateLibraryStorage() { window.qa.invalidations++; }
function showError(error) { window.qa.errors.push(error.message); document.querySelector('#notice').textContent = error.message; }
function logInteractionTrace(action, trace, phase, details) { window.qa.traces.push({ action, trace, phase, ...details }); }
function buildSourceLink() { const a=document.createElement('a'); a.href='#local-evidence'; a.textContent='Open source evidence'; return a; }
function buildTimelineReadLaterAction() { const b=document.createElement('button'); b.type='button'; b.className='feedback-button memory-read-later-button'; b.textContent='Read later'; return b; }
function buildSemanticCorrectionActions() { throw Error('No semantic correction in this fixture'); }
${functions}
const entry = { id: 'item/one', feedback: { direction: 'more', origin: 'calibration' } };
if (typeof createTimelineVisibility === "function") {
  const template = document.querySelector("article").cloneNode(true);
  const visibility = createTimelineVisibility({ beforeHide() {}, afterReplace() {} });
  window.qa.visibility = visibility;
  window.qa.render = () => document.querySelector("article").replaceWith(visibility.render(entry, () => {
    const article = template.cloneNode(true);
    const actions = buildActions(entry);
    // Timeline moves the options out of the primary action row.
    const options = actions.querySelector(".post-options");
    if (options) article.querySelector(".item-presentation-toolbar").append(options);
    article.append(actions);
    return article;
  }));
  window.qa.render();
} else document.querySelector('article').append(buildActions(entry));
window.qa.entry=entry; window.qa.ready=true;
window.qa.buildFeedback = item => timelineFeedbackUI.build(item);
</script></body></html>`;
const requests = [], held = [], moduleRequests = [];
let hold = false, fail = false;
let rules = { revision: "", rules: [] };
function respond(response, body, status = 200) {
  response.writeHead(status, { "Content-Type": "application/json", "X-Aku-Sidecar-Instance-Epoch": "fixture-epoch" });
  response.end(JSON.stringify(status === 200 ? { feedback: { direction: body.direction, origin: "routine" } } : { error: "fixture_failure", message: "Synthetic feedback failure" }));
}
const server = createServer(async (req, res) => {
  try {
    if (req.url === "/") { res.setHeader("Content-Type", "text/html"); res.end(html); return; }
    if (req.url === "/api/recommendation/rules") {
      if (req.method === "PUT") {
        let raw = ""; for await (const chunk of req) raw += chunk;
        const next = JSON.parse(raw);
        assert.equal(next.revision, rules.revision);
        rules = { rules: next.rules, revision: String(Number(rules.revision) + 1) };
      }
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify(rules));
      return;
    }
    if (["/styles.css", "/timeline-feedback.js", "/reader-rules.js", "/timeline-visibility.js"].includes(req.url)) {
      moduleRequests.push(req.url); res.setHeader("Content-Type", req.url.endsWith(".css") ? "text/css" : "text/javascript");
      res.end(await readFile(join(web, req.url.slice(1)))); return;
    }
    if (req.url === "/api/timeline/item%2Fone/feedback" && req.method === "POST") {
      let raw = ""; for await (const chunk of req) raw += chunk;
      const body = JSON.parse(raw); assert.ok(req.headers["x-aku-feedback-trace"]);
      assert.equal(body.reason, body.direction === "less" ? "not_interested" : null);
      requests.push({ body, trace: req.headers["x-aku-feedback-trace"] });
      if (hold) held.push({ res, body }); else respond(res, body, fail ? 503 : 200);
      return;
    }
    res.writeHead(404); res.end();
  } catch (error) { res.writeHead(500); res.end(String(error)); }
});
await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
let browser;
const results = [];
try {
  browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
  process.stderr.write("Chrome PID " + browser.pid + " profile " + browser.profilePath + "\n");
  const page = await browser.createTemporaryPage();
  const more = ".feedback-actions > button:first-child", less = ".feedback-actions > button:nth-of-type(2)";
  async function until(expression) {
    for (let i=0; i<100; i++) { if (await page.evaluate(expression)) return; await new Promise(resolve => setTimeout(resolve, 25)); }
    throw Error("Fixture state timeout: " + expression);
  }
  async function waitRequests(count) {
    for (let i=0; i<100; i++) { if (requests.length === count) return; await new Promise(resolve => setTimeout(resolve, 25)); }
    throw Error("Request count mismatch: " + requests.length + " / " + count);
  }
  async function click(selector) {
    const point = await page.evaluate(`(()=>{const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}})()`);
    await page.send("Input.dispatchMouseEvent", { type: "mousePressed", button: "left", clickCount: 1, ...point });
    await page.send("Input.dispatchMouseEvent", { type: "mouseReleased", button: "left", clickCount: 1, ...point });
  }
  async function shot(name) { await writeFile(join(artifacts, name + ".png"), Buffer.from((await page.send("Page.captureScreenshot", { format: "png" })).data, "base64")); }
  for (const [label, width, height] of [["desktop",1100,850],["mobile",390,844]]) {
    fail=false; hold=false; const count=requests.length;
    await page.send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: label === "mobile" });
    await page.navigate(`http://127.0.0.1:${server.address().port}/`); await until("window.qa?.ready === true");
    assert.equal(await page.evaluate(`document.querySelector('${more}').getAttribute('aria-pressed')`), "true");
    const measure = () => page.evaluate(`(()=>{const a=document.querySelector('.timeline-primary-actions').getBoundingClientRect(), b=document.querySelector('.feedback-actions').getBoundingClientRect();return {primaryBottom:a.bottom,feedbackTop:b.top,primaryRight:a.right,feedbackLeft:b.left}})()`);
    const initial = await measure();
    assert.ok(label === "mobile" ? initial.feedbackTop >= initial.primaryBottom : initial.feedbackLeft >= initial.primaryRight, JSON.stringify({label, initial}));
    assert.equal(await page.evaluate(`document.querySelector('${more}').title`), "Chosen during onboarding calibration");
    await shot(label + "-initial");
    await click(less); await until("window.qa.entry.feedback.direction === 'less'");
    assert.equal(await page.evaluate("window.qa.invalidations"), 1);
    fail=true; await click(more); await until("window.qa.errors.length === 1"); fail=false;
    assert.equal(await page.evaluate("window.qa.entry.feedback.direction"), "less");
    hold=true; await click(less); await click(more); await waitRequests(count+4);
    assert.equal(held.length, 2);
    assert.equal(await page.evaluate(`document.querySelector('${more}').disabled || document.querySelector('${less}').disabled`), false);
    respond(held[1].res, held[1].body); await until("window.qa.entry.feedback.direction === 'more'");
    respond(held[0].res, held[0].body); await until("window.qa.entry.feedback.direction === 'less'"); held.length=0; hold=false;
    await page.evaluate(`document.querySelector('${more}').focus()`);
    await page.send("Input.dispatchKeyEvent", { type: "keyDown", key: "Enter", code: "Enter", text: "\r", unmodifiedText: "\r", windowsVirtualKeyCode: 13 });
    await page.send("Input.dispatchKeyEvent", { type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
    await until("window.qa.entry.feedback.direction === 'more'"); await waitRequests(count+5);
    assert.equal(await page.evaluate(`document.activeElement === document.querySelector('${more}')`), true);
    assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
    assert.equal(await page.evaluate("window.scrollY"), 0);
    assert.equal(await page.evaluate("window.qa.invalidations"), 4);
    const geometry = await measure();
    // A non-empty confirmation takes a full row on both breakpoints.
    const confirmed = await page.evaluate("!!document.querySelector('.feedback-confirmation:not(:empty)')");
    assert.ok(confirmed || label === "mobile" ? geometry.feedbackTop >= geometry.primaryBottom : geometry.feedbackLeft >= geometry.primaryRight, JSON.stringify({label, geometry}));
    await shot(label + "-selected");
    if (extracted && !sourcePath) {
      await click(".post-options > summary");
      await click(".feedback-memory-help summary");
      assert.equal(await page.evaluate("document.querySelector('.feedback-memory-help').open"), true);
      assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
      await click(".hide-timeline-post");
      await until("document.activeElement.matches('.timeline-post-hidden button')");
      assert.equal(await page.evaluate("document.querySelector('article').textContent.includes('bounded local update')"), false);
      await page.evaluate("window.qa.render()");
      await until("!!document.querySelector('.timeline-post-hidden')");
      assert.equal(await page.evaluate(`(() => {
        const { visibility, entry } = window.qa;
        visibility.retain(new Set([entry.id, "other"]));
        return visibility.isHidden(entry.id) && !visibility.isHidden("other") &&
          visibility.render({ id: "ad:example" }, () => "ad") === "ad";
      })()`), true);
      await click(".timeline-post-hidden button");
      await until("document.activeElement.matches('.hide-timeline-post')");
      assert.equal(await page.evaluate("window.qa.entry.feedback.direction"), "more");
      assert.equal(await page.evaluate("window.qa.invalidations"), 4);
      await click(".hide-timeline-post");
      await until("!!document.querySelector('.timeline-post-hidden')");
      await page.evaluate("window.qa.visibility.retain(new Set()); window.qa.render()");
      await until("!!document.querySelector('.hide-timeline-post')");
      assert.equal(requests.length, count + 5);
      await page.evaluate(`(() => {
        const entry = Object.assign(window.qa.entry, {source:"x", assessment:{topicTags:["Local topic", "Second tag"]}});
        document.querySelector(".feedback-actions").replaceWith(window.qa.buildFeedback(entry));
      })()`);
      const summary = ".local-feedback summary", review = ".local-feedback button:first-of-type";
      const undo = ".local-feedback button:last-of-type";
      await click(summary);
      await click(review);
      await until("document.querySelector('.local-feedback [role=status]').textContent.includes('on X until')");
      assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
      await click(".local-feedback button:nth-of-type(2)");
      assert.equal(rules.rules.length, 0);
      await click(summary);
      await click(review);
      await until("document.querySelector('.local-feedback button').textContent === 'Save locked rule'");
      await click(review);
      await until("!document.querySelector('.local-feedback button:last-of-type').hidden");
      assert.equal(rules.rules[0].source, "x");
      await click(undo);
      await until("document.querySelector('.local-feedback button:last-of-type').hidden");
      assert.equal(rules.rules.length, 0);
      assert.equal(requests.length, count + 5);
    }
    results.push({ viewport:label,width,height,requests:5,keyboard:true,concurrency:true,error:true,focus:true,noOverflow:true,geometry });
  }
  if (extracted) assert.equal(moduleRequests.filter(x => x === "/timeline-feedback.js").length, 2);
  await page.close();
  await writeFile(join(artifacts,"result.json"),JSON.stringify({status:"passed",extracted,results,requests},null,2));
  process.stdout.write(JSON.stringify({status:"passed",extracted,results}));
} finally {
  for(const item of held) item.res.destroy();
  if(browser) await browser.close();
  await new Promise(resolve=>server.close(resolve));
}
