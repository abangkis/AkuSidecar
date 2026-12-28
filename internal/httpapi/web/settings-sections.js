// Each editable runtime setting belongs to exactly one category. Keep derived
// capture limits with their inputs so a partial save cannot mix two profiles.
export const sectionFields = {
  reading: ["defaultPresentation", "streamWidth", "singleImageFit", "postFreshnessStyle",
    "contentContextUpScrollMode", "linkedInCommentMode", "timelineBatchGapPx", "timelineBoundaryCueMode", "timelineBoundaryReturnMs"],
  recommendations: ["preferenceEligibilityMode", "calibrationEnabled", "calibrationBatchSize",
    "showLearningPanel", "resurfaceMode", "resurfaceCooldownDays"],
  sources: ["loadProfile", "captureVisibility", "collectionMode", "sourceWaitMode", "openMissingSource",
    "activeSources", "sourceHydrationTimeoutMs", "timelineCapacity", "maxItemsPerSource", "maxItemsTotal", "maxScrolls"],
  updates: ["autoUpdateEnabled", "autoUpdateMode", "autoUpdateRefillMinutes", "preparedBatchLimit",
    "autoUpdateDailyTokenBudget", "autoUpdateManualReservePct", "preparedBatchMaxAgeHours", "nextBatchBehavior"],
  ai: ["semanticEventMode", "semanticEventShortlist", "semanticEventMergeThreshold", "aiDetectionEnabled",
    "aiDetectionPresentation", "reasoningExecutablePath", "reasoningExecutableMode", "reasoningProvider",
    "reasoningAcquisitionProfile", "reasoningEvaluationProfile", "reasoningSemanticProfile", "reasoningAiDeepProfile"],
  data: ["knowledgeRetentionDays", "knowledgeStorageLimitMb"],
};

export function mergeSection(base, draft, section) {
  const next = { ...base };
  for (const key of sectionFields[section]) {
    if (Object.hasOwn(draft, key)) next[key] = draft[key];
  }
  return next;
}

export function sectionChanged(base, draft, section) {
  return sectionFields[section].some(key => JSON.stringify(base[key]) !== JSON.stringify(draft[key]));
}

export function bindSettingsSections({ $, tracker, read, restore, loadStorage, checkProviders }) {
  const buttons = [...document.querySelectorAll("[data-settings-nav]")];
  const status = $("#runtime-settings-status");
  const discard = $("#discard-runtime-settings");
  const save = $("#save-runtime-settings");
  let active = "reading";
  let busy = false;
  const baseline = () => JSON.parse(tracker.getBaselineKey() || "{}");
  const panel = () => $("#settings-" + active);

  function sync(saving = busy) {
    busy = saving;
    const original = baseline();
    const draft = JSON.parse(tracker.getCurrentKey() || "{}");
    let count = 0;
    for (const button of buttons) {
      const key = button.dataset.settingsNav;
      const changed = sectionChanged(original, draft, key);
      if (changed) count++;
      button.classList.toggle("has-draft", changed);
      button.setAttribute("aria-label", button.textContent + (changed ? ", unsaved changes" : ""));
      button.disabled = busy;
    }
    const dirty = sectionChanged(original, draft, active);
    const hint = $("#settings-dirty-indicator");
    hint.classList.toggle("hidden", !count);
    hint.textContent = count === 1 && dirty ? "Unsaved changes" : count + (count === 1 ? " unsaved category" : " unsaved categories");
    save.disabled = discard.disabled = busy || !dirty;
    save.setAttribute("aria-disabled", String(save.disabled));
    return dirty;
  }

  function select(key) {
    if (busy || !Object.hasOwn(sectionFields, key)) return;
    const enteringAI = key === "ai" && active !== key;
    active = key;
    for (const button of buttons) {
      const selected = button.dataset.settingsNav === key;
      button.setAttribute("aria-pressed", String(selected));
      $("#" + button.getAttribute("aria-controls")).hidden = !selected;
    }
    $("#settings-recommendation-actions").hidden = key !== "recommendations";
    const title = panel().getAttribute("aria-label");
    $("#settings-heading").textContent = title;
    const labels = { reading: "reading", recommendations: "preferences", sources: "sources", updates: "schedule", ai: "AI settings", data: "retention" };
    save.textContent = "Save " + labels[key];
    save.setAttribute("aria-label", save.textContent + " changes in " + title);
    discard.setAttribute("aria-label", "Discard changes to " + title);
    status.textContent = "";
    sync();
    if (key === "data") void loadStorage();
    if (enteringAI) void checkProviders();
    $("#settings-panel").scrollIntoView({ block: "start", behavior: "instant" });
  }

  function validate() {
    if (busy || !sync()) return false;
    for (const input of panel().querySelectorAll("input,select,textarea")) {
      if (input.type === "number") input.required = true;
      if (input.willValidate && !input.validity.valid) {
        const details = input.closest("details");
        if (details) details.open = true;
        input.reportValidity();
        return false;
      }
    }
    return true;
  }

  function acknowledge(snapshot) {
    tracker.setBaseline(mergeSection(baseline(), snapshot, active));
    tracker.refresh();
    sync();
  }

  for (const button of buttons) button.addEventListener("click", () => select(button.dataset.settingsNav));
  discard.addEventListener("click", () => {
    if (busy) return;
    restore(active);
    acknowledge(read());
    status.textContent = "Changes discarded in this category.";
  });
  $("#runtime-settings-form").addEventListener("input", () => {
    if (!busy) status.textContent = "";
  });
  return { select, validate, sync, acknowledge, loadStorage, get active() { return active; } };
}
