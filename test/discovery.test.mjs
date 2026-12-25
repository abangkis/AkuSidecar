import test from "node:test";
import assert from "node:assert/strict";
import { selectEvidence, offerAnalysis, renderBrief } from "../internal/httpapi/web/discovery-view.js";
import { opportunities } from "../internal/httpapi/web/discovery-opportunities.js";
const fundingQuery = {startupFunding:true,seeds:[]};
function fundingPair() {
  return [
    [{number:14,ref:{kind:"candidate",id:"14"},url:"https://x.com/example/status/100",publishedAt:"2026-12-19T14:12:58Z",
      title:"Five days remain to apply for $300,000 for startups without a pitch deck.",kind:"Application mentioned"}],
    [{number:15,ref:{kind:"candidate",id:"15"},url:"https://x.com/example/status/101",publishedAt:"2026-12-17T20:40:58Z",
      title:"Applications close December 24 for founders seeking $300,000.",kind:"Application mentioned"}]
  ];
}
test("related posts occupy a single slot without changing the original groups",()=>{
  const groups=fundingPair(), before=structuredClone(groups);
  const [entry]=opportunities(groups,fundingQuery);
  assert.deepEqual(entry.related,[groups[1][0]]);
  assert.deepEqual(selectEvidence(groups,fundingQuery),groups[0]);
  assert.deepEqual(groups,before);
  assert.deepEqual(selectEvidence(groups.slice(1),fundingQuery),groups[1]);
  assert.deepEqual(selectEvidence([...groups].reverse(),fundingQuery),groups[1]);
  assert.equal(selectEvidence(groups,{seeds:[]}).length,2);
  groups[1][0].ref.kind="timeline";
  assert.deepEqual(selectEvidence(groups,{...fundingQuery,seeds:[{id:"15"}]}),groups[1]);
});
test("amount, account or timing alone cannot combine different opportunities",()=>{
  const title=fundingPair()[1][0].title;
  for(const change of [
    {url:"https://x.com/other/status/101"},{url:"https://example.com/example/status/101"},
    {url:""},{publishedAt:""},{publishedAt:"2025-12-17T20:40:58Z"},
    {title:title.replace("$300,000","$500,000")},{title:title+" Also $50,000."},
    {title:title.replace("December 24","soon")},{title:"Alpha Fund. "+title},
    {title:"Cohort 2. "+title},{kind:"Background"}
  ]) {
    const groups=fundingPair();
    Object.assign(groups[1][0],change);
    assert.equal(selectEvidence(groups,fundingQuery).length,2,JSON.stringify(change));
  }
});
test("conflicting dates remain separate with both references",()=>{
  const groups=fundingPair();
  groups[1][0].title=groups[1][0].title.replace("December 24","December 26");
  const entries=opportunities(groups,fundingQuery);
  assert.equal(entries.length,2);
  assert.deepEqual(entries[0].conflicts,groups[1]);
  assert.deepEqual(entries[1].conflicts,groups[0]);
});

function mockDocument(t) {
  const nodes = [];
  const previous = globalThis.document;
  t.after(()=>{
    if (previous === undefined) delete globalThis.document;
    else globalThis.document = previous;
  });
  globalThis.document = {
    createTextNode: textContent=>({textContent}),
    createElement(tag) {
      const node = {tag, children:[], append(...parts){ this.children.push(...parts); }, prepend(...parts){this.children.unshift(...parts);}};
      nodes.push(node);
      return node;
    },
  };
  return nodes;
}

test("funding overflow reuses one analysis and keeps sparse offers inspectable", async t=>{
  const nodes=mockDocument(t);
  const root=document.createElement("section");
  const groups=[1,2,3,5,7,13,14,16,4,20,17,18].map(number=>[{
    number, ref:{kind:"candidate",id:String(number)},source:"x",kind:"Possible offer",
    title:number===4 ? "FounderEric mentions $305,000 for international founders" :
      number===20 ? "Halle Hanna invites open source builders to DM" : "Startup funding program " + number,
  }]);
  const findings=groups.slice(0,10).map(([hit])=>({
    text:hit.title, quote:hit.title, references:[hit.number], check:"Verify terms for " + hit.number,
  }));
  let calls=0;
  const api=async (_, {body})=>{
    calls++;
    assert.equal(body.reviewed.length,12);
    return {evaluated:12,findings:findings.slice(0,8),otherOpportunities:findings.slice(8)};
  };
  offerAnalysis(root,"mock",api,fundingQuery,groups,"Startup Funding Opportunities",new AbortController().signal);
  const button=nodes.find(n=>n.textContent==="Analyze once");
  await button.onclick();
  const more=nodes.find(n=>n.tag==="details" && n.children[0].textContent==="Other opportunities worth investigating (2)");
  assert.ok(more && !more.open);
  assert.ok(nodes.some(n=>n.textContent==="12 evaluated · 8 main findings"));
  assert.deepEqual(more.children.filter(n=>n.tag==="p").map(n=>n.children[0].textContent),["[4]","[20]"]);
  assert.deepEqual(more.children.filter(n=>n.tag==="blockquote").map(n=>n.textContent),findings.slice(8).map(f=>f.quote));
  assert.deepEqual(more.children.filter(n=>n.tag==="small").map(n=>n.textContent),findings.slice(8).map(f=>"Still to check · "+f.check));
  assert.equal(more.ontoggle,undefined);
  await button.onclick();
  assert.equal(calls,1);
});

test("local companions stay out of the AI request and retain separate citations", async t=>{
  const nodes=mockDocument(t);
  const root=document.createElement("section");
  const groups=fundingPair();
  let body;
  const mock=async (_,options)=>{
    body=options.body;
    return {evaluated:1,findings:[{references:[14],text:"Reported funding",quote:"Five days remain",check:"Confirm date"}]};
  };
  renderBrief(root,groups,fundingQuery);
  offerAnalysis(root,"mock",mock,fundingQuery,groups,"Startup funding",new AbortController().signal);
  assert.equal(body,undefined);
  assert.ok(nodes.some(n=>n.textContent?.startsWith("1 possible lead to check")));
  await nodes.find(n=>n.textContent==="Analyze once").onclick();
  assert.ok(nodes.some(n=>n.textContent==="1 evaluated · 1 shown"));
  assert.ok(!nodes.some(n=>n.tag==="summary" && n.textContent?.startsWith("Other opportunities")));
  assert.deepEqual(body.positions,[14]);
  assert.equal(body.reviewed.length,1);
  assert.doesNotMatch(JSON.stringify(body),/December 24/);
  const aside=nodes.find(n=>n.tag==="aside");
  assert.match(aside.children[0].textContent,/not reviewed by AI/);
  assert.equal(aside.children[2].children[0].textContent,"[15]");
  assert.match(aside.children[2].children.at(-1).textContent,/December 24/);
});
test("review balances visible sources and preserves seeds, priorities and original references", () => {
  const groups = Array.from({length:24},(_,i)=>[{
    number:i+1, ref:{id:String(i),kind:i<12?"timeline":"candidate"},
    source:"x",score:0,kind:"Possible offer"
  }]);
  const q = {seeds:[],startupFunding:true};
  const selected = selectEvidence(groups,q);
  assert.equal(selected.length,12);
  assert.equal(selected.filter(h=>h.ref.kind==="candidate").length,6);
  groups[22][0].score=2;
  groups[23][0].kind="Background";
  groups[12].push({...groups[12][0],number:25});
  q.seeds=[{id:"10"}];
  const refined = selectEvidence(groups,q);
  assert.deepEqual(refined.slice(0,2).map(h=>h.number),[11,23]);
  assert.ok(refined.every(h=>h.number!==24&&h.number!==25));
  assert.deepEqual(selectEvidence(groups.slice(21),q).map(h=>h.number),[23,22,24]);
  assert.deepEqual(selectEvidence([],q),[]);
});
import { sessionGuard, startQuestion } from "../internal/httpapi/web/discovery.js";
test("closing and changing scope invalidate all previous work", async () => {
  const guard = sessionGuard();
  const first = guard.begin();
  const second = guard.begin();
  assert.ok(first.aborted);
  assert.ok(!second.aborted);
  const late = Promise.resolve().then(() => second.aborted ? "discard" : "render");
  guard.cancel();
  assert.equal(await late, "discard");
});
test("a question, one post and multiple posts need no topic", () => {
  const post = { item: { whatChanged: "Startup funding" } };
  assert.equal(startQuestion("  Where? ", []), "Where?");
  assert.equal(startQuestion(" ", []), "");
  assert.match(startQuestion("", [post]), /startup funding/i);
  assert.match(startQuestion("", [post, post]), /related posts/);
  assert.equal(startQuestion("My edit", [post]), "My edit");
});

import { classify, groupMatches, localQuery } from "../internal/httpapi/web/discovery-model.js";
test("only automatic startup funding searches request contextual results", () => {
  const prompt = "Startup Funding Opportunities";
  const auto = localQuery(prompt, [{id:"seed"}], ["timeline"]);
  assert.equal(auto.startupFunding, true);
  assert.deepEqual(auto.queries, ["funding", "grant", "equity-free"]);
  assert.deepEqual(auto.seeds, [{kind:"timeline",id:"seed"}]);
  assert.deepEqual(auto.sources, ["timeline"]);
  assert.deepEqual(localQuery("Hibah untuk startup", [], []).queries, ["pendanaan","hibah","funding"]);
  assert.equal(localQuery("Research grants", [], []).startupFunding, undefined);
  assert.deepEqual(localQuery(prompt, [], ["candidate"], ["grant"]), {
    queries:["grant"], sources:["candidate"], seeds:[]
  });
});
test("offers, roundups and funding news retain reasons, reposts and different deadlines", () => {
  assert.equal(classify("A startup raised $3M"), "Background");
  assert.equal(classify("Applications closed"), "Background");
  assert.equal(classify("A list of grants"), "Roundup");
  assert.equal(classify("Apply for a grant"), "Application mentioned");
  const q = localQuery("startup funding", [{id:"0"}], ["candidate"]);
  const groups = groupMatches(["Grant by May 1","RT: Grant by May 1","Grant by May 5"].map((title,i) =>
    ({title,ref:{kind:"timeline",id:String(i)}})),q);
  assert.deepEqual(groups.map(g=>g.length), [2,1]);
  assert.equal(groups[0][0].reason,"Starting post");
  assert.equal(groups[1][0].reason,"grant");
});

import { fundingDetails, deadlines } from "../internal/httpapi/web/discovery-funding.js";
test("publication dates never imply deadlines and conflicts stay visible", () => {
  assert.deepEqual(deadlines("Grant published May 1, 2027"), []);
  assert.match(fundingDetails("Apply by May 1. Deadline: May 5"),/May 1.*May 5/);
});

test("deadline extraction requires a calendar date and keeps availability uncertain", () => {
  const now = new Date("2026-12-25T09:00:00Z");
  const sage = fundingDetails("Grants to eligible social- or environmental-impact startups in France, Germany and Spain. A January 15, 2027 deadline and lists eligibility.", now);
  assert.match(sage,/January 15, 2027.*France, Germany and Spain/);
  assert.doesNotMatch(sage,/and lists|passed|still open/i);
  assert.match(fundingDetails("Applications close December 24", now),/year unknown/);
  assert.match(fundingDetails("Batas akhir 24 Desember 2026", now),/date passed/);
  assert.match(fundingDetails("Five days remain to apply", now),/exact date unknown/);
  assert.match(fundingDetails("Rolling global applications", now),/Rolling/);
  assert.match(fundingDetails("For a proof of concept or MVP and a GROW track of up to $5.5 million for businesses operating at least three years."), /\$5\.5 million.*three years/);
  assert.doesNotMatch(fundingDetails("Applicants need no traction, and lists enterpr"), /enterpr/);
  for (const text of ["deadline and lists","deadline: 2026-02-29","due tomorrow","apply by February 30"]) {
    assert.deepEqual(deadlines(text), []);
  }
});

test("funding leads exclude commentary and separate lists from applications", () => {
  for (const text of ["Grant Slatton on software", "Workload Authorization Grant", "Questions whether a nonprofit grant is appropriate", "Applications are closed", "Lists ten funding rounds"]) {
    assert.ok(["Background","Other match"].includes(classify(text)));
  }
  assert.equal(classify("43 grants, hackathons, and accelerators"), "Roundup");
  assert.equal(classify("Qatar offers startup funding"), "Possible offer");
  assert.equal(classify("Fund applications for startups"), "Application mentioned");
  assert.equal(classify("AI builders can receive a $20,000 grant"), "Possible offer");
});

import { priority, rank } from "../internal/httpapi/web/discovery-model.js";
test("funding priorities retain unknowns and only explicit strict rules filter", () => {
  const groups = ["Deadline unclear", "Equity-free grant in Indonesia"].map(title => [{title}]);
  const soft = priority("Prioritize equity-free programs for Indonesian founders. Keep unclear deadlines visible.",false);
  const rows = rank(groups,[soft]);
  assert.deepEqual(rows.map(r=>r.excluded),[false,false]);
  assert.equal(rows[0].score,2);
  assert.match(rows[1].reason,/Check Indonesia/);
  assert.equal(rank(groups,[{...soft,strict:true}])[1].excluded,true);
});

import { refinePanel } from "../internal/httpapi/web/discovery-refine.js";

test("refinement and Undo compare against the last visible ranking and restore the scroll anchor", t => {
  const nodes = [];
  const dialog = { scrollTop: 100 };
  const previous = globalThis.document;
  t.after(() => {
    if (previous === undefined) delete globalThis.document;
    else globalThis.document = previous;
  });
  let top = 100;
  globalThis.document = {
    createElement(tag) {
      const node = {
        tag, append() {}, prepend() {}, replaceChildren() {}, setCustomValidity() {}, setAttribute() {},
        getBoundingClientRect: () => ({ top }),
      };
      nodes.push(node);
      return node;
    },
  };
  const groups = ["Grant", "Grant in Indonesia"].map((title, i) => [{ title, number: i + 1 }]);
  const results = { append() {}, closest: () => dialog };
  let rendered;
  refinePanel(results, groups, rows => { rendered = rows.flat(); top += 20; });
  const input = nodes.find(n => n.tag === "textarea");
  const apply = nodes.find(n => n.textContent === "Update findings");
  const undo = nodes.find(n => n.textContent === "Undo refinement");
  input.value = "Indonesia";
  apply.onclick();
  assert.deepEqual(rendered.map(hit => hit.number), [2, 1]);
  assert.match(rendered[0].priority, /Moved from 2 to 1/);
  assert.equal(dialog.scrollTop, 120);
  undo.onclick();
  assert.deepEqual(rendered.map(hit => hit.number), [1, 2]);
  assert.match(rendered[0].priority, /Moved from 2 to 1/);
  assert.equal(dialog.scrollTop, 140);
  assert.equal(undo.disabled, true);
});

test("a scout post can start a local funding search without overriding edits", () => {
  const post = {id:"speed",item:{whatChanged:"A scout says he was selected for a16z Speedrun"},evidence:{text:"Now I get to fund the founders up next."}};
  const prompt = startQuestion("",[post]);
  assert.ok(prompt.length < 85);
  assert.equal(startQuestion("Where is the next cohort?",[post]),"Where is the next cohort?");
  const q = localQuery(prompt,[post],["timeline"]);
  assert.equal(q.startupFunding,true);
  assert.deepEqual(q.sources,["timeline"]);
  assert.deepEqual(q.seeds,[{kind:"timeline",id:"speed"}]);
  assert.deepEqual(localQuery(prompt,[post],[],["speedrun"]).queries,["speedrun"]);
  assert.match(startQuestion("",[{item:{whatChanged:"Hibah untuk startup Indonesia"}}]),/pendanaan/);
  assert.equal(startQuestion("",[{item:{whatChanged:"Alex reports that SQLite improves indexing. More soon"}}]),"What can I learn about \"SQLite improves indexing\"?");
  assert.doesNotMatch(startQuestion("",[{item:{whatChanged:"Research grants for universities"}}]),/startup/i);
});

import { previewHits } from "../internal/httpapi/web/discovery-view.js";
test("preview favors leads, respects refinement and leaves the provider order alone", () => {
  const seed = {number:1, reason:"Starting post"}, other = {number:2}, lead = {number:3,kind:"Possible offer"}, lead2 = {number:4,kind:"Application mentioned"};
  const entries = [seed,other,lead,lead2].map(hit=>({hit}));
  assert.deepEqual(previewHits(entries,fundingQuery),[lead,lead2,other]);
  assert.equal(entries[0].hit,seed);
  other.score = 1;
  assert.equal(previewHits(entries,fundingQuery)[0],other);
  assert.deepEqual(previewHits(opportunities(fundingPair(),fundingQuery),fundingQuery),fundingPair()[0]);
  assert.deepEqual(previewHits([],fundingQuery),[]);
  assert.deepEqual(previewHits([{hit:seed}],fundingQuery),[seed]);
});

import { topicSuggestions } from "../internal/httpapi/web/discovery-follow.js";
test("topic suggestions use whole phrases, preserve ambiguous choices and avoid unrelated grants",()=>{
  const a={id:"one",name:"Startup Funding Opportunities",aliases:null};
  const b={id:"two",name:"Accelerators",aliases:["Startup Funding Opportunities","Speedrun"]};
  const c={id:"three",name:"Speedrun"};
  assert.deepEqual(topicSuggestions([b,a],"Peluang pendanaan startup",true),[a,b]);
  assert.deepEqual(topicSuggestions([b,c],"What happened at SPEEDRUN?",false),[c,b]);
  assert.deepEqual(topicSuggestions([a,b],"Research grants",false),[]);
  assert.deepEqual(topicSuggestions([a,b],"Speedrunners",false),[]);
  assert.deepEqual(topicSuggestions([],"Startup funding",true),[]);
});
