import { bindValuePreview } from "./personal-value-preview.js";
import { bindValueTrial } from "./personal-value-trial.js";

export function renderRecommendationSwitch({ $, state, api, showError }) {
  bindValuePreview({ $, state, api });
  bindValueTrial({ $, state, api });
  const button = $("#switch-recommendation");
  const label = $("#recommendation-status");
  if (!button || !label || !state.bootstrap || button.dataset.saving) return;
  const choice = state.bootstrap.nextRecommendation;
  const pilot = state.bootstrap.personalValueAvailable === true && state.bootstrap.deployment?.mode === "development";
  const target = choice === "new-repeated-v1" && pilot ? "personal-value-v1" : "new-repeated-v1";
  label.textContent = choice === "new-repeated-v1" ? "Next batch · New (default)"
    : choice === "personal-value-v1" && pilot ? "Next batch · Personal Value (pilot)"
    : "Choice unavailable. Select New to recover.";
  button.hidden = choice === "new-repeated-v1" && !pilot;
  button.textContent = target === "personal-value-v1" ? "Use Personal Value next batch" : "Use New next batch";
  button.disabled = button.hidden;
  const detail = $("#recommendation-detail");
  if (detail) detail.textContent = pilot
    ? "Personal Value uses local Feedback and reader rules. More / Less only affects New. Switching leaves existing batches unchanged."
    : "Running and prepared batches keep their original version.";
  button.onclick = async () => {
    if (button.disabled) return;
    button.disabled = true;
    button.dataset.saving = "true";
    try {
      const saved = await api("/api/recommendation/next", { method: "PUT", body: { version: target } });
      if (saved.version !== target) throw new Error("Could not verify the next recommendation version.");
      state.bootstrap.nextRecommendation = saved.version;
    } catch (error) {
      state.bootstrap.nextRecommendation = "";
      showError(error);
    } finally {
      delete button.dataset.saving;
      renderRecommendationSwitch({ $, state, api, showError });
    }
  };
}
