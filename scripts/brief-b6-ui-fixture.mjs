// Synthetic app and reading exercise only, under the shared Go process owner.
import assert from "node:assert/strict";
import { writeFile } from "node:fs/promises";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";
import { createStudy, schedule, studyRows } from "./brief-b6.mjs";

const [chromePath, root, artifacts, origin] = process.argv.slice(2);
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
const browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
console.error("Chrome PID", browser.pid, "profile", browser.profilePath);
try {
  const page = await browser.createTemporaryPage();
  const errors = [];
  page.on(({method, params}) => {
    if (method === "Runtime.exceptionThrown") errors.push(params.exceptionDetails?.exception?.description);
    if (method === "Page.javascriptDialogOpening" || method === "Fetch.authRequired" || method.startsWith("WebAuthn.")) {
      errors.push("Unexpected dialog");
      void browser.close();
    }
    if (method === "Network.requestWillBeSent" && /^https?:/.test(params.request.url) &&
        new URL(params.request.url).origin !== origin) errors.push("Unexpected external request");
  });
  const read = expr => page.evaluate(expr);
  const click = selector => read("document.querySelector(" + JSON.stringify(selector) + ").click()");
  async function until(expr) {
    for (let i=0; i<120; i++) {
      assert.deepEqual(errors, []);
      if (await read(expr)) return;
      await new Promise(resolve => setTimeout(resolve, 40));
    }
    throw Error(expr + " " + await read("document.body.innerText.slice(0,700)"));
  }
  async function shot(name, selector, index = 0) {
    // Chrome hides scrollbars when capturing outside the viewport. Match
    // that geometry before clipping the centered card.
    if (selector) await page.send("Emulation.setScrollbarsHidden", {hidden:true});
    await read("new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(true))))");
    const clip = selector && await read("(()=>{ const r = document.querySelectorAll("+JSON.stringify(selector)+")["+index+"].getBoundingClientRect(); return {x:r.left+scrollX, y:r.top+scrollY, width:r.width, height:r.height, scale:1}; })()");
    const { data } = await page.send("Page.captureScreenshot", { format: "png", clip, captureBeyondViewport: !!clip });
    if (selector) await page.send("Emulation.setScrollbarsHidden", {hidden:false});
    await writeFile(join(artifacts, name+".png"), Buffer.from(data, "base64"));
  }
  const resize = width => page.send("Emulation.setDeviceMetricsOverride", {width,height:870,deviceScaleFactor:1,mobile:width<500});
  const cards = "#result-items .reading-post";
  const toggle = cards+" .presentation-toggle";
  const brief = "document.querySelector('#result-items .reading-post aku-brief')?.innerText";
  async function save(layout) {
    await click("#settings-view-button");
    await until("document.querySelector('#default-presentation').getClientRects().length > 0");
    const info = await read("document.querySelector('label[for=default-presentation]').innerText");
    assert.match(info,/no extra AI tokens/);
    if (layout === "brief") await shot("settings");
    await read("(()=>{const s=document.querySelector('#default-presentation'); s.value='"+layout+"'; s.dispatchEvent(new Event('change',{bubbles:true}));})()");
    await until("!document.querySelector('#save-runtime-settings').disabled");
    await click("#save-runtime-settings");
    await until("document.querySelector('#runtime-settings-status').textContent.startsWith('Saved') && document.querySelector('#save-runtime-settings').disabled");
    await click("#session-view-button");
  }
  await resize(1366);
  await page.navigate(origin);
  await until("document.querySelectorAll('#result-items .reading-post').length===6");
  await shot("source-card",cards);
  await click(toggle);
  await until(brief+"?.length > 0");
  const baseline = await read(brief);
  assert.doesNotMatch(baseline, /AI-assisted/);
  assert.match(baseline,/six regions/);
  assert.match(baseline,/Requirement/);
  assert.match(baseline,/require a phone on Wi-Fi/);
  await shot("brief-desktop",cards);
  await click(toggle);
  await save("brief");
  await until(brief+"?.includes('six regions')");
  const enhanced = await read(brief);
  assert.match(enhanced,/six regions/);
  assert.match(enhanced,/require a phone on Wi-Fi/);
  assert.equal(enhanced,baseline);
  assert.equal(await read("document.querySelector('.brief-paired .brief-lead').textContent"),"The watch can store six regions.");
  const focusSummary = "document.querySelector('#result-items .reading-post aku-brief summary').focus()";
  const enter = async () => {
    for (const type of ["keyDown","keyUp"]) {
      await page.send("Input.dispatchKeyEvent",{type,key:"Enter",code:"Enter",windowsVirtualKeyCode:13,
        text:type==="keyDown"?"\r":""});
    }
  };
  await read(focusSummary);
  assert.ok(await read("document.activeElement.matches('aku-brief summary')"),"evidence summary must have focus");
  await enter();
  await until("document.querySelector('#result-items aku-brief details').open");
  assert.equal(await read("document.querySelector('#result-items .brief-origin').textContent"), "The watch can store six regions.");
  assert.equal(await read("document.querySelector('#result-items .brief-restriction').textContent"), "Downloads require a phone on Wi-Fi.");
  await shot("evidence-desktop",cards);
  await enter();
  await until("!document.querySelector('#result-items aku-brief details').open");
  await click(toggle);
  await click(toggle);
  assert.equal(await read(brief),enhanced);
  const card = i => "document.querySelectorAll('#result-items .reading-post')["+i+"]";
  const center = i => read(card(i)+".scrollIntoView({block:'center',behavior:'instant'})");
  await center(1);
  await until(card(1)+".querySelector('.brief-lead')?.textContent==='Bedeng tinggi unggul.'");
  assert.match(await read(card(1)+".querySelector('.brief-limit').textContent"),/tanah liat/);
  await shot("research-desktop",cards,1);
  await center(2);
  await until(card(2)+".querySelector('aku-brief summary') !== null");
  await read(card(2)+".querySelector('aku-brief summary').click()");
  await until(card(2)+".querySelector('.brief-jump') !== null");
  assert.equal(await read(card(2)+".querySelector('blockquote').textContent.endsWith('Key <sample> & end.')"),true);
  await read(card(2)+".querySelector('.brief-jump').click()");
  assert.ok(await read("document.activeElement.matches('mark')"));
  await read(card(2)+".querySelector('aku-brief summary').click()");
  async function examples(width) {
    for (const [i, name, claim] of [[3,"story","Saya lebih mudah berkonsentrasi."],
      [4,"offer","Biaya penginapan ditanggung panitia."],[5,"plain","The community library tested a new system for volunteers shelving donated books."]]) {
      await center(i);
      await until(card(i)+".querySelector('.brief-lead')?.textContent==="+JSON.stringify(claim));
      assert.ok(await read(card(i)+".querySelector('aku-brief .brief-body').scrollWidth<="+card(i)+".querySelector('aku-brief .brief-body').clientWidth+1"));
      if (i<5) assert.ok(await read(card(i)+".querySelector('.brief-limit').textContent.includes('hanya')"));
      await shot(name+"-"+width,cards,i);
      if (i===5) {
        const button = card(i)+".querySelector('.brief-omission button')";
        const middle = card(i)+".querySelector('.brief-omission p')";
        assert.equal(await read(button+".getAttribute('aria-expanded')"),"false");
        assert.ok(await read(middle+".getClientRects().length===0"));
        await read(button+".focus()");
        await enter();
        await until(button+".getAttribute('aria-expanded')==='true'");
        assert.equal(await read(middle+".textContent"), "The schedule was printed on recycled paper.");
        assert.ok(await read(middle+".getClientRects().length>0"));
        assert.ok(await read("document.activeElement==="+button));
        assert.ok(await read("document.documentElement.scrollWidth<=innerWidth"));
        await shot(name+"-expanded-"+width,cards,i);
        await enter();
        await until(button+".getAttribute('aria-expanded')==='false'");
        assert.ok(await read(middle+".getClientRects().length===0"));
      }
      await read(card(i)+".querySelector('aku-brief summary').click()");
      assert.equal(await read(card(i)+".querySelectorAll('.brief-evidence mark').length"),2);
      if (i===5) assert.ok(await read(card(i)+".querySelector('blockquote').textContent.includes('printed on recycled paper')"));
      if (width==="desktop") await shot(name+"-evidence",cards,i);
      await read(card(i)+".querySelector('aku-brief summary').click()");
    }
  }
  await examples("desktop");
  for (const width of [390,320]) {
    await resize(width);
    await center(0);
    await until(brief+"?.includes('six regions')");
    await shot("brief-"+width,cards);
    await center(1);
    await shot("research-"+width,cards,1);
    await examples(width);
    assert.ok(await read("document.documentElement.scrollWidth<=innerWidth"));
    assert.ok(await read("Array.from(document.querySelectorAll('aku-brief .brief-body')).every(el=>el.scrollWidth<=el.clientWidth+1)"));
  }
  await resize(1366);
  await center(0);
  await save("source");
  await until("!!document.querySelector('#result-items .source-layout-card:not(.hidden)')");
  await click(toggle);
  assert.equal(await read(brief),baseline);
  const rows = await studyRows();
  const file = join(root, "study.html");
  await writeFile(file, await createStudy(rows), {flag:"wx"});
  for (const [rotation,width] of [1366,320].entries()) {
    await resize(width);
    await page.navigate(pathToFileURL(file).href+"?group="+rotation);
    await until("!!document.getElementById('start')");
    await read("document.querySelector('#rotation').value='"+rotation+"'");
    await click("#start");
    for (const [i, trial] of schedule(rows, rotation).entries()) {
      assert.equal(await read("document.getElementById('lead').textContent"), trial.view.title);
      assert.ok(await read("document.documentElement.scrollWidth<=innerWidth"));
      if (i===0) await shot("exercise-"+width);
      if (i===0) await click("#source summary");
      await click("#choices button:nth-child("+(trial.correct+1)+")");
      await click("#choices button:nth-child(2)");
    }
    assert.equal(await read("document.querySelectorAll('#scores tr').length"),2);
    assert.ok(await read("document.querySelector('#effort').textContent.includes('10 moderate')"));
    assert.ok(await read("document.documentElement.scrollWidth<=innerWidth"));
    assert.equal(await read("JSON.parse(document.getElementById('record').textContent).results.filter(s=>s.correct && s.effort===2).length"),20);
  }
  assert.deepEqual(errors,[]);
  console.log("Both defaults, keyboard evidence, local jump, reopening and 40 synthetic trials passed.");
} finally {
  await browser.close();
}
