import { reviewFollow } from "./discovery-follow.js";
import { refinePanel } from "./discovery-refine.js";
import { localQuery, groupMatches } from "./discovery-model.js";
import { renderMatches, renderBrief, offerAnalysis } from "./discovery-view.js";
import { opportunities } from "./discovery-opportunities.js";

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

export function createDiscovery({ $, state, api, onAdded }) {
  let saving = false;
  const guard = sessionGuard();
  let verify;
  window.addEventListener("focus", () => {
    if (dialog.open && !saving && verify) void verify();
  });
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
    if (dialog.open || saving) return;
    discard();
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
    verify = null;
    guard.cancel();
    results.replaceChildren();
    status.textContent = "";
    update();
  }
  question.oninput = ui("terms").oninput = ui("sources").oninput = ui("posts").oninput = invalidate;
  ui("end").onclick = () => dialog.close();
  dialog.oncancel = event => { if (saving) event.preventDefault(); };
  async function confirm(request, error) {
    if (saving || !dialog.open) return;
    saving = true;
    const controls = [...dialog.querySelectorAll("input, button, textarea, select")].filter(c=>!c.disabled);
    controls.forEach(c=>{ c.disabled = true; });
    error.textContent = "Saving approved changes…";
    try {
      const reply = await api("/api/living-topics/investigation",{method:"POST",body:request});
      if (!reply?.topicId) throw new Error("No confirmation received. Retry the same request.");
      dialog.close();
      onAdded(reply.topicId);
    } catch (err) {
      error.textContent = err.message || "Could not confirm. Try again.";
    } finally {
      controls.forEach(c=>{ c.disabled = false; });
      saving = false;
    }
  }
  function discard() {
    verify = null;
    guard.cancel();
    selection.clear();
    ui("form").reset();
    question.value = status.textContent = "";
    results.replaceChildren();
    ui("posts").querySelector("div").replaceChildren();
  }
  // A close event can be delivered after the reader has reopened the dialog.
  dialog.onclose = () => { if (!dialog.open) discard(); };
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
    verify = null;
    const allowed = sources();
    question.value = prompt;
    const terms = ui("terms").value.split(",").map(s=>s.trim()).filter(Boolean);
    if (terms.length > 3 || terms.some(s=>s.split(/\s+/).length > 8)) {
      status.textContent = "Use up to three searches with at most eight words each.";
      return;
    }
    const body = localQuery(prompt, posts, allowed, terms);
    if (!body.queries.length && !body.seeds.length) {
      status.textContent = "Add a subject to your question.";
      return;
    }
    results.replaceChildren();
    status.textContent = "Searching local history…";
    try {
      const { hits } = await api("/api/living-topics/discover", { method:"POST", body, signal });
      if (signal.aborted || !dialog.open) return;
      status.textContent = hits.length + " local matches · " + (body.startupFunding ? "Startup context · " : "") + body.queries.join(" / ");
      const groups = groupMatches(hits, body);
      let checking = false;
      verify = async () => {
        if (signal.aborted || checking) return;
        checking = true;
        try {
          const next = await api("/api/living-topics/discover",{method:"POST",body,signal});
          if (JSON.stringify(next.hits) === JSON.stringify(hits)) return;
        } catch {
          if (signal.aborted) return;
        } finally {
          checking = false;
        }
        if (!signal.aborted && dialog.open && !saving) {
          guard.cancel();
          verify = null;
          summary.replaceChildren();
          evidence.replaceChildren();
          follow.querySelector("details")?.remove();
          for (const control of results.querySelectorAll("button, select, input")) control.disabled = true;
          if (![...results.querySelectorAll("textarea")].some(field => field.value)) results.replaceChildren();
          status.textContent = "Evidence changed or became unavailable. Copy any draft before investigating again.";
        }
      };
      const summary = document.createElement("section"), evidence = document.createElement("section");
      const follow = document.createElement("section");
      results.append(summary,follow);
      const analysis = sessionGuard();
      signal.addEventListener("abort", analysis.cancel, {once:true});
      const show = (rows, rules) => {
        const revision = analysis.begin();
        summary.replaceChildren();
        evidence.replaceChildren();
        const entries = opportunities(rows, body);
        renderBrief(summary, rows, body, entries);
        const refined = [prompt, ...rules.map(r=>r.text)].join(" / ");
        offerAnalysis(summary, state.bootstrap?.provider, api, body, rows, refined, revision, entries);
        renderMatches(evidence, rows);
        follow.replaceChildren();
        reviewFollow(follow,{question:prompt,groups:rows,rules,api,signal:revision,confirm});
      };
      if (groups.length) refinePanel(results, groups, show);
      results.append(evidence);
      show(groups, []);
    } catch {
      if (!signal.aborted) status.textContent = "Search unavailable. Try again or narrow the sources.";
    }
  };
  return { open };
}
