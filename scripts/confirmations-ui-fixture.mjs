// Exercise the actual UI modules. All mutations end at the synthetic API.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";

const [chromePath, root] = process.argv.slice(2);
const web = new URL("../internal/httpapi/web/", import.meta.url);
const index = await readFile(new URL("index.html", web), "utf8");
const server = createServer(async (req, res) => {
  if (req.url === "/") {
    res.setHeader("Content-Type", "text/html; charset=utf-8");
    return res.end('<!doctype html><link rel="stylesheet" href="/styles.css"><main class="shell"></main>');
  }
  if (req.url === "/index.html") return res.end(index);
  if (/^\/[a-z0-9-]+\.(js|css)$/.test(req.url)) {
    const asset = await readFile(new URL(req.url.slice(1), web)).catch(() => null);
    if (asset) {
      res.setHeader("Content-Type", req.url.endsWith("js") ? "text/javascript" : "text/css");
      return res.end(asset);
    }
  }
  res.writeHead(404).end();
});

async function exercise() {
  const { createLibraryUi } = await import("/library-ui.js");
  const { createAutoUpdateUi } = await import("/auto-update-ui.js");
  const { bindReaderRules } = await import("/reader-rules.js");
  const { createTimelineAiUi } = await import("/timeline-ai-ui.js");
  const $ = selector => document.querySelector(selector);
  const main = $("main");
  const template = document.createElement("template");
  template.innerHTML = await (await fetch("/index.html")).text();
  const writes = [];
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  const check = (ok, label) => { if (!ok) throw Error(label); };
  const api = async (path, options) => {
    if (options?.method) writes.push({ path, ...options });
    return { autoUpdate: { state: "idle" }, revision: 2,
      rules: options?.body?.rules || [{ topic: "reading", source: "all", direction: "more" }],
      id: "one", saved: false, done: true, kept: true, permanentKeep: true,
      released: true, retentionTier: "recall", removed: true, forgotten: true };
  };
  const deps = { $, api, sourceLabel: String, formatDate: String, safeSourceUrl: () => "",
    renderNativeReaderNotice() {}, setNoticeText() {}, showError(error) { throw error; } };
  async function verify(trigger, pattern, danger = false) {
    const start = writes.length;
    trigger.click();
    const panel = $(".action-confirmation");
    check(panel && panel.matches(":modal") === danger, "Wrong presentation " + pattern);
    check(document.activeElement === panel.querySelector("button"), "Cancel focus " + pattern);
    check(panel.scrollWidth <= panel.clientWidth && panel.getBoundingClientRect().right <= innerWidth + 1, "Overflow " + pattern);
    check(!panel.querySelector("img"), "Post markup executed");
    panel.querySelector("button").click();
    await tick();
    check(document.activeElement === trigger && !panel.isConnected && writes.length === start, "Cancel " + pattern);
    trigger.click();
    const yes = $(".action-confirmation button:last-child");
    yes.click();
    yes.click();
    await tick();
    check(writes.length === start + 1 && pattern.test(writes.at(-1).path), "Write " + pattern);
    check(!$(".action-confirmation"), "Stale confirmation " + pattern);
  }
  for (const action of ["keep", "done", "release", "remove", "forget"]) {
    const saved = ["keep", "done"].includes(action);
    const item = { id: "one", title: "<img> " + "x".repeat(800), fullContent: "local",
      retentionTier: "full_copy", source: "x", saved, permanentKeep: !saved };
    const library = { selectedItem: item, selectedId: item.id, activeTab: "saved", items: [item], storage: {} };
    main.replaceChildren(createLibraryUi({ ...deps, state: { library } }).buildLibraryDetail(item));
    const suffix = { keep: "/keep-in-library", done: "/done", release: "/release-full-copy",
      remove: "", forget: "/forget-permanently" }[action];
    await verify($(".library-detail-" + action), new RegExp("/one" + suffix + "$"), !saved);
    check(writes.at(-1).method === (action === "remove" ? "DELETE" : "POST"), "Method " + action);
    check(!library.mutationError && !library.selectedItem, "Library result " + action);
  }
  const state = { bootstrap: {}, expandedAIDetails: new Set(["test"]), expandedAIFeedbackOptions: new Set() };
  const auto = createAutoUpdateUi({ ...deps, state });
  for (const [id, handler, route] of [
    ["reset-auto-update-budget", auto.resetAutoUpdateBudget, /budget\/reset$/],
    ["confirm-x-capture-recovery", auto.confirmXCaptureRecovery, /x\/confirm-recovery$/],
    ["confirm-codex-usage-restored", auto.confirmCodexUsageRestored, /usage-limit\/restore$/],
    ["auto-update-timeline-settings", auto.handleAutoUpdateTimelineAction, /usage-limit\/restore$/],
  ]) {
    state.bootstrap.autoUpdate = { state: "usage_limit_paused", sourceCapturePause: { id: "p" } };
    const original = template.content.querySelector("#" + id);
    const row = original.closest(".settings-row, .auto-update-timeline-status").cloneNode(true);
    main.replaceChildren(row, template.content.querySelector("#provider-notice").cloneNode(true));
    const button = $("#" + id);
    row.classList.remove("hidden");
    button.classList.remove("hidden");
    button.onclick = handler;
    await verify(button, route);
  }
  main.replaceChildren(template.content.querySelector("#reader-rules").cloneNode(true));
  bindReaderRules(deps);
  $("#reader-rules").open = true;
  for (let n = 0; n < 30 && !$("[data-rules-list] button"); n++) await tick();
  await verify($("[data-rules-list] button:last-child"), /recommendation\/rules$/);
  check(writes.at(-1).body.rules.length === 0, "Rule removal");
  const ai = createTimelineAiUi({ ...deps, state, humanize: String, refreshTimeline() {} });
  main.replaceChildren(ai.buildAIDetectionControls({ id: "test", item: { author: "Demo" } }).details);
  const scope = $(".ai-feedback-fields select");
  const mark = $(".ai-feedback-decisions button:last-child");
  scope.value = "account";
  mark.click();
  scope.value = "post";
  $(".action-confirmation .primary-button").click();
  await tick();
  check(writes.length === 10, "Scope changed while waiting");
  scope.value = "account";
  await verify(mark, /test\/ai-feedback$/);
  check(writes.at(-1).body.targetType === "account", "Wrong classification scope");
  return writes.length;
}

await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
let browser;
try {
  browser = await launchChrome({ chromePath, profilePath: join(root, "profile") });
  console.log("Chrome PID", browser.pid, "profile", browser.profilePath);
  const page = await browser.createTemporaryPage();
  const errors = [];
  page.on(({ method, params }) => {
    if (method === "Page.javascriptDialogOpening") {
      errors.push("Native dialog");
      void page.send("Page.handleJavaScriptDialog", { accept: false });
    }
    if (method === "Runtime.exceptionThrown") errors.push(params.exceptionDetails.exception?.description);
  });
  await page.navigate("http://127.0.0.1:" + server.address().port + "/");
  for (const width of [1280, 360]) {
    await page.send("Emulation.setDeviceMetricsOverride", { width, height: 800, deviceScaleFactor: 1, mobile: false });
    assert.equal(await page.evaluate("(" + exercise + ")()", 10000), 11);
    await page.evaluate('document.querySelector(".ai-feedback-decisions button").click()');
    await page.send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
    assert.ok(await page.evaluate('!document.querySelector(".action-confirmation") && document.activeElement.matches(".ai-feedback-decisions button")'));
    await page.evaluate(`(async () => {
      const { askAction } = await import("/action-confirmation.js");
      const trigger = document.querySelector(".ai-feedback-decisions button");
      window.answer = askAction({ trigger, danger: true, title: "Remove?", detail: "Test", label: "Remove" });
    })()`);
    await page.send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
    assert.equal(await page.evaluate("window.answer", 2000), false);
    assert.ok(await page.evaluate('!document.querySelector("dialog:modal") && document.activeElement.matches(".ai-feedback-decisions button")'));
    assert.deepEqual(errors, []);
    console.log(width, "10 actions, both Codex controls, cancel, double click, scope change and Escape passed");
  }
  await page.close();
} finally {
  server.close();
  await browser?.close();
}
