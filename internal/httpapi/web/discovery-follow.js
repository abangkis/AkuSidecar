import { element } from "./discovery-view.js";

export function proposeName(question) {
  return /funding|grants?|pendanaan|hibah/i.test(question) ? "Startup Funding Opportunities"
    : question.replace(/^What can I learn about /i,"").replace(/\?$/, "").slice(0,120);
}

function field(parent, title, value, max, tag = "textarea") {
  const label = element("label", title);
  const input = element(tag);
  if (tag === "input") input.type = "text";
  input.value = value;
  input.maxLength = max;
  label.append(input);
  parent.append(label);
  return input;
}

const normalize = value => String(value || "").normalize("NFKC").toLowerCase()
  .replace(/[^\p{L}\p{N}]+/gu," ").trim();

export function topicSuggestions(topics, question, startupFunding) {
  const text = " " + normalize(question) + " ";
  const intent = startupFunding ? "startup funding opportunities" : "";
  return topics.map(topic => {
    const labels = [topic.name, ...(topic.aliases || [])].map(normalize);
    const score = Math.max(...labels.map((label,i) => {
      if (!label || label.length < 3) return 0;
      if (label === text.trim() || label === intent) return i ? 3 : 4;
      return text.includes(" " + label + " ") ? (i ? 1 : 2) : 0;
    }));
    return {topic,score};
  }).filter(row=>row.score).sort((a,b)=>b.score-a.score).slice(0,3).map(row=>row.topic);
}

export function reviewFollow(parent, { question, groups, rules, api, signal, confirm, fromPost, startupFunding }) {
  if (!groups.length) return;
  const review = element("button","Review evidence & choose topic");
  const panel = element("article");
  panel.hidden = true;
  parent.append(review,panel);
  const suggestions = element("div");
  suggestions.className = "topic-suggestions";
  if (fromPost) {
    parent.prepend(suggestions);
    // Suggestions are read-only. Recheck the destination before opening a review.
    api("/api/living-topics",{signal}).then(({topics}) => {
      if (signal.aborted) return;
      for (const topic of topicSuggestions(topics,question,startupFunding)) {
        const row = element("div");
        const button = element("button","Review evidence");
        button.type = "button";
        button.onclick = () => openReview(topic.id);
        row.append(element("small","Existing Living Topic"),element("strong",topic.name),button);
        suggestions.append(row);
      }
    }).catch(() => { /* Manual review remains available offline. */ });
  }
  review.onclick = () => openReview();
  async function openReview(topicId) {
    if (review.disabled) return;
    suggestions.hidden = true;
    review.disabled = true;
    panel.hidden = false;
    panel.textContent = "Checking existing topics…";
    let topics;
    try {
      ({topics} = await api("/api/living-topics",{signal}));
    } catch {
      panel.textContent = "Could not check existing topics. Try again.";
      suggestions.hidden = false;
      review.disabled = false;
      return;
    }
    if (signal.aborted) return;
    panel.replaceChildren(element("h3","Follow this investigation?"));
    const name = proposeName(question);
    const match = topicId ? topics.find(t => t.id === topicId)
      : !fromPost && topics.find(t => t.name.toLowerCase() === name.toLowerCase());
    if (topicId && !match) {
      panel.textContent = "Topic no longer available. Choose another destination.";
      review.disabled = false;
      return;
    }
    const dest = element("select");
    dest.setAttribute("aria-label","Destination");
    dest.add(new Option("Create separate topic",""));
    for (const topic of topics) dest.add(new Option("Update existing · " + topic.name,topic.id));
    dest.value = match?.id || "";
    const before = element("article"), criteria = element("div");
    const details = element("details");
    details.append(element("summary","Review starting evidence"));
    const selected = new Set();
    const count = element("p"), error = element("p");
    error.setAttribute("role","alert");
    const submit = element("button"), cancel = element("button","Cancel review");
    const notify = element("input"), label = element("label"," Show new automatic matches in Living Topics");
    notify.type = "checkbox";
    label.prepend(notify);
    const accept = element("input"), approval = element("label"," I approve these changes to this topic");
    accept.type = "checkbox";
    approval.prepend(accept);
    panel.append(dest,before,criteria,details,count,
      element("p","Future Timeline matches can be added automatically. Topic analysis uses your configured provider. Saved, Library and Timeline preferences stay unchanged."),
      label,approval,error,cancel,submit);
    let current, title, purpose, include, exclude;
    function update() {
      const n = current?.memberCount || 0;
      count.textContent = selected.size + " selected · " + n + " already attached · 30 maximum after deduplication";
      const conflict = !current && topics.some(t=>t.name.toLowerCase()===title.value.trim().toLowerCase());
      const tooLong = Array.from(purpose.value).length > 1200;
      error.textContent = conflict ? "Choose the existing topic or enter a distinct name." :
        tooLong ? "Shorten the combined purpose to 1,200 characters." : "";
      submit.disabled = conflict || tooLong || !title.value.trim() || !selected.size || selected.size>30 || !accept.checked;
    }
    for (const [hit] of groups) {
      const row = element("label"," [" + hit.number + "] " + hit.title);
      const box = element("input");
      box.type = "checkbox";
      box.checked = hit.reason === "Starting post";
      if (box.checked) selected.add(hit);
      box.onchange = () => { if (box.checked) selected.add(hit); else selected.delete(hit); update(); };
      row.prepend(box);
      details.append(row);
    }
    details.open = !selected.size;
    dest.onchange = () => {
      current = topics.find(t=>t.id===dest.value);
      submit.textContent = current ? "Update existing topic" : "Follow topic";
      before.hidden = !current;
      before.textContent = current ? ["Before",current.name,current.description || "No purpose",current.includeCriteria || "No inclusion rule",current.excludeCriteria || "No exclusion rule"].join(" · ") : "";
      criteria.replaceChildren(element("strong","After confirmation"));
      title = field(criteria,"Topic name",current?.name || name,120,"input");
      title.readOnly = !!current;
      const scope = [question,...rules.map(r=>(r.strict?"Require: ":"Prefer: ")+r.text)].join("\n");
      purpose = field(criteria,"Purpose",[current?.description,scope].filter(Boolean).join("\n"),1200);
      include = field(criteria,"Include",current?.includeCriteria || "",1200);
      exclude = field(criteria,"Exclude",current?.excludeCriteria || "",1200);
      notify.checked = !current?.notificationsMuted;
      accept.checked = false;
      update();
    };
    panel.oninput = event => {
      if (event.target !== accept) accept.checked = false;
      update();
    };
    dest.onchange();
    cancel.onclick = () => { panel.replaceChildren(); panel.hidden = true; suggestions.hidden = false; review.disabled = false; review.focus(); };
    let last;
    submit.onclick = async () => {
      if (submit.disabled || !confirm) return;
      const request = {
        topicId:current?.id || "", name:current ? "" : title.value.trim(),
        evidence:Array.from(selected,h=>h.ref),
        follow:{ requestId:crypto.randomUUID(), expectedRevision:current?.criteriaRevision || 0,
          expectedUpdatedAt:current?.updatedAt || "", description:purpose.value.trim(),
          includeCriteria:include.value.trim(), excludeCriteria:exclude.value.trim(), notify:notify.checked },
      };
      const payload = JSON.stringify({...request,follow:{...request.follow,requestId:""}});
      if (last?.payload === payload) request.follow.requestId = last.id;
      last = {payload,id:request.follow.requestId};
      await confirm(request,error);
    };
    dest.focus({preventScroll:true});
    panel.scrollIntoView({block:"start"});
  }
}
