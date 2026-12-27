import test from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import { mergeSection } from "../internal/httpapi/web/settings-sections.js";
import { settingsRefreshPlan } from "../internal/httpapi/web/settings-feature.js";
import { readFrontendAppSource, frontendFunction } from "./fixtures/frontend-source.mjs";
import { buildTimelineReadLaterPath, timelineReadLaterConfirmation } from "../internal/httpapi/web/timeline-memory-state.js";
import { applyReasoningRuntimeResponse } from "../internal/httpapi/web/reasoning-runtime-state.js";
const app = readFrontendAppSource();
function fn(name, next) { return frontendFunction(app, name, next); }
class Element {
  constructor() { this.children=[];this.attributes=new Map();this.listeners=new Map();this.disabled=false;this.textContent="";this.value="";this.checked=false;const c=new Set();this.classList={toggle:(k,v)=>v?c.add(k):c.delete(k),contains:k=>c.has(k)}; }
  append(...values){this.children.push(...values);} setAttribute(k,v){this.attributes.set(k,String(v));} getAttribute(k){return this.attributes.get(k);}
  addEventListener(k,v){this.listeners.set(k,v);} click(){return this.listeners.get("click")?.();}
}
function deferred(){let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};}
function readLaterFixture() {
  const state = { timelineReadLaterInFlight: new Map() };
  const calls = [], errors = [], timers = [];
  const document = { createElement: () => new Control() };
  class Control extends Element {
    constructor() {
      super();
      this.classList.add = name => this.classList.toggle(name, true);
      this.classList.remove = name => this.classList.toggle(name, false);
    }
    focus() { document.activeElement = this; }
    after(bar) { this.bar = bar; bar.isConnected = true; }
    remove() { this.isConnected = false; }
    querySelector(selector) { assert.equal(selector, "button"); return this.children[1].children[0]; }
    scrollIntoView(options) { assert.equal(options.block, "nearest"); }
  }
  let invalidations = 0;
  const context = vm.createContext({
    state, document, buildTimelineReadLaterPath, timelineReadLaterConfirmation,
    window: {
      clearTimeout() {},
      setTimeout(callback, delay) { timers.push({ callback, delay }); return timers.length; },
    },
    api(path, options) {
      const pending = deferred();
      calls.push({ path, options, ...pending });
      return pending.promise;
    },
    invalidateLibraryStorage() { invalidations++; },
    showError(error) { errors.push(error); },
  });
  vm.runInContext(fn("buildTimelineReadLaterAction", "function buildTimelineContentContextAnchor("), context);
  function card(overrides) {
    const entry = { id: "timeline/one", evidence: { text: "Text" }, ...overrides };
    const actions = new Control();
    const [button, status] = context.buildTimelineReadLaterAction(entry, actions).children;
    function open() {
      button.click();
      const bar = actions.bar;
      assert.ok(actions.classList.contains("hidden"));
      assert.equal(bar.getAttribute("role"), "group");
      assert.equal(bar.getAttribute("aria-label"), "Save for later?");
      const [cancel, save] = bar.children[1].children;
      assert.equal(document.activeElement, cancel);
      return { bar, cancel, save };
    }
    return { entry, button, status, actions, open };
  }
  return { state, calls, document, timers, errors, invalidations: () => invalidations, card };
}

test("Read later only saves on explicit confirmation, with local cancellation and focus return", () => {
  const f = readLaterFixture();
  const { button, actions, open } = f.card({ evidence: null });
  const first = open();
  assert.match(first.bar.getAttribute("aria-description"), /only a source reference/);
  button.click();
  assert.equal(actions.bar, first.bar);
  first.cancel.click();
  assert.equal(f.document.activeElement, button);
  assert.ok(!actions.classList.contains("hidden"));
  const second = open();
  first.save.click(); // A late event from the removed confirmation must be ignored.
  assert.ok(second.bar.isConnected);
  let prevented = false;
  second.bar.listeners.get("keydown")({ key: "Escape", preventDefault() { prevented = true; } });
  assert.ok(prevented);
  assert.ok(!second.bar.isConnected);
  assert.ok(!actions.classList.contains("hidden"));
  assert.equal(f.document.activeElement, button);
  assert.equal(f.calls.length, 0);
  assert.equal(f.invalidations(), 0);
});

test("Read later rejects missing IDs, saved items and confirmations invalidated by a refresh", () => {
  const f = readLaterFixture();
  for (const overrides of [{ id: "" }, { id: " " }, { personalMemory: { saved: true } }]) {
    const { button, actions } = f.card(overrides);
    assert.ok(button.disabled);
    button.click();
    assert.equal(actions.bar, undefined);
  }
  const { entry, open, button } = f.card();
  const { bar, save } = open();
  entry.personalMemory = { saved: true };
  f.state.memoryActionRenderers.get(entry)();
  assert.equal(button.textContent, "Saved");
  assert.ok(!bar.isConnected);
  save.click();
  const detached = f.card().open();
  detached.bar.isConnected = false;
  detached.save.click();
  assert.equal(f.calls.length, 0);
});

test("Read later shares one POST and renders completion on a rebuilt card", async t => {
  for (const alreadySaved of [false, true]) await t.test(alreadySaved ? "already saved" : "new save", async () => {
    const f = readLaterFixture();
    const original = f.card();
    const { save, bar } = original.open();
    assert.equal(f.calls.length, 0);
    const result = save.click();
    save.click();
    assert.ok(!bar.isConnected);
    assert.ok(!original.actions.classList.contains("hidden"));
    const replacement = f.card();
    replacement.button.click();
    assert.equal(f.calls.length, 1);
    assert.equal(f.calls[0].path, "/api/timeline/timeline%2Fone/read-later");
    assert.equal(f.calls[0].options.method, "POST");
    for (const { button } of [original, replacement]) {
      assert.ok(button.disabled);
      assert.equal(button.textContent, "Adding…");
    }
    f.calls[0].resolve({ saved: true, alreadySaved, retentionTier: "reference", permanentKeep: false });
    await result;
    assert.equal(f.state.timelineReadLaterInFlight.size, 0);
    assert.equal(f.invalidations(), 1);
    for (const { button, status, entry } of [original, replacement]) {
      assert.equal(entry.personalMemory.saved, true);
      assert.equal(entry.personalMemory.permanentKeep, false);
      assert.equal(button.textContent, "Saved");
      assert.equal(button.getAttribute("aria-pressed"), "true");
      assert.equal(status.getAttribute("aria-live"), "polite");
      assert.equal(status.textContent, alreadySaved ? "Already Saved for later." : "Saved for later.");
    }
    for (const timer of f.timers) { assert.equal(timer.delay, 3500); timer.callback(); }
    assert.equal(replacement.status.textContent, "");
  });
});

test("Read later reports failures, permits retry and preserves focus when the reader moves on", async () => {
  const f = readLaterFixture();
  const { button, status, open } = f.card();
  const first = open().save.click();
  f.calls[0].reject(new Error("offline"));
  await first;
  assert.equal(f.document.activeElement, button);
  assert.equal(button.disabled, false);
  assert.match(status.textContent, /Could not add/);
  const retry = open().save.click();
  const another = f.card({ id: "other" });
  another.button.focus();
  f.calls[1].resolve({});
  await retry;
  assert.equal(f.document.activeElement, another.button);
  assert.equal(f.errors.length, 2);
  assert.equal(f.invalidations(), 0);
  assert.equal(button.textContent, "Read later");
  const last = open().save.click();
  f.calls[2].resolve({ saved: true, permanentKeep: true });
  await last;
  assert.equal(f.invalidations(), 1);
  assert.equal(button.textContent, "Saved");
});
test("Settings admission retains empty-source rejection and explicit AI Hide confirmation",async t=>{
  for(const mode of ['empty','hide','ordinary'])await t.test(mode,async()=>{
    const calls=[],elements=new Map();const $=id=>{if(!elements.has(id))elements.set(id,new Element());return elements.get(id);};
    const state={settingsSections:{active:mode==='empty'?'sources':'ai',validate:()=>true},bootstrap:{settings:{activeSources:['x'],aiDetectionPresentation:'drawer',reasoningProvider:'old'}}};const draft={activeSources:mode==='empty'?[]:['x'],aiDetectionEnabled:true,aiDetectionPresentation:mode==='hide'?'hide':'drawer'};
    const context=vm.createContext({state,$,mergeSection,refreshSettingsDirtyState:()=>{},readSettingsDraft:()=>draft,openResetDialog:k=>calls.push(k),persistSettings:async v=>calls.push(v)});vm.runInContext(fn('saveSettings','function reasoningProfileValue('),context);await context.saveSettings({preventDefault(){}});
    if(mode==='empty'){assert.equal(calls.length,0);assert.match($('#runtime-settings-status').textContent,/at least one/);}else if(mode==='hide'){assert.deepEqual(calls,['ai-hide']);assert.equal(state.pendingSettings.reasoningProvider,'old');}else assert.equal(calls[0].reasoningProvider,'old');
  });
});
test("Settings persistence retains API/runtime/render/refresh ordering and failure output",async t=>{
  for(const failure of [false,true])await t.test(String(failure),async()=>{
    const events=[],elements=new Map(),$=id=>{if(!elements.has(id))elements.set(id,new Element());return elements.get(id);};const current={reasoningProvider:'old'},saved={reasoningProvider:'new',maxScrolls:2,maxItemsPerSource:5,timelineCapacity:24};const state={bootstrap:{settings:current}};
    const context=vm.createContext({state,$,saving:false,performance,settingsRefreshPlan,readSettingsDraft:()=>saved,api:async(path,options)=>{events.push('request');assert.equal(path,'/api/settings');assert.equal(options.body.confirmationPhrase,'EXACT');if(failure)throw Error('offline');return{settings:saved,provider:'new'};},applyReasoningRuntimeResponse:(...args)=>{events.push('runtime');applyReasoningRuntimeResponse(...args);},renderActiveReasoningProvider:()=>events.push('provider'),renderSettings:()=>events.push('settings'),syncOnboardingLearning:()=>events.push('learning'),shouldShowOnboardingLearning:()=>false,refreshTimeline:async()=>events.push('timeline'),settingsDirty:{isDirty:()=>true},renderSettingsDirtyState:()=>events.push('dirty'),showError:()=>events.push('error')});
    vm.runInContext(fn('persistSettings','function renderReasoningProviderControl('),context);const result=await context.persistSettings(saved,'EXACT');assert.deepEqual(events,failure?['dirty','request','error','dirty']:['dirty','request','runtime','provider','settings','learning','timeline','dirty']);assert.equal(result,failure?null:saved);
  });
});
test("Provider activation preserves unrelated dirty fields and rejects nonselectable providers",async t=>{
  for(const allowed of [true,false])await t.test(String(allowed),async()=>{
    const elements=new Map(),$=id=>{if(!elements.has(id))elements.set(id,new Element());return elements.get(id);};$('#onboarding-provider-dialog').close=()=>{};const saved={reasoningProvider:'new'},baseline={reasoningProvider:'old',timelineCapacity:24};let next,refreshes=0,requests=0;
    const context=vm.createContext({$ ,state:{bootstrap:{settings:{reasoningProvider:'old',timelineCapacity:36}}},onboardingProviderEntries:()=>[{name:'new',label:'New'}],providerCanActivate:()=>allowed,api:async()=>{requests++;return{settings:saved};},applyReasoningRuntimeResponse(){},renderActiveReasoningProvider(){},renderReasoningProviderControl(){},renderReasoningProcesses(){},settingsDirty:{getBaselineKey:()=>JSON.stringify(baseline),setBaseline:v=>{next=v;},refresh:()=>refreshes++}});vm.runInContext(fn('activateSettingsReasoningProvider','function skipOnboardingProvider('),context);await context.activateSettingsReasoningProvider('new');assert.equal(requests,allowed?1:0);if(allowed){assert.equal(next.timelineCapacity,24);assert.equal(next.reasoningProvider,'new');assert.equal(refreshes,1);}
  });
});
test("Session cancellation retains cleanup retry polling and successful cleanup order",async t=>{
  for(const fail of [true,false])await t.test(String(fail),async()=>{
    const events=[],state={session:{id:'session/one'},dispatchKey:'key',dispatchRetryAfter:new Map([['one',1]])};const context=vm.createContext({state,console:{warn(){}},api:async(path,options)=>{events.push('cancel');assert.equal(path,'/api/sessions/session%2Fone/cancel');assert.equal(options.method,'POST');return{session:{id:'session/one',status:'cancelled'}};},renderSession:()=>events.push('render'),stopPolling:()=>events.push('stop'),startPolling:()=>events.push('start'),releaseCaptureSurface:async()=>{events.push('release');if(fail)throw Error('cleanup');},showError:()=>assert.fail('unexpected error')});vm.runInContext(fn('cancelSession','function startPolling('),context);await context.cancelSession();assert.deepEqual(events,fail?['cancel','render','stop','release','render','start']:['cancel','render','stop','release','render']);assert.equal(state.session===null,!fail);assert.equal(state.captureCleanupPending,fail?'session/one':undefined);
  });
});
test("Session polling rejects stale session responses and always releases in-flight state",async()=>{
  const wait=deferred(),state={session:{id:'old'},pollInFlight:false};const context=vm.createContext({state,api:()=>wait.promise,releaseCompletedSourceSurfaces:()=>assert.fail('stale response reached cleanup'),showError:()=>assert.fail('unexpected')});vm.runInContext(fn('pollSession','async function releaseCaptureSurface('),context);const poll=context.pollSession();assert.equal(state.pollInFlight,true);state.session={id:'new'};wait.resolve({session:{id:'old',status:'completed'}});await poll;assert.equal(state.session.id,'new');assert.equal(state.pollInFlight,false);
});
test("Bootstrap retains authoritative validation, stale-attempt fencing and existing polling cadence",async t=>{
  for(const mode of ['success','invalid','stale'])await t.test(mode,async()=>{
    const requests=[],events=[],intervals=[],timers=[],elements=new Map(),$=id=>{if(!elements.has(id))elements.set(id,new Element());return elements.get(id);};
    const state={bootstrapAttempt:0,bootstrapController:null,releasedCaptureSources:new Set(),currentView:'timeline'};
    const context={$ ,state,defaultIntent:'intent',BOOTSTRAP_TIMEOUT_MS:45000,BOOTSTRAP_RETRY_MS:3000,AbortController,CustomEvent:class{constructor(type,value){this.type=type;this.detail=value.detail;}},window:{dispatchEvent:e=>events.push(e.detail)},setTimeout:(callback,delay)=>{timers.push({callback,delay});return timers.length;},clearTimeout(){},setInterval:(callback,delay)=>{intervals.push(delay);return intervals.length;},databaseHealthPoller:null,
      api:()=>{const d=deferred();requests.push(d);return d.promise;},xDailyControls:{reset(){}},instagramTrialControls:{reset(){}},installUIActivityTracking(){},recordUIActivity(){},renderSourceControls(){},renderLibrarySourceOptions(){},renderLibrary(){},renderActiveReasoningProvider(){},renderDatabaseHealth(){},renderDeployment(){},setPill(){},renderBridge(){},renderSettings(){},renderTimeline:()=>events.push('timeline'),renderSession(){},onboardingRequiresSetup:()=>false,setView(){},showOnboarding(){},showCalibration(){},pingBridge(){},bridgeActionLoop(){},pollCollectionRuntime(){},pollAutoUpdate(){},pollDatabaseHealth(){},refreshLivingTopicNotificationProjection(){},startPolling(){},clearNotice(){},syncRunButtons(){},showError:()=>events.push('error')};
    vm.createContext(context);vm.runInContext(fn('bootstrap','function renderDeployment('),context);
    const payload={onboarding:{status:'completed'},settings:{},timeline:[],activeSession:null};const first=context.bootstrap();
    if(mode==='stale'){const oldController=state.bootstrapController;const second=context.bootstrap();assert.equal(oldController.signal.aborted,true);requests[1].resolve(payload);await second;requests[0].resolve({...payload,version:'stale'});await first;assert.equal(state.bootstrap,payload);assert.deepEqual(intervals,[30000,2000,15000,60000]);}
    else {requests[0].resolve(mode==='invalid'?{onboarding:{status:'unknown'}}:payload);await first;if(mode==='invalid'){assert.equal(state.bootstrap,undefined);assert.equal(events.includes('ready'),false);assert.equal(timers.at(-1).delay,3000);}else{assert.deepEqual(events,['restoring','rendering','timeline','ready']);assert.deepEqual(intervals,[30000,2000,15000,60000]);}}
    assert.equal(timers[0].delay,45000);
  });
});
