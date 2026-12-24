export function createTimelineFeedbackUI({
  api, feedbackButton, invalidateLibraryStorage, showError, logInteractionTrace,
  document = globalThis.document, crypto = globalThis.crypto, performance = globalThis.performance,
}) {
  function build(entry) {
    const feedback = document.createElement("div");
    feedback.className = "feedback-actions";
    const more = feedbackButton("More like this");
    const less = feedbackButton("Less like this");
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
      renderDirection();
      logInteractionTrace("timeline_feedback", traceId, "rendered", { elapsedMs: Math.round(performance.now() - started) });
    });
    feedback.append(more, less);
    const tags = entry.assessment?.topicTags;
    if (Array.isArray(tags) && tags.length && ["linkedin", "instagram", "x"].includes(entry.source)) {
      const detail = document.createElement("details");
      const summary = document.createElement("summary");
      summary.textContent = "Correct this assumption";
      const hint = document.createElement("small");
      hint.textContent = "Applies to matching posts from this source for 7 days in New. Higher or lower priority keeps stronger preferences in the same direction. Current still uses your original More/Less feedback.";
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
      const reason = choice("Optional reason", [["known", "I know the basics"], ["later", "Less for now"], ["project", "Useful for my project"], ["neutral", "Just this post, keep the topic neutral"]]);
      const apply = feedbackButton("Apply locally for 7 days");
      const notice = document.createElement("small");
      notice.setAttribute("role", "status");
      apply.addEventListener("click", async () => {
        if (apply.disabled) return;
        apply.disabled = true;
        const rule = feedbackRule(entry.source, topic.value, reason.value);
        try {
          const path = "/api/recommendation/rules";
          const saved = await api(path);
          if (saved.rules.some(r => r.topic.toLowerCase().trim() === rule.topic.toLowerCase().trim())) {
            notice.textContent = "A rule already exists. Review it under Settings → New.";
            return;
          }
          await api(path, { method: "PUT", body: { revision: saved.revision, rules: [...saved.rules, rule] } });
          notice.textContent = "Saved for New. Edit or forget this rule in Settings.";
        } catch (error) { showError(error); }
        finally { apply.disabled = false; }
      });
      detail.className = "local-feedback";
      detail.append(summary, hint, topic, reason, apply, notice);
      feedback.append(detail);
    }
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
