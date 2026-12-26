import { bindValuePreview } from "./personal-value-preview.js";
import { bindValueTrial } from "./personal-value-trial.js";

export function renderRecommendationSwitch({ $, state, api, showError }) {
  bindValuePreview({ $, state, api });
  bindValueTrial({ $, state, api });
  const button = $("#switch-recommendation");
  const label = $("#recommendation-status");
  if (!button || !label || !state.bootstrap || button.dataset.saving) return;
  const choice = state.bootstrap.nextRecommendation;
  const current = choice === "current-v1";
  const target = current ? "new-repeated-v1" : "current-v1";
  label.textContent = current ? "Next batch · Current (deprecated)" : choice === "new-repeated-v1"
    ? "Next batch · New (default)" : "Choice unavailable. Select Current to recover.";
  button.textContent = current ? "Use New next batch" : "Roll back to Current";
  button.disabled = false;
  button.onclick = async () => {
    if (button.disabled) return;
    button.disabled = true;
    button.dataset.saving = "true";
    try {
      const saved = await api("/api/recommendation/next", { method: "PUT", body: { version: target } });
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
