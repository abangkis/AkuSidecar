import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { bindValuePreview } from "../internal/httpapi/web/personal-value-preview.js";

function fixture(mode = "development") {
  const doc = { createElement() {
    return { ownerDocument: doc, children: [], append(el) { this.children.push(el); },
      replaceChildren() { this.children = []; this.textContent = ""; } };
  } };
  const elements = Object.fromEntries(["start","refresh","clear","report"].map(k => [k,doc.createElement()]));
  const root = { hidden:true, querySelector: s => elements[s.slice(14,-1)] };
  const state = { bootstrap: { deployment: {mode}, nextRecommendation:"new-repeated-v1", instanceEpoch:"fixture" } };
  const calls = [];
  let result = {Status:"off"};
  const api = async (path, options) => {
    calls.push({path,...options});
    if (options.method === "DELETE") result = {Status:"off"};
    if (options.method === "POST") result = {Status:"waiting"};
    if (result instanceof Error) throw result;
    return result;
  };
  const bind = () => bindValuePreview({$:()=>root,state,api});
  bind();
  return { root, state, calls, bind, ...elements, respond(value){result=value;},
    read(){return JSON.stringify(elements.report);},
    async open(){root.open=true;await root.ontoggle();} };
}

test("dev-only preview includes permissions and cannot switch or start capture", async () => {
  const html = readFileSync(new URL("../internal/httpapi/web/index.html", import.meta.url),"utf8");
  const card = html.match(/<details id="personal-value-preview" hidden>[\s\S]*?<\/details>/)[0];
  assert.match(card,/Empty profile/);
  assert.match(card,/Library or Living Topics/);
  assert.match(card,/cannot switch/);
  const release = fixture("release");
  assert.equal(release.root.hidden,true);
  assert.equal(release.calls.length,0);
  const f=fixture();
  const initial=structuredClone(f.state);
  assert.equal(f.calls.length,0);
  await f.open();
  assert.equal(f.start.disabled,false);
  await f.start.onclick();
  assert.equal(f.start.disabled,true);
  assert.match(f.read(),/Waiting/);
  assert.equal(f.calls[1].body.consent,"compare-one-new-evaluation");
  f.respond({Status:"ready",Source:"X",Candidates:3,Excluded:0,New:2,Personal:1,
    Added:0,Removed:1,LostProtected:1,NewTopics:2,PersonalTopics:1,SnapshotUS:10,ElapsedUS:150,
    Examples:[{Position:1,New:true,Personal:false,BaselineReason:"protected",Reason:"quality"}]});
  await f.refresh.onclick();
  assert.match(f.read(),/Review before pilot/);
  assert.match(f.read(),/New selected 2/);
  assert.match(f.read(),/Candidate 1/);
  await f.clear.onclick();
  assert.doesNotMatch(f.read(),/Candidate 1/);
  assert.deepEqual(f.calls.map(c=>c.method),["GET","POST","GET","DELETE"]);
  assert.ok(f.calls.every(c=>c.path==="/api/diagnostics/personal-value-preview"));
  assert.deepEqual(f.state,initial);
});

test("passive totals separate urgent and protected losses without starting another trial", async () => {
  const f = fixture();
  f.respond({Status:"waiting",Passive:{Pairs:4,Target:30,New:5,Personal:4,Added:0,Removed:1,
    LostProtected:1,Protected:3,LostUrgent:1,Urgent:2,Empty:1,Incomplete:0,Timeout:0,Busy:0}});
  await f.open();
  assert.match(f.read(),/4 of 30/);
  assert.match(f.read(),/Urgent missed 1 of 2/);
  assert.match(f.read(),/value-warning/);
  assert.equal(f.start.disabled,true);
  await f.clear.onclick();
  assert.deepEqual(f.calls.map(c=>c.method),["GET","DELETE"]);
});

test("incomplete or failed comparison cannot imply permission or a winner",async()=>{
  const f=fixture();
  f.respond({Status:"incomplete"});
  await f.open();
  assert.match(f.read(),/No conclusion/);
  f.respond(new Error("offline"));
  await f.refresh.onclick();
  assert.match(f.report.textContent,/Could not verify/);
  assert.ok(f.start.disabled);
  f.respond({Status:"off"});
  f.state.bootstrap.nextRecommendation="current-v1";
  f.bind();
  await new Promise(resolve=>setImmediate(resolve));
  assert.ok(f.start.disabled);
  assert.match(f.report.textContent,/Only New/);
});
