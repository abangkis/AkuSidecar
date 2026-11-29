import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";

const source = path => fs.readFileSync(new URL(path, import.meta.url), "utf8");
const view = source("../internal/httpapi/web/reader-helper-status.js");
const content = source("../ui-reader-broker/content.js");
const worker = source("../ui-reader-broker/service-worker.js");
const origin = "http://127.0.0.1:11122";
const tick = () => new Promise(setImmediate);

function fixture({ native, active = true, disconnect, disconnectAfterStart, legacy, brokenDelivery, denyStorage } = {}) {
  const calls = [], replies = [], messages = [], listeners = [];
  const elements = new Map(), storage = new Map();
  const sender = {id:"extension", tab:{id:7}, documentId:"doc", frameId:0, url:origin+"/"};
  let receive, notify, click, counter = 0;
  const chrome = {
    runtime:{id:sender.id, onMessage:{addListener(fn){receive=fn;}},sendNativeMessage(host, req){
      calls.push(req); return native(req);
    }},
    tabs:{onRemoved:{addListener(){}},get:async()=>({active,windowId:1}),async sendMessage(id,message,target){
      assert.equal(id,7); assert.equal(target.documentId,"doc");
      if(brokenDelivery) throw Error("diagnostic channel unavailable");
      notify(message,sender);
    }},
    windows:{get:async()=>({focused:true})},
  };
  vm.runInNewContext(worker,{chrome,URL,performance,console:{info(){}}});
  const location = {origin, pathname:"/"};
  const window = {addEventListener(type,fn){if(type==="message") listeners.push(fn);},postMessage(data,target){
    assert.equal(target,origin);
    if(brokenDelivery && data.type==="AKU_BROWSER_READER_HELPER_STATUS") throw Error("diagnostic sink unavailable");
    messages.push(data);
    for(const fn of listeners) fn({source:window,origin,data});
  }};
  window.top=window;
  const document={visibilityState:"visible",addEventListener(type,fn){if(type==="click")click=fn;},getElementById(id){
    if(!elements.has(id)) elements.set(id,{textContent:""});
    return elements.get(id);
  }};
  const page={window,document,location,sessionStorage:{
    getItem:key=>storage.get(key)??null,
    setItem(key,value){if(denyStorage)throw Error("storage unavailable");storage.set(key,value);},
  }};
  vm.runInNewContext(view,page);
  vm.runInNewContext(content,{window,document,location,setTimeout(){},
    crypto:{randomUUID:()=>(++counter).toString(16).padStart(32,"0")},
    chrome:{runtime:{id:sender.id,onMessage:{addListener(fn){notify=fn;}},sendMessage(req){
      if(disconnect) throw Error("private transport detail");
      if(legacy) return Promise.resolve({ok:true});
      return new Promise((resolve,reject)=>{
        receive(req,sender,value=>{replies.push(value);resolve(value);});
        if (disconnectAfterStart) setImmediate(()=>reject(Error("worker disconnected")));
      });
    }}},
  });
  return {calls,replies,messages,storage,
    read:()=>["id","phase","outcome"].map(s=>document.getElementById("reader-helper-"+s).textContent),
    click(){
      const link={dataset:{akuNativePost:"x"},href:"https://example.invalid/private"};
      click({isTrusted:true,button:0,target:{closest:()=>link}});
      return link.dataset.akuReaderRequest;
    },
    reload(){elements.clear();listeners.length=0;vm.runInNewContext(view,page);},
  };
}

test("latest request wins across overlapping helper calls and Settings reload",async()=>{
  const pending=new Map();
  const f=fixture({native:req=>new Promise(resolve=>pending.set(req.requestId,resolve))});
  const a=f.click();
  assert.deepEqual(f.read(),[a,"broker_dispatch","pending"]);
  await tick();
  assert.deepEqual(f.read(),[a,"helper_start","pending"]);
  const b=f.click();await tick();
  pending.get(b)({ok:true});await tick();
  pending.get(a)({ok:false,message:"private old failure"});await tick();
  assert.deepEqual(f.read(),[b,"helper_result","accepted"]);
  assert.equal(f.calls.length,2);
  assert.equal(f.storage.size,1);
  assert.doesNotMatch([...f.storage.values()][0],/private|example|message|url|source/);
  f.reload();
  assert.deepEqual(f.read(),[b,"helper_result","accepted"]);
});

test("a reload with a pending helper marks the result unknown",async()=>{
  const f=fixture({native:()=>new Promise(()=>{})});
  const id=f.click();await tick();f.reload();
  assert.deepEqual(f.read(),[id,"helper_start","result_unknown"]);
});

test("rejection, native transport error and failure before helper admission are distinct",async()=>{
  for(const [options,phase,outcome,n] of [
    [{native:async()=>({ok:false,message:"private refusal"})},"helper_result","rejected",1],
    [{native:async()=>{throw Error("private host error");}},"helper_result","transport_error",1],
    [{active:false},"broker_admission","rejected",0],
    [{disconnect:true},"broker_dispatch","transport_error",0],
    [{disconnectAfterStart:true,native:()=>new Promise(()=>{})},"helper_start","result_unknown",1],
    [{legacy:true},"broker_dispatch","result_unknown",0],
  ]){
    const f=fixture(options),id=f.click();await tick();
    assert.deepEqual(f.read(),[id,phase,outcome]);
    assert.equal(f.calls.length,n);
    assert.doesNotMatch([...f.storage.values()][0],/private|example|message|url|source/);
  }
});

test("losing diagnostics preserves one native call and the original helper reply",async()=>{
  for(const reply of [{ok:true},{ok:false,message:"private refusal"}]){
    const f=fixture({native:async()=>reply,brokenDelivery:true});
    f.click();await tick();
    assert.equal(f.calls.length,1);
    assert.equal(f.replies[0].helperReply,reply);
    assert.equal(f.messages.find(m=>m.type==="AKU_BROWSER_NATIVE_POST_OPEN_FAILED")?.message,reply.message);
  }
  const f=fixture({native:async()=>({ok:true}),denyStorage:true});
  const id=f.click();await tick();
  assert.deepEqual(f.read(),[id,"helper_result","accepted"]);
});

test("Settings Diagnostics exposes the readout and loads its renderer",()=>{
  const html=source("../internal/httpapi/web/index.html");
  const panel=html.match(/<legend>Diagnostics<\/legend>([\s\S]*?)<\/fieldset>/)[1];
  for(const name of ["empty","fields","id","phase","outcome"]) assert.ok(panel.includes('id="reader-helper-'+name+'"'));
  assert.ok(html.includes('src="/reader-helper-status.js"'));
});
