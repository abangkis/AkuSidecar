import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";

const app = readFrontendAppSource();
const index = fs.readFileSync(new URL("../internal/httpapi/web/index.html", import.meta.url), "utf8");
const state = fs.readFileSync(new URL("../internal/httpapi/web/timeline-content-context-state.js", import.meta.url), "utf8");
const styles = fs.readFileSync(new URL("../internal/httpapi/web/styles.css", import.meta.url), "utf8");
const ui = fs.readFileSync(new URL("../internal/httpapi/web/timeline-content-context-ui.js", import.meta.url), "utf8");

test("Timeline Content Context is explicit, lazy, bounded, and accessible", () => {
  for (const marker of [
    "timeline-content-context-state.js",
    "timeline-content-context-drawer",
    "timeline-content-context-close",
    "timeline-content-context-expand",
    "openTimelineContentContext",
    "closeTimelineContentContextDrawer",
    "handleTimelineContentContextScroll",
    "syncTimelineContentContextTabs",
    "observeTimelineContentContextAnchor",
    "contentContextRailPlacement",
    "contentContextDrawerHeightLimits",
    "contentContextCanExpand",
    "contentContextTabFits",
    "contentContextPostPassedReadingExitLine",
    "contentContextShouldCloseOnScroll",
    "selectContentContextViewportID",
    "contentContextUpScrollMode",
    "backToTopHorizontalPosition",
    "backToTopBoundaryBottom",
    "Loading captured and local context",
    "No related local context found.",
    "timeline-content-context-reason",
    "timeline-content-context-feedback",
    "renderTimelineContentContextTopicInsight",
    "Current Living Topic understanding",
    "topicInsights",
    "submitTimelineContentContextFeedback",
    "buildTimelineContentContextFeedbackPath",
    "buildContentContextFeedbackUndoPath",
    "Marked not relevant",
    "Undo",
    "buildTimelineContentContextPath(entry.id)",
  ]) assert.match(app, new RegExp(marker.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")), `app missing ${marker}`);
  assert.match(ui, /timeline-content-context-tab/);
  assert.match(ui, /Related context/);
  assert.match(app, /Current supported understanding/);
  assert.match(app, /function openTimelineContentContext\([\s\S]*?const pending = beginTimelineContentContextLookup\([\s\S]*?revealTimelineContentContextDrawer/);
  assert.doesNotMatch(app, /current\?\.status === "success" \|\| current\?\.status === "loading"/);
  assert.match(app, /insight\?\.evidenceAsOf \? `evidence through/);
  assert.match(app, /claim\?\.temporalStatus === "current"/);
  assert.match(state, /CONTENT_CONTEXT_DEFAULT_LIMIT = 3/);
  assert.match(state, /CONTENT_CONTEXT_MAX_LIMIT = 5/);
  assert.match(state, /function backToTopBoundaryBottom/);
  assert.match(state, /function contentContextTabFits/);
  assert.match(state, /CONTENT_CONTEXT_READING_EXIT_RATIO = 0\.2/);
  assert.match(state, /function contentContextPostPassedReadingExitLine/);
  // This retained helper belongs to the state module, not an unused app import.
  assert.match(state, /function contentContextPostPassedViewportBottom/);
  assert.match(state, /function contentContextShouldCloseOnScroll/);
  assert.match(state, /function contentContextDrawerHeightLimits/);
  assert.match(state, /function contentContextCanExpand/);
  assert.match(state, /function selectContentContextViewportID/);
  assert.match(index, /id="content-context-up-scroll-mode"/);
  assert.doesNotMatch(index, /id="timeline-content-context-tab"/);
  assert.match(app, /function buildTimelineContentContextAnchor/);
  assert.match(app, /const viewportWidth = document\.documentElement\.clientWidth \|\| window\.innerWidth;/);
  assert.match(app, /const safeRightBoundary = viewportWidth - 16;/);
  assert.match(app, /--timeline-content-context-document-left", `\$\{window\.scrollX \+ postRect\.right\}px`/);
  assert.match(app, /--timeline-content-context-document-top", `\$\{window\.scrollY \+ postRect\.top\}px`/);
  assert.match(app, /--timeline-content-context-width", `\$\{width\}px`/);
  assert.match(app, /tab\.dataset\.timelineContentContextId = entry\.id/);
  assert.match(app, /id === visibleID/);
  assert.match(app, /timelineContentContextViewportID/);
  assert.match(ui, /tab\.setAttribute\("aria-controls", "timeline-content-context-drawer"\)/);
  assert.doesNotMatch(index, /Find related context/);
  assert.match(styles, /\.timeline-content-context/);
  assert.match(styles, /\.timeline-content-context-match\.is-feedback-not-relevant/);
  assert.match(styles, /\.timeline-content-context-feedback/);
  assert.match(styles, /\.timeline-content-context-topic-insight/);
  assert.match(styles, /\.timeline-content-context-expand-actions/);
  assert.match(styles, /\.timeline-content-context-tab/);
  assert.match(styles, /\.timeline-content-context-anchor \{[^}]*position: relative/);
  assert.match(styles, /\.timeline-content-context-tab \{[^}]*border-left: 0;[^}]*border-radius: 0 11px 11px 0;[^}]*writing-mode: vertical-rl/);
  assert.match(styles, /\.timeline-content-context-tab \{[^}]*top: 0;/);
  assert.doesNotMatch(styles, /\.timeline-content-context-tab(?:\.is-visible|\.is-retracting)? \{[^}]*rotate\(180deg\)/);
  assert.match(styles, /\.timeline-side-pane-toggle \{[^}]*rotate\(180deg\)/);
  assert.match(styles, /\.timeline-content-context-drawer\.is-rail \{[^}]*position: absolute;[^}]*right: auto;[^}]*bottom: auto;[^}]*left: var\(--timeline-content-context-document-left[^}]*border-left: 0;[^}]*border-radius: 0 16px 16px 0;/);
  assert.match(styles, /\.timeline-content-context-drawer/);
  assert.match(styles, /prefers-reduced-motion/);
  assert.doesNotMatch(styles, /\.timeline-content-context-drawer[^}]*transition:[^}]*\btop\b/i);
  assert.doesNotMatch(app, /timeline-content-context-panel/);
  assert.doesNotMatch(app, /Find related context/);
  assert.match(app, /const item = buildTimelineItem\(entry, \{ contentContext: false \}\)/);
  assert.match(app, /if \(expanded && state\.timelineContentContextActiveID === entry\.id\)[\s\S]*closeTimelineContentContextDrawer\(\{ clearActive: true, focusTrigger: false \}\)/);
  assert.match(app, /report\.classList\.toggle\("hidden", expanded\)/);
  assert.match(app, /function timelineContentContextObstacles\([\s\S]*timelineContentContextDrawerOpen[\s\S]*obstacles\.push\(drawer\.getBoundingClientRect\(\)\)/);
  assert.match(app, /scheduleTimelineContentContextPosition\(\);\r?\n  scheduleBackToTop\(\);/);
  assert.match(app, /syncTimelineContentContextTabs\(\);\r?\n  scheduleBackToTop\(\);/);
  assert.match(app, /function syncBackToTopNow\(\)[\s\S]*measureTimelineContentContextTabs\(\)[\s\S]*syncBackToTopPosition\(top, measurements\);[\s\S]*syncTimelineContentContextTabs\(measurements\);/);
  assert.match(app, /container\.append\(rendered\);\s+if \(!visibility\.isHidden\(member\.entry\.id\)\) observeTimelineItem\(rendered, member\.entry\.id\);\s+previousMemberID = member\.entry\.id;\s+\}\s+\}\s+syncTimelineContentContextTabs\(\);/);
  assert.doesNotMatch(app, /function handleTimelineContentContextScroll\(\)[\s\S]*?scheduleTimelineContentContextPosition\(\)/);
  assert.match(app, /function handleTimelineContentContextScroll\(\)[\s\S]*?contentContextPostPassedReadingExitLine/);
  assert.match(app, /contentContextShouldCloseOnScroll/);
  assert.match(app, /contentContextUpScrollMode/);
  assert.match(app, /function handleTimelineContentContextScroll\(\)[\s\S]*?closeTimelineContentContextDrawer\(\{[\s\S]*?clearActive: true/);
  assert.doesNotMatch(app, /Math\.min\(postRect\.height, window\.innerHeight - 32\)/);
  assert.doesNotMatch(app, /function handleTimelineContentContextScroll\(\)[\s\S]*?revealTimelineContentContextDrawer\(/);
  assert.doesNotMatch(app, /api\([^)]*content-context[^)]*,\s*\{\s*method:\s*["']POST/i);
  assert.match(app, /body:\s*\{ memoryItemId: memoryItemID, verdict \}/);
  // Closing always drops the revocable projection, including clean results.
  assert.match(app, /state.timelineContentContext.delete\(activeID\)/);
  assert.match(app, /localRequest\?\.abort\(\)/);
  assert.match(app, /dismissed.map/);
  assert.match(app, /Collapse context/);
  assert.match(app, /hasOverflow/);
  assert.match(app, /timelineContentContextAnchorResizeObserver = new ResizeObserver/);
  assert.match(app, /timelineContentContextAnchorResizeObserver\.disconnect\(\)/);
  assert.match(app, /observeTimelineContentContextAnchor\(anchor\);/);
  assert.match(app, /observeTimelineContentContextAnchor\(null\);/);
});
