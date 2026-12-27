import test from "node:test";
import assert from "node:assert/strict";
import { createTimelineMedia } from "../internal/httpapi/web/timeline-media.js";
import { resolveVideo } from "../internal/httpapi/web/video-playback-resolver.js";

function fixture(t,{supported=true}={}) {
  const old={window:globalThis.window,document:globalThis.document,HTMLVideoElement:globalThis.HTMLVideoElement};
  t.after(()=>Object.assign(globalThis,old));
  const shells=[],requests=[],events=[],notices=[];
  class Element extends EventTarget {
    constructor(tag){super();this.tagName=tag.toUpperCase();this.isConnected=true;this.paused=true;this.readyState=0;this.currentTime=0;}
    setAttribute(){} removeAttribute(){} append(){} replaceChildren(){} remove(){}
    replaceWith(next){this.isConnected=false;this.shell.current=next;next.shell=this.shell;}
    play(){this.paused=false;this.dispatchEvent(new Event("play"));return Promise.resolve();}
    pause(){if(!this.paused){this.paused=true;this.dispatchEvent(new Event("pause"));}}
    fail(code=2){this.error={code};this.dispatchEvent(new Event("error"));}
    load(){events.push("release");}
  }
  globalThis.window={};
  globalThis.HTMLVideoElement=Element;
  globalThis.document={createElement:tag=>new Element(tag),querySelectorAll:sel=>sel.startsWith("video")?
    shells.map(s=>s.current).filter(v=>v.tagName==="VIDEO"):[]};
  const state={timelineItems:[]};
  const safePlaybackUrl=url=>new URL(url).pathname.endsWith(".mp4")?url:null;
  const ui=createTimelineMedia({
    state,sourceLabel:s=>s,sourceDescriptor:()=>({playbackRecoveryCapability:"native_post_recapture"}),
    getPlaybackRecovery:()=>({enqueue:r=>{requests.push(r);return true;},drain:async()=>{}}),
    configureNativePostLink(){},safeSourceUrl:u=>u,safePlaybackUrl,recordUIActivity(){},showNotice:s=>notices.push(s),
    attachHls(video,{url}) {
      if (!supported) throw Error("unsupported");
      events.push("attach");
      assert.match(url,/master\.m3u8$/);
      return {ready:Promise.resolve(),dispose(){events.push("dispose");}};
    },
  });
  function makeShell() {
    const shell={current:new Element("button"),append(){},querySelector(s){
      return s.startsWith("video")&&this.current.tagName!=="VIDEO"?null:this.current;
    }};
    shell.current.shell=shell;shells.push(shell);
    return shell;
  }
  function start(id,mode="mp4") {
    const shell = makeShell();
    const base="https://video.twimg.com/ext_tw_video/"+id+"/pu/";
    const posterUrl="https://pbs.twimg.com/ext_tw_video_thumb/"+id+"/pu/img/p.jpg";
    const slot={kind:"video",posterUrl,playbackMode:"inline",playbackUrl:base+(mode==="hls"?"pl/master.m3u8":"vid/a.mp4"),
      videoIdentity:{version:1,recoveryVersion:1,assetRef:id,generation:1,role:"primary",strength:"native",candidateRef:"first"}};
    if (mode==="both") slot.videoIdentity.alternative={candidateRef:"second",playbackUrl:base+"pl/master.m3u8"};
    const entry={id,source:"x",evidence:{permalink:"https://x.com/user/status/"+id,media:[slot]}};
    state.timelineItems.push(entry);
    const choice=resolveVideo(slot,[slot],"x",safePlaybackUrl);
    ui.activateInlineVideo(shell,{...choice,source:"x",entry,nativePostUrl:entry.evidence.permalink,playbackUrl:choice.inlinePlaybackUrl,posterUrl});
    return shell;
  }
  function instagram(edit) {
    const shell = makeShell();
    const slot = {
      kind: "video", playbackMode: "inline",
      playbackUrl: "https://instagram.edge-1.fna.fbcdn.net/v/t1/video.mp4?_nc_ht=instagram.edge-1.fna.fbcdn.net&oh=signed_token_00001111222233334444555566667777&oe=ffffffff",
      videoIdentity: { version: 1, recoveryVersion: 1, role: "primary", strength: "native",
        assetRef: "va1_" + "a".repeat(32), generation: 2, candidateRef: "va1_" + "b".repeat(32) },
    };
    const entry = { id: "timeline_" + "a".repeat(32), source: "instagram",
      evidence: { permalink: "https://www.instagram.com/p/Ab_C/", media: [slot] } };
    edit?.(slot, entry);
    state.timelineItems.push(entry);
    const choice = resolveVideo(slot, [slot], entry.source, safePlaybackUrl);
    ui.activateInlineVideo(shell, { ...choice, source: entry.source, entry,
      nativePostUrl: entry.evidence.permalink, playbackUrl: choice.inlinePlaybackUrl });
    return { shell, entry, slot };
  }
  return {ui,requests,events,notices,start,instagram};
}

for(const code of [2,3,4]) test("MP4 error "+code+" tries one HLS alternative after releasing MP4",t=>{
  const f=fixture(t),shell=f.start("12345","both"),old=shell.current;
  old.fail(code);
  assert.deepEqual(f.events,["release","attach"]);
  assert.equal(f.requests.length,0);
  assert.notEqual(shell.current,old);
  shell.current.fail(code);
  assert.deepEqual(f.events,["release","attach","dispose","release"]);
  assert.equal(shell.current.tagName,"A");
  assert.equal(f.requests.length,code===2?1:0);
  if(code===2) assert.equal(f.requests[0].target.candidateRef,"second");
});
test("unsupported HLS goes native without recovery",t=>{
  const f=fixture(t,{supported:false}),shell=f.start("12345","hls");
  assert.equal(shell.current.tagName,"A");
  assert.equal(f.requests.length,0);
});
test("HLS-only disposal is idempotent",t=>{
  const f=fixture(t),shell=f.start("12345","hls");
  f.ui.stopObservingInlineVideoVisibility(shell.current);
  f.ui.stopObservingInlineVideoVisibility(shell.current);
  assert.deepEqual(f.events,["attach","dispose"]);
});

test("resume A after B restores recovery to A exactly once", async t=>{
  const f=fixture(t);
  const control=f.start("100");
  control.current.fail();
  const a=f.start("200"),b=f.start("300");
  assert.equal(a.current.paused,true);
  await a.current.play();
  assert.equal(b.current.paused,true);
  b.current.fail();
  const resumed=a.current;
  resumed.fail();
  resumed.fail();
  assert.deepEqual(f.requests.map(r=>r.id),["100","200"]);
});
test("replacing a Timeline card retires a playing MP4 exactly once without affecting the next card", t => {
  const f = fixture(t);
  const old = f.start("101").current;
  const card = { querySelectorAll: () => [old] };
  let removed = false;
  old.removeAttribute = name => { if (name === "src") removed = true; };
  f.ui.stopObservingInlineVideoVisibilityWithin(card);
  assert.ok(old.paused && removed);
  const next = f.start("202").current;
  f.ui.stopObservingInlineVideoVisibilityWithin(card);
  old.fail();
  assert.equal(next.paused, false);
  assert.deepEqual(f.events, ["release"]);
  assert.deepEqual(f.requests, []);
});

test("detached, paused and retired carousel players cannot recover",async t=>{
  const f=fixture(t);
  const paused=f.start("123");
  paused.current.pause();paused.current.fail();
  const gone=f.start("456");
  gone.current.isConnected=false;gone.current.fail();
  const retired=f.start("789");
  f.ui.stopObservingInlineVideoVisibilityWithin({querySelectorAll:()=>[retired.current]});
  await retired.current.play();retired.current.fail();
  assert.equal(f.requests.length,0);
});

test("Instagram retries a rejected initial load once with only the bound slot and preserves recovery", t => {
  const f = fixture(t);
  const { shell, entry, slot } = f.instagram();
  const original = shell.current;
  assert.equal(original.src, slot.playbackUrl);
  original.fail(4);
  const current = shell.current;
  assert.equal(current.tagName, "VIDEO");
  assert.notEqual(current, original);
  assert.equal(current.src, "/api/timeline/" + entry.id + "/instagram-video?assetRef=" +
    slot.videoIdentity.assetRef + "&generation=2&candidateRef=" + slot.videoIdentity.candidateRef);
  assert.equal(current.controls, true);
  assert.equal(current.paused, false);
  original.fail(4);
  assert.equal(f.requests.length, 0);
  current.fail(4);
  current.fail(4);
  assert.equal(shell.current.tagName, "A");
  assert.deepEqual(f.events, ["release", "release"]);
  assert.equal(f.requests.length, 1);
  assert.equal(f.requests[0].playbackUrl, slot.playbackUrl);
  assert.equal(f.requests[0].target.candidateRef, slot.videoIdentity.candidateRef);
});

for (const reason of ["decode", "network", "aborted", "paused", "hidden", "retired", "other",
  "metadata", "advanced", "removed", "generation", "legacy", "unsigned", "quote", "ad", "unknown host"]) {
  test("Instagram skips local range for " + reason, t => {
    const f = fixture(t);
    const { shell, slot, entry } = f.instagram((slot, entry) => {
      if (reason === "legacy") slot.videoIdentity.strength = "single";
      if (reason === "quote") slot.videoIdentity.role = "quote";
      if (reason === "unsigned") slot.playbackUrl = slot.playbackUrl.split("?")[0];
      if (reason === "ad") entry.id = "ad:example";
      if (reason === "unknown host") slot.playbackUrl = slot.playbackUrl.replace("edge-1", "other");
    });
    const original = shell.current;
    if (reason === "generation") slot.videoIdentity.generation++;
    if (reason === "removed") entry.evidence.media = [];
    if (reason === "paused") original.pause();
    if (reason === "hidden") document.hidden = true;
    if (reason === "retired") f.ui.stopObservingInlineVideoVisibility(original);
    if (reason === "other") f.start("101");
    if (reason === "metadata") original.dispatchEvent(new Event("loadedmetadata"));
    if (reason === "advanced") original.currentTime = 1;
    original.fail({ network: 2, decode: 3, aborted: 1 }[reason] ?? 4);
    assert.ok(shell.current === original || shell.current.tagName === "A");
    if (["aborted", "paused", "retired", "other", "generation", "removed"].includes(reason)) {
      assert.equal(f.requests.length, 0);
    }
  });
}

test("a new card cancels an active Instagram range without recapturing either card", t => {
  const f = fixture(t);
  const { shell } = f.instagram();
  shell.current.fail(4);
  const range = shell.current;
  assert.match(range.src, /instagram-video\?/);
  const other = f.start("201").current;
  assert.equal(range.paused, true);
  range.fail(2);
  assert.equal(other.paused, false);
  assert.equal(f.requests.length, 0);
});
