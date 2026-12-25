export function startQuestion(text, posts) {
  const typed = text.trim();
  if (typed || !posts.length) return typed;
  const title = posts[0].item?.whatChanged || posts[0].evidence?.text || "this post";
  return "What can I learn about " + title.slice(0, 140) + (posts.length > 1 ? " and the related posts" : "") + "?";
}

export function createDiscovery({ $, state, api }) {
  const dialog = $("#discovery");
  const ui = id => $("#discover-" + id);
  const selection = new Map();
  const question = ui("question"), results = ui("results"), status = ui("status");
  function update() {
    ui("posts").querySelector("summary").textContent = "Starting posts · " + selection.size + " selected";
    ui("go").disabled = !selection.size && !question.value.trim();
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
  question.oninput = update;
  ui("end").onclick = () => dialog.close();
  dialog.onclose = () => {
    selection.clear();
    question.value = status.textContent = "";
    results.replaceChildren();
    ui("posts").querySelector("div").replaceChildren();
  };
  ui("form").onsubmit = async event => {
    event.preventDefault();
    const posts = [...selection.values()];
    const prompt = startQuestion(question.value, posts);
    if (!prompt) return;
    question.value = prompt;
    status.textContent = "Temporary question · " + posts.length + " starting posts";
  };
  return { open };
}
