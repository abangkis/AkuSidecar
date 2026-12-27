import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { composeBrief, retrievalChart } from "../internal/httpapi/web/brief-patterns.js";
import { briefRevision, needsComparison, partialCapture, passages, resolvedRelationship } from "../internal/httpapi/web/brief-evidence.js";
import { recommendationExplanation } from "../internal/httpapi/web/timeline-content.js";
import { visibleBriefText } from "../scripts/brief-replay.mjs";

const cases = JSON.parse(readFileSync(new URL("./fixtures/brief-posts.json", import.meta.url)));
const sample = row => ({
  source: row.source, id: "row", evidenceKey: "post",
  item: { whatChanged: row.summary, confidence: .999, knowledgeDelta: "material_update", whyItMatters: "Private reason 987654" },
  evidence: { text: row.text, author: row.author, evidenceKey: "post" },
  assessment: { contentType: row.contentType, rationale: "private evidence" },
  semanticEvent: { eventId: "resolved", relation: "new_event", confidence: .95 }
});

for (const row of cases) {
  test("Brief preserves the " + row.kind + " decision and its source boundaries", () => {
    const post = sample(row);
    const view = composeBrief(post);
    assert.equal(view.kind, row.kind);
    assert.equal(view.mode, row.kind === "question" ? "original" : "structured");
    const text = visibleBriefText(view);
    for (const word of row.checks) assert.ok(text.toLowerCase().includes(word), word);
    assert.doesNotMatch(JSON.stringify(view), /987654|[Pp]rivate|material_update|99.9%/);
    assert.equal(view.relationship, "");
    if (row.kind === "opportunity") assert.doesNotMatch(text, /grant|\$/i);
    if (row.kind === "question") assert.equal(text, row.text);
    if (row.kind === "tutorial") assert.deepEqual(view.steps.map(s => row.text.includes(s)), [true,true,true]);
  });

  test("Brief drops unverified " + row.kind + " structure on incomplete input", () => {
    const post = sample(row);
    post.evidence.presentation = { textCompleteness: "truncated" };
    post.evidence.quotedPost = { text:"Exclusive grant of $90,000." };
    post.evidence.contentKind = "video";
    post.item.whatChanged = "Guaranteed $55,555 grant by 2099. Follow these steps from the video.";
    const view = composeBrief(post);
    assert.ok(partialCapture(post.evidence));
    assert.ok(["excerpt", "original"].includes(view.mode));
    assert.match(view.warnings.join(" "), /Partial capture.*quoted post/);
    assert.ok(!view.steps && !view.change && !view.chart && !view.facts);
    assert.doesNotMatch(JSON.stringify(view), /90,000|55,555|2099|from the video/);
  });
}

test("the archived summary stays labelled and uncheckable numbers stay out", () => {
  const entry = sample(cases[3]);
  delete entry.evidence;
  const view = composeBrief(entry);
  assert.equal(view.mode, "archive");
  assert.doesNotMatch(view.title, /240|68|82/);
  assert.match(view.warnings.join(" "), /unavailable/);
  entry.item.whatChanged = "The author reported a change. Revenue was $10,000.";
  assert.equal(composeBrief(entry).title, "The author reported a change.");
  entry.evidence = { text: "", media: [{ type: "video" }] };
  assert.equal(composeBrief(entry).mode, "archive");
});

test("corrections precede final event resolution, which precedes preliminary assessments", () => {
  const post = sample(cases[0]);
  post.item.knowledgeDelta = "contradiction";
  assert.deepEqual(recommendationExplanation(post), recommendationExplanation({}));
  const why = recommendationExplanation({ ...post, selectionReason:"protected" }).message;
  post.semanticEvent.unresolved = true;
  assert.equal(composeBrief(post).relationship, "Possible overlap");
  assert.equal(needsComparison(post,"opportunity"), false);
  post.semanticEvent.corrected = true;
  assert.match(composeBrief(post).relationship, /Separate event.*corrected by you/);
  assert.doesNotMatch(visibleBriefText(composeBrief(post)), /overlap|contradiction/);
  assert.equal(needsComparison(post,"opportunity"), false);
  post.semanticEvent.relation = "material_update";
  assert.ok(needsComparison(post,"opportunity"));
  assert.equal(recommendationExplanation({ ...post, selectionReason:"protected" }).message,why);
  assert.match(resolvedRelationship({ relation:"contradiction",confidence:0 }), /Possible overlap/);
  assert.equal(resolvedRelationship(null), "");
  assert.equal(needsComparison({ ...post, id:"ad:x" },"opportunity"),false);
});

test("two rates cannot make a chart without one metric and one validated denominator", () => {
  const source = cases[3].text;
  assert.deepEqual(retrievalChart(source).bars, [["keyword search","163","68"],["hybrid search","197","82"]]);
  for (const bad of [
    source.replace("197", "195"), source.replace("197","241"), source.replace("240","0"),
    source.replace("On our", "It was not true that on our"), source+" This result was retracted.",
    source.replace("82%", "82 ms"), source.replace("68%", "168%"),
    source.replace("hybrid search", "keyword search"), source.replace("240 English support questions","various samples"),
    source.replace("and 197", "and, on another set, 197"), source + " Different denominators.",
    "On two sets accuracy was 68% and recall 82%.", "Hit rates were 68% and 82%."
  ]) assert.equal(retrievalChart(bad), undefined, bad);
});

test("no reversal of uncertain schedules or assertion of closed opportunities", () => {
  const rail = sample(cases[1]);
  rail.evidence.text = rail.evidence.text.replace("will now", "might now");
  assert.ok(!composeBrief(rail).change);
  const invitation = sample(cases[0]);
  invitation.evidence.text += "\nApplications closed.";
  assert.notEqual(composeBrief(invitation).kind, "opportunity");
});

test("a short invitation can use the attached job card without routing or implying availability", () => {
  const row=sample(cases[0]);
  row.evidence.text="Come and work with me!";
  const job={kind:"job",title:"Senior Solutions Architect EMEA",subtitle:"Example · Finland",url:"https://example.invalid/jobs/9"};
  row.evidence.attachments=[job];
  const before=briefRevision(row);
  const view=composeBrief(row);
  assert.equal(view.job,true);
  assert.deepEqual(view.facts,[["Job card",job.title],["Listing",job.subtitle]]);
  assert.doesNotMatch(JSON.stringify(view),/https:|available now/i);
  job.title="Role filled";
  assert.notDeepEqual(briefRevision(row),before);
  assert.ok(!composeBrief(row).job);
  job.title="Product lead";
  job.kind="link_preview";
  assert.ok(!composeBrief(row).job);
  job.kind="job";
  row.evidence.attachments.push({...job,title:"Designer"});
  assert.ok(!composeBrief(row).job);
  row.evidence.attachments.pop();
  row.evidence.presentation={textCompleteness:"truncated"};
  assert.ok(!composeBrief(row).job);
});

test("short list prompts and bare application links keep the source subject", () => {
  const entry=sample(cases[0]);
  const anchor="Our studio is accepting proposals for a paid residency this summer.";
  entry.evidence.text=anchor + "\nThe residency runs for three weeks and includes a travel stipend. Participants work at our main location.\nApply here: example.invalid/residencies\nDeadline: 10 May.";
  assert.equal(composeBrief(entry).title,anchor);
  entry.evidence.text=anchor + "\nWe review each candidate's portfolio. Artists can use any software and work with a team on location.\nWhat we want:\n- short films\n- documentaries\n- game art";
  assert.ok(composeBrief(entry).title.startsWith(anchor));
  assert.deepEqual(passages("PT. Contoh membeli mesin.\n⠀\n\u200b\nIt works."),["PT. Contoh membeli mesin.","It works."]);
});

test("closure survives a summary emphasizing earlier fund raising", () => {
  const post=sample(cases[1]);
  post.evidence.text="Our store has closed. Last spring we raised capital from our partners. We used to operate six branches with a team of twenty employees. We are grateful for your patronage.";
  post.item.whatChanged="Last spring we raised capital from our partners.";
  assert.match(composeBrief(post).title,/has closed/);
});

test("release separates current exclusions, rollout and setup from the capability", () => {
  const post = sample(cases[2]);
  const view = composeBrief(post);
  assert.equal(view.subject, "Keel Notes 3.8 for Windows");
  assert.match(view.title, /You can now search/);
  assert.deepEqual(view.facts.slice(0,2), [["Excluded","Shared attachments"],["In testing","Mac support"]]);
  post.evidence.text = post.evidence.text.replace("are still excluded", "are not excluded").replace("in testing.", "in testing for invited teams.");
  const caveat = composeBrief(post);
  assert.ok(!caveat.facts.some(([label]) => ["Excluded", "In testing"].includes(label)));
  assert.match(caveat.note, /not excluded.*invited teams/);
});

test("personal timings keep the named dates and approximations without inferring a saving", () => {
  const post = sample(cases[6]);
  const view = composeBrief(post);
  assert.deepEqual(view.change, [["every Friday","about two hours to write"],["Last Friday","25 minutes"]]);
  assert.match(view.note,/haven’t checked/);
  assert.doesNotMatch(visibleBriefText(view), /95|79%|4\.8/);
  post.evidence.text = post.evidence.text.replace("25 minutes.", "25 minutes, excluding review.");
  assert.ok(!composeBrief(post).change);
  assert.match(visibleBriefText(composeBrief(post)), /excluding review/);
});

test("ordinary hiring, unverified or incomplete evidence do not request a previous offer", () => {
  const post = sample(cases[0]);
  assert.ok(needsComparison(post,"opportunity"));
  post.evidence.text = "We’re hiring software engineers.";
  assert.ok(!needsComparison(post,"opportunity"));
  post.evidence.text = cases[0].text;
  post.item.evidenceState = "unverified";
  assert.ok(!needsComparison(post,"opportunity"));
  post.item.evidenceState = "primary";
  post.evidence.presentation={textCompleteness:"truncated"};
  assert.ok(!needsComparison(post,"opportunity"));
});

test("short job seeking and a hypothetical invitation cannot imply an active listing", () => {
  const row=sample(cases[0]);
  row.assessment.contentType="hiring";
  for (const text of ["I'm looking for a position as a designer.", "We are not hiring.", "We’re hiring! Applications are closed."]) {
    row.evidence.text=text;
    assert.notEqual(composeBrief(row).kind,"opportunity");
  }
});

test("a caption is not a transcript and numbered steps must be consecutive", () => {
  const post = sample(cases[4]);
  post.evidence.text = "How to fix a saved view\n1. Open the menu.\n3. Click save.\nA missing step is shown in the video. The clip also shows how to move the new saved view to another device.";
  assert.equal(composeBrief(post).steps, undefined);
  post.evidence.text = post.evidence.text.replace("3. Click", "2. Change filter.\n3. Click");
  assert.deepEqual(composeBrief(post).steps, ["Open the menu.", "Change filter.", "Click save."]);
  post.evidence.text = post.evidence.text.replace("3. Click", "4. Click");
  assert.ok(!composeBrief(post).steps);
});

test("reopening invalidates on evidence, classification and event revisions", () => {
  const post = sample(cases[2]);
  const old = briefRevision(post);
  for (const mutate of [
    p => { p.evidence.text += " Edited."; },
    p => { p.assessment.contentType = "other"; },
    p => { p.semanticEvent.correctionId = "new"; },
    p => { p.semanticEvent.unresolved = true; },
    p => { p.evidence.media = [{type:"video"}]; },
    p => { p.evidence.quotedPost = {text:"Another account"}; },
    p => { p.evidence.presentation = {textCompleteness:"truncated"}; }
  ]) {
    const next = structuredClone(post);
    mutate(next);
    assert.notDeepEqual(briefRevision(next), old);
  }
});
