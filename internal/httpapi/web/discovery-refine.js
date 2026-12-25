import { priority, rank } from "./discovery-model.js";
import { element } from "./discovery-view.js";

export function refinePanel(results, groups, onChange) {
  const box = element("article"), history = element("div");
  const input = element("textarea"), controls = element("div");
  input.placeholder = "Prioritize equity-free programs for Indonesian founders";
  input.setAttribute("aria-label","Refine your question");
  input.maxLength = 240;
  controls.className = "actions";
  const strict = element("input"), label = element("label"," Require every term to appear in the title");
  strict.type = "checkbox";
  label.prepend(strict);
  const rules = [];
  const apply = element("button","Update findings");
  for (const term of ["Indonesia","No equity","Applications open"]) {
    const chip = element("button",term);
    chip.onclick = () => { input.value = [input.value, term].filter(Boolean).join(", "); input.focus(); };
    controls.append(chip);
  }
  box.append(element("h3","What matters most?"), history, controls, input, label,
    element("small","Priorities change order only. A mention does not prove eligibility or availability."), element("p"), apply);
  const refresh = () => {
    history.replaceChildren();
    for (const rule of rules) {
      history.append(element("p",rule.text),element("small",(rule.strict ? "Require " : "Prioritize ") + rule.words.join(" · ")));
    }
    const ranked = rank(groups, rules);
    const shown = ranked.filter(r => !r.excluded);
    history.append(element("p",shown.length + " of " + groups.length + " results shown"));
    onChange(shown.map(({group,reason}) => group.map(hit => ({...hit, priority:reason}))),rules.map(r=>({...r})));
  };
  apply.onclick = () => {
    const rule = priority(input.value, strict.checked);
    if (!rule.words.length || rules.length >= 8) {
      input.setCustomValidity(rules.length >= 8 ? "Up to eight refinements." : "Add a specific term.");
      input.reportValidity();
      return;
    }
    rules.push(rule);
    input.value = "";
    strict.checked = false;
    refresh();
  };
  input.oninput = () => input.setCustomValidity("");
  results.append(box);
}
