// Synthetic posts only. CPU and heap observations stay in the fixture process.
import assert from "node:assert/strict";
import { join } from "node:path";
import { readFile, writeFile } from "node:fs/promises";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";

const [chromePath, root, output, origin, layout, version, sample] = process.argv.slice(2);
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
const matched = sample === "matched";
const cases = JSON.parse(await readFile(new URL(matched ? "../test/fixtures/brief-matched.json" : "../test/fixtures/brief-posts.json", import.meta.url)));
const current = version === "current", source = layout === "source";
const browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
console.error("Chrome PID", browser.pid, "profile", browser.profilePath);

function instrument() {
  const started = new MutationObserver(() => {
    const card = document.querySelector("#result-items .reading-post");
    if (!card) return;
    const el = card.querySelector(".item-layout-view:not(.hidden)");
    if (el && !el.querySelector("h3,blockquote")) return;
    started.disconnect();
    requestAnimationFrame(() => requestAnimationFrame(() => { window.readyFrame = performance.now(); }));
  });
  started.observe(document, { subtree: true, childList: true });
  const fetch = window.fetch.bind(window);
  window.fetch = async (input, init) => {
    const url = new URL(input.url || input, location.href);
    if (url.origin !== location.origin) throw Error("unexpected external request");
    if (url.pathname.endsWith("/brief-topics") && window.holdTopics) {
      // Simulate a late reply even if the caller already cancelled the request.
      const reply = await fetch(input, { ...init, signal:undefined });
      await new Promise(resolve => { window.releaseTopics = resolve; });
      return reply;
    }
    return fetch(input, init);
  };
}

try {
  let page;
  const errors = [], requests = [], projections = [];
  function monitor({ method, params }) {
    if (method === "Runtime.exceptionThrown") errors.push(params.exceptionDetails.exception?.description || params.exceptionDetails.text);
    if (method === "Network.responseReceived" && params.response.url.includes("/brief-") && params.type === "Fetch") {
      projections.push(params.response.status);
    }
    if (method === "Network.requestWillBeSent") {
      const url = new URL(params.request.url);
      if (url.protocol.startsWith("http") && url.origin !== origin) errors.push("non-local request");
      if (url.pathname.startsWith("/api/")) requests.push(params.request.method + " " + url.pathname);
    }
    if (method === "Page.javascriptDialogOpening") {
      errors.push("Unexpected browser dialog");
      void page.send("Page.handleJavaScriptDialog", { accept: false });
    }
  }
  const cards = 'document.querySelectorAll("#result-items .reading-post")';
  const select = (i, sel) => cards + "[" + i + "].querySelector(" + JSON.stringify(sel) + ")";
  const click = async (i, sel) => page.evaluate(select(i, sel) + ".click()");
  const selector = sel => "document.querySelector(" + JSON.stringify(sel) + ")";
  const frames = () => page.evaluate("new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(()=>resolve(true))))");
  const wait = async expr => {
    for (let i=0; i<105; i++) {
      if (await page.evaluate("Boolean(" + expr + ")")) return;
      await new Promise(resolve => setTimeout(resolve, 32));
    }
    throw Error(JSON.stringify({expr, errors, projections, requests:requests.slice(-6), state:await page.evaluate("({card:document.querySelector('aku-brief')?.innerText,view:document.querySelector('dialog[open]')?.innerText.slice(0,400)})")}));
  };
  async function metrics() {
    const { metrics } = await page.send("Performance.getMetrics");
    return Object.fromEntries(metrics.map(({name,value})=>[name,value]));
  }
  const compute = (a,b) => ({
    taskMs:(b.TaskDuration - a.TaskDuration) * 1000,
    threadMs:(b.ThreadTime - a.ThreadTime) * 1000,
    scriptMs:(b.ScriptDuration - a.ScriptDuration) * 1000
  });
  async function memory() {
    await page.send("HeapProfiler.collectGarbage");
    const m = await metrics();
    return { heapKiB:m.JSHeapUsedSize / 1024, nodes:m.Nodes };
  }
  async function open(width=1366) {
    // Retire the previous target, including pending Bridge long polls. Reusing
    // back-forward history across trials can leave multiple documents alive.
    await page?.close();
    page = await browser.createTemporaryPage();
    page.on(monitor);
    await page.send("Network.setCacheDisabled", { cacheDisabled: true });
    await page.send("Page.addScriptToEvaluateOnNewDocument", { source: "(" + instrument + ")()" });
    await page.send("Performance.enable");
    await page.send("Emulation.setDeviceMetricsOverride", { width, height:820, deviceScaleFactor:1, mobile:width<500 });
    const start = await metrics();
    await page.navigate(origin);
    if (width<500) {
      await wait(cards + ".length===12");
      await page.evaluate(cards+"[0].scrollIntoView({block:'center',behavior:'instant'})");
    }
    await wait("location.origin===" + JSON.stringify(origin) + " && window.readyFrame && " + cards + ".length===12");
    const end = await metrics();
    const initial = await page.evaluate(`({
      firstFrameMs: window.readyFrame,
      built: document.querySelectorAll('#result-items .item-layout-view :is(h3,.brief-lead)').length,
      first: ` + select(0,".presentation-toggle") + `.textContent,
      ready: ` + select(0,".item-layout-view") + `.textContent.slice(0,100)
    })`);
    assert.equal(initial.first, source ? "Brief" : "Source");
    if (current && source) assert.equal(initial.built,0);
    if (current && !source) assert.ok(initial.built >= 1 && initial.built < 12, JSON.stringify(initial));
    if (!current) assert.equal(initial.built,12);
    return { ...compute(start,end), ...await memory(), firstFrameMs:initial.firstFrameMs, built:initial.built };
  }
  async function flip(i) {
    const timing = await page.evaluate(`(async () => {
      const button = ` + select(i,".presentation-toggle") + `;
      const y = button.getBoundingClientRect().top;
      const start = performance.now();
      button.click();
      const shift = button.getBoundingClientRect().top-y;
      const layoutMs = performance.now()-start;
      await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)));
      return {layoutMs,frameMs:performance.now()-start,shift,focused:document.activeElement===button};
    })()`);
    assert.ok(timing.focused);
    if (current) assert.ok(Math.abs(timing.shift)<2,JSON.stringify(timing));
    return timing;
  }

  const records = [];
  for (let i=0; !matched && i<(process.env.AKU_BRIEF_QUICK ? 1 : 5); i++) {
    const before = requests.length;
    const initial = await open();
    const initialReads = requests.slice(before).filter(x=>x.includes("/brief-history")).length;
    if (source) assert.equal(initialReads, 0);
    const start = await metrics();
    const first = await flip(0);
    await flip(0);
    const again = await flip(0);
    await flip(0);
    const end = await metrics();
    const trace = requests.slice(before);
    const reads = trace.filter(x=>x.includes("/brief-history")).length;
    assert.deepEqual(trace.filter(x=>x.includes("/brief-topics") || x.includes("/analysis") ||
      x.includes("/evaluate") || (x.includes("POST ") && x !== "POST /api/ui/activity")), []);
    records.push({initial, first, again, initialReads, historyReads:reads, cycle:{...compute(start,end),...await memory()}});
  }
  if (!matched) {
    await writeFile(join(output,version+"-"+layout+".json"), JSON.stringify(records,null,2));
    console.log(version,layout,"first frame ms",records.map(r=>Math.round(r.initial.firstFrameMs)),"built",records.map(r=>r.initial.built));
  }
  const shot = async (i, name) => {
    await page.evaluate(cards+"["+i+"].scrollIntoView({block:'center',behavior:'instant'})");
    await frames();
    const clip=await page.evaluate(`(() => {
      const r=`+cards+"["+i+`].getBoundingClientRect();
      return {x:Math.max(0,scrollX+r.left-12),y:Math.max(0,scrollY+r.top-8),width:Math.min(innerWidth,r.width+32),height:r.height+16,scale:1};
    })()`);
    const {data}=await page.send("Page.captureScreenshot",{format:"png",clip,captureBeyondViewport:true});
    await writeFile(join(output,name+".png"),Buffer.from(data,"base64"));
  };
  async function checkReadLater(i, width, referenceOnly = false) {
    const read = select(i, ".memory-read-later-button");
    const bar = select(i, ".read-later-confirmation");
    await page.evaluate(read + ".scrollIntoView({block:'center',behavior:'instant'})");
    await frames();
    const before = await page.evaluate("scrollY");
    const point = await page.evaluate(`(() => {
      const r = ${read}.getBoundingClientRect();
      return { x:r.x + r.width / 2, y:r.y + r.height / 2 };
    })()`);
    for (const type of ["mousePressed", "mouseReleased"]) {
      await page.send("Input.dispatchMouseEvent", { type, clickCount: 1, button: "left", ...point });
    }
    await wait(bar + "?.getClientRects().length");
    assert.equal(await page.evaluate(bar + ".getAttribute('aria-description')"), referenceOnly
      ? "Saves only a source reference. Library stays unchanged."
      : "Saves the text on this device. Library stays unchanged.");
    assert.ok(await page.evaluate(select(i, ".result-actions") + ".getClientRects().length === 0"));
    assert.ok(await page.evaluate("document.activeElement === " + select(i, ".read-later-controls .text-button")));
    assert.ok(await page.evaluate(bar + ".scrollWidth <= " + bar + ".clientWidth && document.documentElement.scrollWidth <= innerWidth"));
    assert.ok(Math.abs(await page.evaluate("scrollY") - before) < 2, "opening a visible confirmation moved the reading position");
    if (!referenceOnly || width === 390) await shot(i, "read-later-" + (referenceOnly ? "reference" : layout) + "-" + width);
    for (const [key, code] of [["Tab", 9], ["Escape", 27]]) {
      for (const type of ["keyDown", "keyUp"]) {
        await page.send("Input.dispatchKeyEvent", { type, key, code: key, windowsVirtualKeyCode: code });
      }
      if (key === "Tab") assert.ok(await page.evaluate("document.activeElement === " + select(i, ".read-later-controls .primary-button")));
    }
    assert.ok(await page.evaluate("document.activeElement === " + read + " && !" + bar));
    if (width < 500 && !referenceOnly) {
      // The next action may start near the lower viewport edge with Back to top visible.
      await page.evaluate(select(5, ".memory-read-later-button") + ".scrollIntoView({block:'end',behavior:'instant'})");
      await frames();
      await click(5, ".memory-read-later-button");
      await frames();
      const controls = select(5, ".read-later-controls");
      assert.ok(await page.evaluate(`Array.from(${controls}.children).every(button => {
        const r = button.getBoundingClientRect();
        return r.height >= 44 && r.bottom <= innerHeight && r.right <= innerWidth - 56 &&
          document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2) === button;
      })`), "unobscured mobile controls " + width);
      await click(5, ".read-later-controls .text-button");
      assert.ok(await page.evaluate("document.activeElement === " + select(5, ".memory-read-later-button")));
    }
    assert.ok(!requests.some(x => x.endsWith("/read-later")));
  }
  if (matched) {
    for (const width of current && !source ? [1366,390] : [1366]) {
      await open(width);
      for (const [n,row] of cases.entries()) {
        const i = n+1;
        const name = "matched-" + n;
        await page.evaluate(cards+"["+i+"].scrollIntoView({block:'center',behavior:'instant'})");
        const more = select(i, ".source-layout-content .content-expander");
        if (source && await page.evaluate(more + "?.textContent === 'Show more'")) {
          await click(i, ".source-layout-content .content-expander");
        }
        const view = select(i,source ? ".source-layout-content" : ".item-layout-view");
        const answer = JSON.stringify(row.choices[row.correct].toLowerCase());
        await wait(view + ".innerText.toLowerCase().includes(" + answer + ")");
        if (current && !source) {
          const field = row.kind === "release" ? ".brief-facts dd.brief-exclusion" : ".brief-change strong";
          assert.equal(await page.evaluate(select(i,field)+".innerText"),row.choices[row.correct]);
        }
        await shot(i,source ? "source-"+name : !current ? "old-"+name : name+"-"+width);
      }
    }
    assert.ok(!requests.some(r=>r.includes("/analysis") || r.includes("/evaluate")));
    console.log("six matched transfer cases",version,layout);
  } else if (!current) await shot(0,"old-"+layout);
  if (!matched && ((current && source) || (!current && !source))) {
    // Same post on each screen. Expand collapsed text to give Source readers
    // the complete question and answer, even when comparing static captures.
    for (const [i,row] of cases.entries()) {
      const more = select(i, ".source-layout-content .content-expander");
      if (source && await page.evaluate(more + "?.textContent === 'Show more'")) {
        await click(i, ".source-layout-content .content-expander");
      }
      await shot(i, (source ? "source-" : "old-") + row.kind);
    }
  }
  if (!matched && current && !source) {
    for (const width of [1366,390,320]) {
      await open(width);
      for (const [i,row] of cases.entries()) {
        const host=select(i,"aku-brief");
        await page.evaluate(cards+"["+i+"].scrollIntoView({block:'center',behavior:'instant'})");
        await wait(host+"?.dataset.kind==="+JSON.stringify(row.kind));
        await frames();
        const visible = await page.evaluate(host+".innerText.toLowerCase()");
        for (const word of row.checks) assert.ok(visible.includes(word),row.kind+" "+word+" "+visible);
        assert.doesNotMatch(visible,/private claim|private reason|test topic link|private interpretation|96%|material update/);
        assert.ok(await page.evaluate("document.documentElement.scrollWidth<=innerWidth && "+host+".scrollWidth<="+host+".clientWidth+1"),"overflow "+row.kind+" "+width);
        if (i===0) {
          await wait(host+".innerText.includes('Separate offer')");
          assert.doesNotMatch(visible,/\$12,000/);
        }
        if (row.kind==="tutorial") {
          assert.deepEqual(await page.evaluate("Array.from("+host+".querySelectorAll('.brief-step-number'),n=>n.innerText)"), ["1","2","3"]);
        }
        if (row.kind==="release") {
          assert.equal(await page.evaluate(select(i, ".brief-facts dd.brief-exclusion")+".innerText"),"Shared attachments");
        }
        if (row.kind==="story") {
          assert.equal(await page.evaluate(select(i,".brief-change strong")+".innerText"),"25 minutes");
          assert.equal(await page.evaluate(select(i,".brief-change s")) ,null);
        }
        if (width < 500) {
          const right = await page.evaluate("Math.max(...Array.from("+cards+"["+i+"].querySelectorAll('.timeline-primary-actions :is(a,button)'),el=>el.getBoundingClientRect().right))");
          assert.ok(right <= width-56, "leave space for Back to top "+row.kind+" "+width+" "+right);
        }
        if (width!==320) await shot(i,row.kind+"-"+width);
      }
      await page.evaluate(cards+"[11].scrollIntoView({block:'center',behavior:'instant'})");
      await wait(select(11,"aku-brief") + "?.dataset.mode==='archive'");
      assert.ok(await page.evaluate(select(11,".presentation-toggle") + ".disabled"));
      await checkReadLater(1, width);
      await checkReadLater(11, width, true);
      console.log(width,"visible-only Brief, eight formats, no horizontal overflow, archived fallback passed");
    }
  }
  if (!matched && current && source) {
    await open();
    await shot(0,"new-source");
    await checkReadLater(1, 1366);
    for (const width of [390, 320]) {
      await open(width);
      await checkReadLater(1, width);
    }
    await open();
    const topics = ".brief-topic-toggle";
    const host=select(0,"aku-brief");
    await flip(0);
    await click(0,".brief-evidence summary");
    await wait(host+".innerText.includes('$12,000')");
    assert.equal(requests.filter(r=>r.includes("brief-topics")).length,0);
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link/);
    await click(0,topics);
    await wait(host+".innerText.includes('Test topic link')");
    await click(0,topics);
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link/);
    await page.evaluate("window.holdTopics=true");
    await click(0,topics);
    await wait("window.releaseTopics");
    await click(0,topics);
    await page.evaluate("window.releaseTopics();window.holdTopics=false");
    await frames();
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link/);
    await click(0,topics);
    await wait(host+".textContent.includes('Test topic link')");
    await page.evaluate("dispatchEvent(new Event('blur'))");
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link/);
    await click(0,topics);
    await wait(host+".textContent.includes('Test topic link')");
    await page.evaluate("dispatchEvent(new Event('brief-context-changed'))");
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link|\$12,000/);
    await flip(0);
    await flip(0);
    await wait(host+".textContent.includes('Separate offer')");
    assert.doesNotMatch(await page.evaluate(host+".textContent"),/Test topic link/);
    assert.equal(await page.evaluate(select(1,".presentation-toggle")+".textContent"),"Brief");
    await click(0,".brief-evidence summary");
    await click(0,".recommendation-why summary");
    const reason=await page.evaluate(select(0,".recommendation-why")+".innerText");
    assert.match(reason,/original selection reason is unavailable/);
    await click(0,".recommendation-why summary");
    console.log("grant distinction, privacy, revocation, late reply, one-card reopen and historical selection passed");

    await open();
    await flip(0);
    await wait(host+".textContent.includes('Separate offer')");
    const trigger=select(0,".investigate-post");
    await page.evaluate(trigger+".scrollIntoView({block:'center',behavior:'instant'})");
    const position=await page.evaluate(trigger+".getBoundingClientRect().top");
    await click(0,".investigate-post");
    await wait(selector("#discovery[open]") + "?.textContent.includes('Analyze once')");
    assert.ok(requests.some(x=>x==="POST /api/living-topics/discover"));
    assert.ok(!requests.some(x=>x.includes("/analysis")));
    assert.ok(await page.evaluate(selector("#discovery")+".textContent.includes('Review question')"));
    await page.evaluate(selector("#discover-advanced > summary")+".click()");
    const review = "Array.from(document.querySelectorAll('#discovery details > summary')).find(el=>el.textContent.startsWith('Review question'))";
    await wait(review + "?.getClientRects().length");
    await page.evaluate(review+".click()");
    await frames();
    assert.ok(!requests.some(x=>x.includes("/analysis")));
    assert.ok(await page.evaluate(review+".parentElement.open"));
    assert.doesNotMatch(await page.evaluate(selector("#discovery")+".innerText"),/Test topic link|Private claim|Private reason/);
    await page.evaluate(selector("#discover-end")+".click()");
    await wait("document.activeElement==="+trigger);
    await frames();
    assert.ok(Math.abs(await page.evaluate(trigger+".getBoundingClientRect().top")-position)<3);
    assert.equal(await page.evaluate(select(0,".presentation-toggle")+".textContent"),"Source");
    assert.ok(await page.evaluate(host+".textContent.includes('Separate offer')"));
    await flip(1);
    const read=".memory-read-later-button";
    await click(1,read);
    assert.ok(!requests.some(x=>x.endsWith("/read-later")));
    await click(1,".read-later-confirmation .primary-button");
    await wait(select(1,read)+".textContent==='Saved'");
    const announcement = select(1, ".timeline-memory-action-status");
    assert.ok(await page.evaluate(announcement + ".textContent === 'Saved for later.' && " + announcement + ".offsetWidth === 1"));
    await shot(1, "read-later-saved");
    assert.equal(requests.filter(x=>x.endsWith("/read-later")).length,1);
    await click(1,".timeline-value-button");
    await wait(selector(".timeline-value-dialog[open]"));
    await page.evaluate(selector(".timeline-value-dialog[open]")+".close()");
    await frames();
    assert.ok(!requests.some(x=>/POST .*\/(feedback|analysis|evaluate)$/.test(x)));
    console.log("local Investigate, analysis preview, return position, explicit Read later and Feedback passed");
    for (let i=0; i<6; i++) {
      await page.evaluate("window.readyFrame=0");
      await page.send("Page.reload", { ignoreCache:true });
      await wait("window.readyFrame && " + cards + ".length===12");
      await flip(0);
      await wait(host+".textContent.includes('Separate offer')");
    }
    console.log("six same-tab reloads retained the independent citation");
  }
  assert.deepEqual(errors,[]);
} finally {
  await browser.close();
}
