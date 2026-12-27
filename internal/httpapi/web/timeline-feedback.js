import { rulePreview } from "./reader-rules.js";

export function createTimelineFeedbackUI({
  api, feedbackButton, invalidateLibraryStorage, showError, logInteractionTrace,
  document = globalThis.document, crypto = globalThis.crypto, performance = globalThis.performance,
}) {
  function build(entry, options) {
    const feedback = document.createElement("div");
    feedback.className = "feedback-actions";
    const more = feedbackButton("More like this");
    const less = feedbackButton("Less like this");
    more.setAttribute("aria-label", "More like this");
    less.setAttribute("aria-label", "Less like this");
    const moreEffect = "More can raise the priority of similar posts. It does not save a post.";
    const lessEffect = "Less can lower priority without hiding this post. It leaves saved items unchanged.";
    more.setAttribute("aria-description", moreEffect);
    less.setAttribute("aria-description", lessEffect);
    const confirmation = document.createElement("small");
    confirmation.className = "feedback-confirmation";
    confirmation.setAttribute("role", "status");
    const renderDirection = () => {
      const direction = entry.feedback?.direction;
      const calibrationChoice = entry.feedback?.origin === "calibration" ? "Chosen during onboarding calibration" : "";
      more.classList.toggle("selected", direction === "more");
      less.classList.toggle("selected", direction === "less");
      more.setAttribute("aria-pressed", String(direction === "more"));
      less.setAttribute("aria-pressed", String(direction === "less"));
      more.title = direction === "more" ? calibrationChoice : "";
      less.title = direction === "less" ? calibrationChoice : "";
    };
    renderDirection();
    more.addEventListener("click", async () => {
      const traceId = crypto.randomUUID();
      const started = performance.now();
      logInteractionTrace("timeline_feedback", traceId, "click", { direction: "more" });
      const feedback = await sendFeedback(entry.id, "more", null, traceId);
      if (!feedback) return;
      entry.feedback = feedback;
      confirmation.textContent = feedback.direction === "more" ? moreEffect : lessEffect;
      renderDirection();
      logInteractionTrace("timeline_feedback", traceId, "rendered", { elapsedMs: Math.round(performance.now() - started) });
    });
    less.addEventListener("click", async () => {
      const traceId = crypto.randomUUID();
      const started = performance.now();
      logInteractionTrace("timeline_feedback", traceId, "click", { direction: "less" });
      const feedback = await sendFeedback(entry.id, "less", "not_interested", traceId);
      if (!feedback) return;
      entry.feedback = feedback;
      confirmation.textContent = feedback.direction === "more" ? moreEffect : lessEffect;
      renderDirection();
      logInteractionTrace("timeline_feedback", traceId, "rendered", { elapsedMs: Math.round(performance.now() - started) });
    });
    feedback.append(more, less);
    const tags = entry.assessment?.topicTags;
    if (Array.isArray(tags) && tags.length && ["linkedin", "instagram", "x"].includes(entry.source)) {
      const detail = document.createElement("details");
      const summary = document.createElement("summary");
      summary.textContent = "Set a topic rule";
      const hint = document.createElement("small");
      hint.textContent = "More/Less rates this post and can influence similar posts. A locked rule applies to matching posts from this source for 7 days in New. Change it in Settings or undo it here. Prepared items keep their order.";
      function choice(label, options) {
        const select = document.createElement("select");
        select.setAttribute("aria-label", label);
        for (const [value, text] of options) {
          const option = document.createElement("option");
          option.value = value;
          option.textContent = text;
          select.append(option);
        }
        return select;
      }
      const topic = choice("Topic", tags.map(tag => [tag, tag]));
      const reason = choice("Topic preference", [["known", "I know the basics"], ["later", "Less for now"], ["project", "Useful for my project"], ["neutral", "Keep this topic neutral"]]);
      const apply = feedbackButton("Review topic rule");
      const cancel = feedbackButton("Cancel");
      const undo = feedbackButton("Undo rule");
      undo.hidden = true;
      const notice = document.createElement("small");
      notice.setAttribute("role", "status");
      const path = "/api/recommendation/rules";
      let draft, savedRevision, generation = 0;
      function reset() {
        generation++;
        draft = null;
        apply.textContent = "Review topic rule";
        notice.textContent = "";
      }
      topic.addEventListener("change", reset);
      reason.addEventListener("change", reset);
      detail.addEventListener("toggle", () => {
        if (!detail.open) reset();
      });
      cancel.addEventListener("click", () => {
        reset();
        topic.selectedIndex = reason.selectedIndex = 0;
        detail.open = false;
      });
      function busy(value) {
        topic.disabled = reason.disabled = apply.disabled = cancel.disabled = undo.disabled = value;
      }
      apply.addEventListener("click", async () => {
        if (apply.disabled) return;
        busy(true);
        try {
          if (!draft) {
            const current = generation;
            const saved = await api(path);
            if (!detail.open || current !== generation) return;
            const rule = feedbackRule(entry.source, topic.value, reason.value);
            const result = rulePreview(rule, saved.rules);
            notice.textContent = result.error || result.text;
            if (result.error) return;
            draft = { rule, revision: saved.revision, rules: saved.rules };
            apply.textContent = "Save locked rule";
            return;
          }
          const { rule, revision, rules } = draft;
          reset();
          if (!detail.open) return;
          if (Date.parse(rule.until) <= Date.now()) {
            notice.textContent = "Preview expired. Review again.";
            return;
          }
          const updated = await api(path, { method: "PUT", body: { revision, rules: [...rules, rule] } });
          savedRevision = updated.revision;
          undo.textContent = "Undo rule for " + rule.topic;
          undo.hidden = false;
          notice.textContent = "Saved in New until " + new Date(rule.until).toLocaleString() + ". Manage rules in Settings.";
        } catch (error) { reset(); showError(error); }
        finally { busy(false); }
      });
      undo.addEventListener("click", async () => {
        if (undo.disabled || undo.hidden) return;
        busy(true);
        reset();
        try {
          const saved = await api(path);
          if (saved.revision !== savedRevision) {
            notice.textContent = "Rules changed. Review them in Settings → Recommendations → Interests and prior knowledge.";
          } else {
            // Only the exact revision that appended this rule can be undone.
            await api(path, { method: "PUT", body: { revision: savedRevision, rules: saved.rules.slice(0, -1) } });
            notice.textContent = "Rule removed. More/Less feedback is unchanged.";
          }
          undo.hidden = true;
        } catch (error) { showError(error); }
        finally { busy(false); }
      });
      detail.className = "local-feedback";
      detail.append(summary, hint, topic, reason, notice, apply, cancel, undo);
      (options ?? feedback).append(detail);
    }
    const help = document.createElement("details");
    help.className = "feedback-memory-help";
    const label = document.createElement("summary");
    label.textContent = "How feedback works";
    help.append(label, moreEffect, " ", lessEffect,
      " Use Read later to save a post and Keep in Library to retain it.",
      " Hide post only hides this card in this tab until reload. Undo restores it in place. These actions do not send feedback to the social network.");
    (options ?? feedback).append(help);
    feedback.append(confirmation);
    return feedback;
  }

  async function sendFeedback(id, direction, reason, traceId) {
    const started = performance.now();
    let outcome = "error";
    logInteractionTrace("timeline_feedback", traceId, "request_start");
    try {
      const response = await api(`/api/timeline/${encodeURIComponent(id)}/feedback`, {
        method: "POST",
        body: { direction, reason },
        feedbackTraceId: traceId,
      });
      invalidateLibraryStorage();
      outcome = "ok";
      return response.feedback;
    } catch (error) {
      showError(error);
      return null;
    } finally {
      logInteractionTrace("timeline_feedback", traceId, "request_end", { outcome, elapsedMs: Math.round(performance.now() - started) });
    }
  }

  return { build };
}

export function feedbackRule(source, topic, reason, now = Date.now()) {
  return { source, topic, layer: reason === "project" ? "project" : "temporary",
    direction: reason === "later" ? "less" : reason === "project" ? "more" : "neutral",
    familiar: reason === "known", locked: true, enabled: true,
    until: new Date(now + 7 * 86400000).toISOString() };
}
