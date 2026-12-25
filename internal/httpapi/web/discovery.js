import { localQuery, groupMatches } from "./discovery-model.js";
import { renderMatches, renderBrief, offerAnalysis } from "./discovery-view.js";

export function startQuestion(text, posts) {
  const typed = text.trim();
  if (typed || !posts.length) return typed;
  const title = posts[0].item?.whatChanged || posts[0].evidence?.text || "this post";
  return "What can I learn about " + title.slice(0, 140) + (posts.length > 1 ? " and the related posts" : "") + "?";
}

export function sessionGuard() {
  let controller;
  function cancel() {
    controller?.abort();
    controller = null;
  }
  return { cancel, begin() {
    cancel();
    controller = new AbortController();
    return controller.signal;
  } };
}

export function createDiscovery({ $, state, api }) {
  const guard = sessionGuard();
  const sources = () => Array.from(ui("sources").querySelectorAll("input:checked"), el => el.value);
  const dialog = $("#discovery");
  const ui = id => $("#discover-" + id);
  const selection = new Map();
  const question = ui("question"), results = ui("results"), status = ui("status");
  function update() {
    ui("posts").querySelector("summary").textContent = "Starting posts · " + selection.size + " selected";
    ui("go").disabled = !selection.size && (!question.value.trim() || !sources().length);
  }
  function open(entry) {
    const list = ui("posts").querySelector("div");
    list.replaceChildren();
    if (entry) selection.set(entry.id, entry);
    for (const post of state.timelineItems || []) {
      const label = document.createElement("label");
      const box = document.createElement("input");
      box.type = "checkbox";
      box.checked = selection.has(post.id);
      box.onchange = () => {
        if (box.checked) selection.set(post.id, post);
        else selection.delete(post.id);
        update();
      };
      label.append(box, " " + (post.item?.whatChanged || post.evidence?.text?.slice(0, 180) || post.source));
      list.append(label);
    }
    ui("posts").open = !!entry;
    update();
    dialog.showModal();
    question.focus();
  }
  function invalidate() {
    guard.cancel();
    results.replaceChildren();
    status.textContent = "";
    update();
  }
  question.oninput = ui("sources").oninput = ui("posts").oninput = invalidate;
  ui("end").onclick = () => dialog.close();
  function discard() {
    guard.cancel();
    selection.clear();
    ui("form").reset();
    question.value = status.textContent = "";
    results.replaceChildren();
    ui("posts").querySelector("div").replaceChildren();
  }
  dialog.onclose = discard;
  window.addEventListener("pagehide", () => {
    dialog.close();
    discard();
  });
  ui("form").onsubmit = async event => {
    event.preventDefault();
    const posts = [...selection.values()];
    const prompt = startQuestion(question.value, posts);
    if (!prompt || ui("go").disabled) return;
    const signal = guard.begin();
    const allowed = sources();
    question.value = prompt;
    const body = localQuery(prompt, posts, allowed);
    if (!body.queries.length && !body.seeds.length) {
      status.textContent = "Add a subject to your question.";
      return;
    }
    results.replaceChildren();
    status.textContent = "Searching local history…";
    try {
      const { hits } = await api("/api/living-topics/discover", { method:"POST", body, signal });
      if (signal.aborted || !dialog.open) return;
      status.textContent = hits.length + " local matches · " + body.queries.join(" / ");
      const groups = groupMatches(hits, body);
      renderBrief(results, groups);
      offerAnalysis(results, state.bootstrap?.provider, api, body, hits, prompt, signal);
      renderMatches(results, groups);
    } catch {
      if (!signal.aborted) status.textContent = "Search unavailable. Try again or narrow the sources.";
    }
  };
  return { open };
}
