// Exercise the review mechanics. Automated clicks are never a reader sample.
import assert from "node:assert/strict";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { writeFile } from "node:fs/promises";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";
import { createReview } from "./brief-review.mjs";

const [chromePath, root, output, sample] = process.argv.slice(2);
const matched = sample==="matched";
const count = matched ? 6 : 8;
const { html } = await createReview(output,matched);
const file = join(root, "review.html");
await writeFile(file, html, {flag:"wx"});
const browser = await launchChrome({ chromePath, profilePath:join(root,"profile") });
console.error("Chrome PID", browser.pid, "profile", browser.profilePath);
try {
  const page = await browser.createTemporaryPage();
  const issues = [];
  page.on(({method,params})=>{
    if (method==="Runtime.exceptionThrown") issues.push(params.exceptionDetails.text);
    if (method==="Network.requestWillBeSent" && /^https?:/.test(params.request.url)) issues.push("external request");
  });
  const frames = () => page.evaluate("new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(true))))");
  async function shot(name) {
    await frames();
    const { data } = await page.send("Page.captureScreenshot",{format:"png"});
    await writeFile(join(output,(matched ? "matched-" : "")+name+".png"),Buffer.from(data,"base64"));
  }
  const width = async w => {
    await page.send("Emulation.setDeviceMetricsOverride", {width:w, height:910, deviceScaleFactor:1, mobile:w<500});
  };
  async function checkWidth() {
    assert.ok(await page.evaluate("document.documentElement.scrollWidth<=innerWidth"),"horizontal overflow");
  }
  await width(1536);
  await page.navigate(pathToFileURL(file).href);
  for (let i=0; i<150 && !await page.evaluate("!!document.querySelector('#cases button')");i++) {
    await new Promise(resolve=>setTimeout(resolve,20));
  }
  assert.deepEqual(issues,[]);
  assert.equal(await page.evaluate("document.querySelectorAll('#cases button').length"),count);
  await shot("study-start");
  await page.evaluate("byId('start').click()");
  if (matched) assert.ok(await page.evaluate("new Set(session.order.map(r=>shots[r.post].kind+r.format)).size===6"));
  for (let n=0;n<count;n++) {
    if (n) await page.evaluate("byId('resume').click()");
    for (let i=0;i<15 && !await page.evaluate("session.start>0");i++) await frames();
    await checkWidth();
    assert.ok(await page.evaluate("session.start>0 && byId('stimulus').naturalWidth>0"));
    if (n===0) await shot("study-question");
    await page.evaluate(`(() => {
      const c=shots[session.order[session.rows.length].post];
      Array.from(byId("choices").children).find(b=>b.textContent.slice(1)===c.choices[c.correct]).click();
    })()`);
  }
  assert.ok(await page.evaluate("byId('outcome').innerText.startsWith('"+count+" dari "+count+"')"));
  assert.deepEqual(await page.evaluate("Array.from(byId('results').rows,r=>r.cells[1].textContent).sort()"),
    matched ? ["2 / 2","2 / 2","2 / 2"] : ["2 / 2","3 / 3","3 / 3"]);
  await page.evaluate("byId('gallery').click()");
  for (const w of [1536,390]) {
    await width(w);
    await page.evaluate("navigate('compare')");
    for (let i=0;i<count;i++) {
      await page.evaluate("byId('cases').children["+i+"].click()");
      await page.evaluate("Promise.all([...document.querySelectorAll('#screens img')].map(el=>el.decode())).then(()=>true)");
      await checkWidth();
      if (w>500 && [0,3,7].includes(i)) await shot("compare-"+i);
      await page.evaluate("byId('mobile').click();byId('large').decode().then(()=>true)");
      assert.equal(await page.evaluate("byId('zoom').open"),true);
      await checkWidth();
      await page.evaluate("byId('close').click()");
    }
    await page.evaluate("navigate('performance')");
    await checkWidth();
    assert.equal(await page.evaluate("byId('loads').rows.length"),4);
    if (w>500) await shot("study-metrics");
    await page.evaluate("navigate('read')");
    await checkWidth();
  }
  await page.evaluate("byId('reset').click()");
  await frames();
  await checkWidth();
  await page.evaluate("byId('stop').click()");
  assert.ok(await page.evaluate("!session && !byId('intro').hidden && !localStorage.length && !sessionStorage.length"));
  assert.deepEqual(issues,[]);
  console.log("Offline gallery, desktop and mobile,", count,"synthetic answer keys, score, zoom, no network or storage passed");
} finally {
  await browser.close();
}
