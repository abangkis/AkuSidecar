import { reviewFollow } from "./discovery-follow.js";
import { refinePanel } from "./discovery-refine.js";
import { localQuery, groupMatches } from "./discovery-model.js";
import { renderPreview, renderMatches, renderBrief, offerAnalysis } from "./discovery-view.js";
import { opportunities } from "./discovery-opportunities.js";

export function startQuestion(input, posts) {
  const typed = input.trim();
  if (typed || !posts.length) return typed;
  const title = posts[0].item?.whatChanged || posts[0].evidence?.text || "this post";
  if (posts.length > 1) return "What can I learn about " + title.slice(0, 140) + " and the related posts?";
  // Local intent hints only. Never infer eligibility or include a private profile.
  const text = (title + " " + (posts[0].evidence?.text || "")).slice(0, 1800);
  const business = /\b(start-?ups?|founders?|pre[- ]seed|seed[- ]stage|perintis)\b/i.test(text);
  const capital = /\b(fund(?:ing)?|grants?|invest(?:s|ing|ment)?|pendanaan|hibah|equity[- ]free)\b/i.test(text);
  if (business && capital) return /\b(hibah|pendanaan)\b/i.test(text)
    ? "Peluang pendanaan startup apa yang bisa saya telusuri?"
    : "Which startup funding opportunities can founders apply for?";
  const subject = title.replace(/https?:\/\/\S+/g, "").replace(/\s+/g, " ").trim()
    .replace(/^.{1,42}?\s+(?:says|reports|shares|announces)\s+(?:that\s+)?/i, "")
    .split(/[.!?]\s/)[0].replace(/[.!?]+$/, "");
  const short = subject.length > 76 ? subject.slice(0, 76).replace(/\s+\S*$/, "") : subject;
  return short ? "What can I learn about \"" + short + "\"?" : "What can I learn about this post?";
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
    ui("apply").disabled = ui("go").disabled;
  }
  const desktop = window.matchMedia("(min-width: 1200px)");
  let origin = null;
  function present() {
    if (origin && desktop.matches) dialog.show();
    else dialog.showModal();
  }
  desktop.addEventListener("change", () => {
    if (!origin || !dialog.open) return;
    const focused = document.activeElement;
    const offset = dialog.scrollTop;
    dialog.close();
    present();
    dialog.scrollTop = offset;
    if (dialog.contains(focused)) focused.focus({ preventScroll: true });
  });
  document.addEventListener("keydown", event => {
    if (event.key !== "Escape" || !origin || !dialog.open || dialog.matches(":modal") || document.querySelector("dialog:modal")) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    if (!saving) dialog.close();
  }, true);
  function open(entry, trigger) {
    if (dialog.open || saving) {
      if (dialog.open) question.focus();
      return;
    }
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
    origin = entry ? { id:entry.id, trigger, y:window.scrollY, top:trigger?.getBoundingClientRect().top } : null;
    dialog.classList.toggle("from-post", !!origin);
    ui("posts").open = false;
    ui("terms").closest("details").open = false;
    ui("scope").open = !origin;
    ui("local").hidden = !origin;
    ui("advanced").hidden = !origin;
    ui("advanced").open = false;
    if (origin) ui("controls").append(ui("posts"),ui("terms").closest("details"),ui("scope"));
    question.labels[0].textContent = origin ? "From this post" : "Your question";
    ui("end").textContent = origin ? "Back to post" : "End without saving";
    if (origin) ui("end").before(ui("title"));
    else dialog.querySelector("header").after(ui("title"));
    ui("title").textContent = origin ? "Investigate" : "What would you like to find out?";
    ui("go").textContent = origin ? "Search again" : "Investigate";
    if (origin) trigger?.setAttribute("aria-expanded","true");
    update();
    present();
    dialog.scrollTop = 0;
    question.focus({preventScroll:true});
    if (origin) {
      if (desktop.matches) trigger?.closest("[data-timeline-id]")?.scrollIntoView({block:"start",behavior:"instant"});
      ui("form").requestSubmit();
    }
  }
  function invalidate() {
    verify = null;
    guard.cancel();
    results.replaceChildren();
    ui("tools").replaceChildren();
    status.textContent = "";
    update();
  }
  question.oninput = ui("terms").oninput = ui("sources").oninput = ui("posts").oninput = invalidate;
  ui("apply").onclick = () => {
    if (ui("go").disabled) return;
    ui("advanced").open = false;
    ui("go").focus();
    ui("form").requestSubmit();
  };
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
    ui("go").before(...ui("controls").children);
    ui("tools").replaceChildren();
    ui("form").reset();
    question.value = status.textContent = "";
    results.replaceChildren();
    ui("posts").querySelector("div").replaceChildren();
  }
  // A close event can be delivered after the reader has reopened the dialog.
  dialog.onclose = () => {
    if (dialog.open) return;
    const back = origin;
    back?.trigger?.setAttribute("aria-expanded","false");
    origin = null;
    discard();
    dialog.classList.remove("from-post");
    if (!back || state.currentView !== "timeline") return;
    const card = [...document.querySelectorAll("#result-items [data-timeline-id]")].find(el => el.dataset.timelineId === back.id);
    const trigger = back.trigger?.isConnected ? back.trigger : card?.querySelector(".investigate-post");
    if (trigger && Number.isFinite(back.top)) {
      window.scrollBy({top:trigger.getBoundingClientRect().top - back.top,behavior:"instant"});
    } else window.scrollTo({top:back.y,behavior:"instant"});
    (trigger ?? $("#timeline-heading")).focus({preventScroll:true});
  };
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
    ui("tools").replaceChildren();
    if (origin) dialog.scrollTop = 0;
    status.textContent = "Searching local history…";
    try {
      const { hits } = await api("/api/living-topics/discover", { method:"POST", body, signal });
      if (signal.aborted || !dialog.open) return;
      status.textContent = hits.length + (hits.length === 1 ? " local match · " : " local matches · ") + (body.startupFunding ? "Startup context · " : "") + body.queries.join(" / ");
      const groups = groupMatches(hits, body);
      if (origin) {
        const terms = document.createElement("p");
        terms.textContent = status.textContent;
        ui("tools").append(terms);
        status.textContent = groups.length ? "" : "No local results. Try different terms or sources.";
      }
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
          ui("tools").replaceChildren();
          preview.replaceChildren();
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
      const preview = document.createElement("section");
      const all = document.createElement("details");
      const label = document.createElement("summary");
      all.append(label, evidence);
      const optional = document.createElement("section");
      const findings = document.createElement("details");
      const heading = document.createElement("summary");
      heading.textContent = "Local findings";
      findings.append(heading, summary);
      if (origin) {
        results.append(preview, follow, all, findings);
        preview.setAttribute("aria-live","polite");
      }
      else results.append(summary,follow);
      const analysis = sessionGuard();
      signal.addEventListener("abort", analysis.cancel, {once:true});
      const show = (rows, rules) => {
        const revision = analysis.begin();
        summary.replaceChildren();
        optional.replaceChildren();
        findings.hidden = !rows.length;
        evidence.replaceChildren();
        const entries = opportunities(rows, body);
        if (origin) {
          renderPreview(preview, entries, body);
          status.textContent = rows.length ? "" : rules.length ? "No matches after refinement. Undo or adjust your filters." : "No local results. Try different terms or sources.";
          const count = rows.reduce((total, group) => total + group.length, 0);
          label.textContent = "All evidence · " + count + (count === 1 ? " post" : " posts");
          all.hidden = !rows.length;
        }
        renderBrief(summary, rows, body, entries);
        const refined = [prompt, ...rules.map(r=>r.text)].join(" / ");
        offerAnalysis(origin ? optional : summary, state.bootstrap?.provider, api, body, rows, refined, revision, entries);
        renderMatches(evidence, rows);
        follow.replaceChildren();
        reviewFollow(follow,{fromPost:!!origin,startupFunding:body.startupFunding,question:prompt,groups:rows,rules,api,signal:revision,confirm});
      };
      if (groups.length) refinePanel(origin ? ui("tools") : results, groups, show);
      if (origin) ui("tools").append(optional);
      if (!origin) results.append(evidence);
      show(groups, []);
    } catch {
      if (!signal.aborted) status.textContent = "Search unavailable. Try again or narrow the sources.";
    }
  };
  return { open };
}
