import assert from "node:assert/strict";
import { trialFeedback, mountTrial, bindValueTrial } from "../../internal/httpapi/web/personal-value-trial.js";

const document = { createElement() {
  return { children: [], append(...els) { this.children.push(...els); },
    replaceChildren(...els) { this.children = els; }, focus() {}, setAttribute() {} };
}};
const api = async (path, {method, body}) => {
  const res = await fetch(process.argv[2] + path, {
    method, headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)
  });
  assert.equal(res.status, 200);
  return res.json();
};
for (const index of [0, 1, 2]) {
  let rows;
  const root = trialFeedback({ document, api, item: "post", topics: ["tools"],
    render: report => rows = report, manage() {}, uuid: () => "choice-" + index });
  const [, panel, status, undo,, details] = root.children;
  await panel.children[index].onclick();
  assert.equal(status.textContent, "Feedback recorded.");
  const [post, related] = rows;
  assert.equal(post.Score > post.Base, index !== 2);
  assert.equal(related.Score, related.Base);
  assert.deepEqual(post.Factors, ["item:post"]);
  const note = details.children.find(node => "value" in node);
  note.value = "private";
  await details.children.find(node => node.textContent === "Save note").onclick();
  assert.equal(rows[1].Score, related.Base);
  details.children.find(node => "value" in node).value = "updated private note";
  await details.children.find(node => node.textContent ===
    (index === 2 ? "Too promotional" : "Apply to tools on this platform")).onclick();
  assert.equal(Math.sign(rows[1].Score - related.Base), index === 2 ? -1 : 1);
  assert.equal(details.children.find(node => "value" in node).value, "updated private note");
  assert.doesNotMatch(JSON.stringify(rows), /private/);
  assert.equal(Math.sign(rows[0].Score - post.Base), index === 2 ? -1 : 1);
  const cards = rows.map(row => ({ item: row.Item, container: document.createElement(), output: document.createElement() }));
  await mountTrial({ document, api, cards, snapshot: rows });
  assert.match(cards[0].output.textContent, /Your feedback on this post/);
  assert.doesNotMatch(cards[0].output.textContent, /Feedback from other posts/);
  assert.match(cards[1].output.textContent, /Feedback from other posts/);
  if (index === 2) assert.match(cards[0].output.textContent, /Too promotional/);
  assert.doesNotMatch(cards[3].output.textContent, /feedback/i);
  assert.equal(rows[3].Score, rows[3].Base);
  assert.equal(rows[1].Eligible, true);
  await undo.onclick();
  assert.ok(rows.every(row => row.Score === row.Base));
  assert.ok(rows[2].Selected);
}
const container = document.createElement(), output = document.createElement();
await mountTrial({ document, api, cards: [{ container, output, item: "post" }], manage() {} });
assert.match(output.textContent, /Would skip/);
await container.children[0].children[1].children[0].onclick();
assert.match(output.textContent, /Would select.*This post only/);
const load = {}, list = document.createElement(), status = {};
const root = { ownerDocument: document, querySelector: key => ({
  "[data-trial-open]": load, "[data-trial-cards]": list, "[data-trial-status]": status
})[key] };
const state = { bootstrap: { deployment: { mode: "stable" } } };
bindValueTrial({$: () => root, state, api});
assert.equal(root.hidden, true);
assert.equal(load.onclick, undefined);
state.bootstrap.deployment.mode = "development";
bindValueTrial({$: () => root, state, api});
assert.equal(root.hidden, false);
assert.equal(list.children.length, 0);
await load.onclick();
assert.equal(list.children.length, 4);
const restored = list.children[0].children[2].children[0];
assert.equal(restored.children[3].hidden, false);
await restored.children[3].onclick();
assert.match(status.textContent, /0 selection changes/);
