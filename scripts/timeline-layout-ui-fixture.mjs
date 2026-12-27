// Two independent synthetic posts, served by TestRetainedUIOfflineChrome.
import assert from "node:assert/strict";
import { join } from "node:path";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";

const [chromePath, root, , origin, initial] = process.argv.slice(2);
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
const browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
console.error("Chrome PID", browser.pid, "profile", browser.profilePath);
try {
  const page = await browser.createTemporaryPage();
  const errors = [];
  page.on(event => {
    if (event.method === "Runtime.exceptionThrown") errors.push(event.params.exceptionDetails.text);
  });
  const cards = 'document.querySelectorAll("#result-items .reading-post")';
  const button = cards + '[0].querySelector(".presentation-toggle")';
  const other = initial === "source" ? "brief" : "source";
  for (const width of [1366, 390, 320]) {
    await page.send("Emulation.setDeviceMetricsOverride", { width, height: 800, deviceScaleFactor: 1, mobile: width < 500 });
    await page.navigate(origin);
    for (let i = 0; i < 100 && !await page.evaluate(cards + ".length === 2"); i++) {
      await new Promise(resolve => setTimeout(resolve, 40));
    }
    if (await page.evaluate(cards + ".length !== 2")) {
      throw Error(await page.evaluate("document.body.innerText.slice(0,750)"));
    }
    for (const [step, layout] of [initial, other, initial].entries()) {
      const state = await page.evaluate(`Array.from(${cards}, card => {
        const toggle = card.querySelector(".presentation-toggle");
        const source = card.querySelector(".source-layout-card").getClientRects().length > 0;
        const brief = card.querySelector(".item-layout-view").getClientRects().length > 0;
        const header = card.querySelector(source ? ".source-layout-card > header" : ".item-presentation-toolbar");
        const menu = toggle.nextElementSibling?.querySelector(".post-screenshot-menu-button");
        const why = header.querySelector(".recommendation-why");
        const row = toggle.getBoundingClientRect();
        const onRow = el => el && el.getBoundingClientRect().top < row.bottom &&
          el.getBoundingClientRect().bottom > row.top;
        return {
          view: source === brief ? "invalid" : source ? "source" : "brief",
          label: toggle.textContent,
          direct: header.contains(toggle) && row.width > 0 && !toggle.disabled &&
            onRow(menu) && (!source || onRow(why)) &&
            menu?.getAttribute("aria-expanded") === "false" && card.querySelectorAll(".presentation-toggle").length === 1
        };
      })`);
      assert.deepEqual(state, [layout, initial].map(view => ({
        view, label: view === "source" ? "Brief" : "Source", direct: true
      })), JSON.stringify({ width, step, state, errors }));
      assert.ok(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"));
      if (step > 0) assert.ok(await page.evaluate("document.activeElement === " + button));
      if (step === 0) {
        const point = await page.evaluate(`(() => {
          const el = ${button};
          el.scrollIntoView({block:"center", behavior:"instant"});
          const r = el.getBoundingClientRect();
          return {x:r.x + r.width / 2, y:r.y + r.height / 2};
        })()`);
        for (const type of ["mousePressed", "mouseReleased"]) {
          await page.send("Input.dispatchMouseEvent", {type, button:"left", clickCount:1, ...point});
        }
      } else if (step === 1) {
        for (const type of ["keyDown", "keyUp"]) {
          await page.send("Input.dispatchKeyEvent", {type, key:"Enter", code:"Enter", windowsVirtualKeyCode:13,
            text: type === "keyDown" ? "\r" : ""});
        }
      }
    }
    console.log(width, initial, "per-post layout, focus and keyboard return passed");
  }
  assert.deepEqual(errors, []);
} finally {
  await browser.close();
}
