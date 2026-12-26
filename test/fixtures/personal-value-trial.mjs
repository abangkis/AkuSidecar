import assert from "node:assert/strict";
import { trialFeedback, mountTrial } from "../../internal/httpapi/web/personal-value-trial.js";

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
  await details.children.find(node => node.textContent ===
    (index === 2 ? "Too promotional" : "Apply to tools on this platform")).onclick();
  assert.equal(Math.sign(rows[1].Score - related.Base), index === 2 ? -1 : 1);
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
