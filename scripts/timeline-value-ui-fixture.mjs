// Synthetic Timeline and isolated trial profile, served by TestRetainedUIOfflineChrome.
import assert from "node:assert/strict";
import { join } from "node:path";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";

const [chromePath, root, , origin] = process.argv.slice(2);
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
const browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
console.error("Chrome PID", browser.pid, "profile", browser.profilePath);
try {
  const page = await browser.createTemporaryPage();
  const errors = [];
  page.on(event => {
    if (event.method === "Runtime.exceptionThrown") errors.push(event.params.exceptionDetails.exception?.description);
  });
  const trigger = "#result-items .timeline-value-button";
  const modal = ".timeline-value-dialog[open]";
  const choices = modal + " .value-choices:not([hidden]) button";
  const find = selector => "document.querySelector(" + JSON.stringify(selector) + ")";
  async function wait(expr) {
    for (let i = 0; i < 120; i++) {
      if (await page.evaluate("Boolean(" + expr + ")")) return;
      await new Promise(resolve => setTimeout(resolve, 40));
    }
    const state = await page.evaluate("document.body.innerText.slice(0,650)");
    throw Error(JSON.stringify({expr, errors, state}));
  }
  async function click(selector) {
    await wait(find(selector));
    const pos = await page.evaluate("(()=>{const el=" + find(selector) +
      "; el.scrollIntoView({block:'nearest',behavior:'instant'});const r=el.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}})()");
    for (const type of ["mousePressed", "mouseReleased"]) {
      await page.send("Input.dispatchMouseEvent", {type, button:"left", clickCount:1, ...pos});
    }
  }
  async function key(key, windowsVirtualKeyCode) {
    for (const type of ["keyDown","keyUp"]) await page.send("Input.dispatchKeyEvent", {type, key, code:key, windowsVirtualKeyCode});
  }
  for (const width of [1366, 390, 320]) {
    await page.send("Emulation.setDeviceMetricsOverride", {width, height:760, deviceScaleFactor:1, mobile:width<500});
    await page.navigate(origin);
    await wait(find(trigger));
    const menu = "#result-items .post-screenshot-menu-button";
    const options = "#result-items .post-screenshot-menu-list:not([hidden]) .new-feedback-options";
    await click(menu);
    await click(options + " summary");
    for (const label of ["More like this", "Less like this"]) {
      const button = find(options + ' button[aria-label="' + label + '"]');
      await wait(button + "?.getClientRects().length");
    }
    await key("Escape", 27);
    await wait("!" + find(options));
    await page.evaluate(find(trigger) + ".scrollIntoView({block:'center',behavior:'instant'})");
    const start = await page.evaluate("scrollY");
    await click(trigger);
    await wait(find(choices));
    assert.equal(await page.evaluate("document.activeElement.textContent"), "Valuable");
    await key("Escape", 27);
    await wait("!" + find(modal));
    assert.equal(await page.evaluate("document.activeElement===" + find(trigger)), true);
    await click(trigger);
    await click(choices + ":nth-child(2)");
    await wait(find(modal + " .value-refine textarea"));
    await click(modal + " .value-refine button:last-child");
    await wait(find(modal + " .value-refine button[aria-pressed=true]"));
    assert.equal(await page.evaluate("(()=>{const d=" + find(modal) + ";return d.scrollWidth<=d.clientWidth && d.getBoundingClientRect().right<=innerWidth})()"), true);
    await click(modal + " header button");
    await wait("!" + find(modal));
    assert.equal(await page.evaluate("scrollY"), start);
    await click(trigger);
    const undo = modal + " .feedback-actions > button:not([hidden])";
    await wait(find(modal + " [role=status]") + "?.textContent.includes('Interesting discovery recorded')");
    await click(undo);
    await wait(find(choices));
    await key("Escape", 27);
    await wait("!" + find(modal));
    assert.equal(await page.evaluate("scrollY"), start);
    assert.equal(await page.evaluate(find(trigger) + ".classList.contains('selected')"), false);
    console.log(width, "feedback, topic refinement, focus, scroll and undo passed");
  }
  // Simulate a lost response after the fixture has already committed a vote.
  await page.evaluate(`(()=>{
    const request = window.fetch;
    window.voteIds = [];
    window.fetch = async (url, init) => {
      const res = await request(url, init);
      if (init?.method === 'POST' && String(url).includes('personal-value-trial')) {
        window.voteIds.push(JSON.parse(init.body).id);
        if (window.voteIds.length === 1 && res.ok) throw Error('Lost acknowledgement');
      }
      return res;
    };
    return true;
  })()`);
  await click(trigger);
  await click(choices + ":nth-child(3)");
  await wait(find(modal + " [role=status]") + "?.textContent.includes('Could not save')");
  await click(modal + " .feedback-actions > button:last-of-type");
  await wait(find(modal + " [role=status]") + "?.textContent.includes('Not useful recorded')");
  assert.equal(await page.evaluate("voteIds.length===2 && voteIds[0]===voteIds[1]"), true);
  await click(modal + " .feedback-actions > button:not([hidden])");
  await wait(find(choices));
  await key("Escape", 27);
  await wait("!" + find(modal));
  await click(trigger);
  await click(modal + " .value-manage");
  await wait(find("#personal-value-trial") + "?.open && " + find("#personal-value-trial [data-trial-open]") + "?.getClientRects().length");
  assert.deepEqual(errors, []);
  console.log("More/Less access, retry after commit and settings navigation passed");
} finally {
  await browser.close();
}
