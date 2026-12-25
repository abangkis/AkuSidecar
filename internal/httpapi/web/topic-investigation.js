const route = "/api/living-topics/investigation";
const key = hit => JSON.stringify([hit.ref.kind, hit.ref.id, hit.ref.candidate]);
const fromTimeline = entry => ({
  ref: { kind: "timeline", id: entry.id }, source: entry.source,
  title: entry.item?.whatChanged || entry.evidence?.text?.slice(0, 200),
  author: entry.item?.author || entry.evidence?.author,
});

export function createTopicInvestigation({ $, api, state, onAdded }) {
  const dialog = $("#investigate");
  const field = id => $("#investigate-" + id);
  const destination = field("topic"), name = field("name"), query = field("query");
  const list = field("list"), status = field("status"), add = field("add");
  const selected = new Map();
  let revision = 0, saving = false, ready = false, hits = [];

  function refresh() {
    field("create").hidden = !!destination.value;
    add.disabled = saving || !ready || !selected.size || selected.size > 30 ||
      (!destination.value && !name.value.trim());
    add.textContent = saving ? "Adding…" : selected.size > 30 ? "Select up to 30 items" : "Add evidence (" + selected.size + ")";
  }

  function render() {
    list.replaceChildren();
    const sources = { timeline: "Timeline", memory: "Memory", candidate: "Unselected candidate" };
    const rows = new Map(selected);
    for (const hit of hits) rows.set(key(hit), hit);
    for (const [id, hit] of rows) {
      const row = document.createElement("label");
      const box = document.createElement("input");
      box.type = "checkbox";
      box.checked = selected.has(id);
      box.onchange = () => {
        if (box.checked) selected.set(id, hit);
        else selected.delete(id);
        refresh();
      };
      const meta = document.createElement("small");
      meta.textContent = [sources[hit.ref.kind], hit.source, hit.author].filter(Boolean).join(" · ");
      const title = document.createElement("span");
      title.append(meta, hit.title || "Untitled post");
      row.append(box, title);
      list.append(row);
    }
    list.scrollTop = 0;
    refresh();
  }

  function timeline() {
    hits = (state.timelineItems || []).map(fromTimeline);
    status.textContent = "Current Timeline";
    render();
  }

  destination.onchange = name.oninput = refresh;
  field("cancel").onclick = () => dialog.close();
  dialog.oncancel = event => { if (saving) event.preventDefault(); };
  dialog.onclose = () => { revision++; selected.clear(); list.replaceChildren(); hits = []; };
  query.oninput = () => { if (!query.value.trim()) { revision++; timeline(); } };
  field("search").onsubmit = async event => {
    event.preventDefault();
    const current = ++revision;
    const text = query.value.trim();
    if (!text) return timeline();
    status.textContent = "Searching…";
    try {
      const response = await api(route + "?q=" + encodeURIComponent(text));
      if (current !== revision || !dialog.open) return;
      hits = response.hits;
      status.textContent = hits.length + " matches · selections stay at the top";
      render();
    } catch (error) {
      if (current === revision) status.textContent = error.message;
    }
  };

  add.onclick = async () => {
    if (add.disabled) return;
    revision++;
    saving = true;
    refresh();
    const body = { topicId: destination.value, name: destination.value ? "" : name.value.trim(),
      evidence: Array.from(selected.values(), hit => hit.ref) };
    const controls = dialog.querySelectorAll("button, select, input");
    controls.forEach(control => { control.disabled = true; });
    try {
      const response = await api(route, { method: "POST", body });
      dialog.close();
      onAdded(response.topicId);
    } catch (error) {
      status.textContent = error.message;
    } finally {
      controls.forEach(control => { control.disabled = false; });
      saving = false;
      refresh();
    }
  };

  async function open(entry) {
    const current = ++revision;
    ready = false;
    name.value = query.value = "";
    selected.clear();
    if (entry) {
      const hit = fromTimeline(entry);
      selected.set(key(hit), hit);
    }
    destination.replaceChildren(new Option("Create new topic", ""));
    timeline();
    status.textContent = "Loading topics…";
    field("search").querySelector("button").disabled = query.disabled = destination.disabled = true;
    dialog.showModal();
    try {
      const { topics } = await api("/api/living-topics");
      if (revision !== current || !dialog.open) return;
      for (const topic of topics) destination.add(new Option(topic.name + " (" + (topic.memberCount ?? 0) + "/30)", topic.id));
      if (!entry) destination.value = state.livingTopics.selectedId;
      ready = true;
      field("search").querySelector("button").disabled = query.disabled = destination.disabled = false;
      status.textContent = "Current Timeline";
      refresh();
      (entry ? destination : query).focus();
    } catch (error) {
      if (current === revision) status.textContent = error.message;
    }
  }
  return { open };
}
