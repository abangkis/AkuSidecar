// The capture worker intentionally pauses media. Use the headless playback
// fixture with a fresh profile, local synthetic posts and a silent canvas stream.
import assert from "node:assert/strict";
import { realpath } from "node:fs/promises";
import { setTimeout as delay } from "node:timers/promises";
import { launchFixtureChrome } from "./auth-session-fixture/chrome.mjs";

const [chromePath, root, , origin] = process.argv.slice(2);
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);

async function exercise() {
  const card = document.querySelectorAll("#result-items .reading-post")[1];
  const trigger = card.querySelector(".memory-read-later-button");
  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d");
  const video = document.createElement("video");
  video.muted = true;
  video.playsInline = true;
  video.controls = true;
  card.querySelector(".source-layout-card").append(video);
  video.scrollIntoView({ block: "center", behavior: "instant" });
  video.srcObject = canvas.captureStream(15);
  let pauses = 0;
  video.onpause = () => pauses++;
  function draw(time) {
    if (!video.isConnected) return;
    ctx.fillStyle = "#20342b";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = "#b7f26c";
    ctx.fillRect(Math.floor(time / 12) % canvas.width, 0, 4, canvas.height);
    requestAnimationFrame(draw);
  }
  requestAnimationFrame(draw);
  async function progress(stage, ready = () => true) {
    const start = video.currentTime;
    const deadline = performance.now() + 1500;
    while (performance.now() < deadline) {
      await new Promise(requestAnimationFrame);
      if (!video.isConnected || video.paused || pauses) throw Error("interrupted at " + stage);
      if (ready() && video.currentTime - start >= 0.25) return video.currentTime;
    }
    throw Error("no playback progress at " + stage);
  }
  try {
    await video.play();
    const before = await progress("start");
    trigger.click();
    const during = await progress("confirmation");
    card.querySelector(".read-later-controls .text-button").click();
    const cancelled = await progress("cancel", () => document.activeElement === trigger);
    trigger.click();
    card.querySelector(".read-later-controls .primary-button").click();
    const saved = await progress("save", () => trigger.textContent === "Saved");
    return { before, during, cancelled, saved, pauses };
  } finally {
    video.srcObject.getTracks().forEach(track => track.stop());
    video.remove();
  }
}

const chrome = await launchFixtureChrome(await realpath(chromePath), await realpath(root), "collector");
console.error("Chrome PID", chrome.pid, "profile", chrome.profile);
try {
  const { browserContextId } = await chrome.send("Target.createBrowserContext");
  const page = await chrome.page(origin, browserContextId);
  await chrome.send("Target.activateTarget", { targetId: page.targetId });
  const ready = 'document.querySelectorAll("#result-items .reading-post").length === 12';
  for (let i = 0; i < 100 && !await page.evaluate(ready); i++) await delay(40);
  assert.ok(await page.evaluate(ready), "Timeline not ready");
  const result = await page.evaluate(`(${exercise})().catch(error => ({error: error.message}))`);
  assert.equal(result.error, undefined);
  assert.equal(result.pauses, 0);
  console.log("Read later playback in seconds", result);
} finally {
  await chrome.close();
}
