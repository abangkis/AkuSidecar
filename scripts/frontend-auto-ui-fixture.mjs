// Accountless full embedded-app acceptance; launched under the Go-owned tree.
import assert from "node:assert/strict";
import { writeFile } from "node:fs/promises";
import { join } from "node:path";
import { launchChrome } from "../internal/collection/workerassets/owned/chrome.mjs";
const [chromePath, root, artifacts, origin] = process.argv.slice(2);
assert.ok(chromePath && root && artifacts && /^http:\/\/127\.0\.0\.1:\d+$/.test(origin));
let browser;
const results=[];
try {
 browser=await launchChrome({chromePath,profilePath:join(root,'profile')});const page=await browser.createTemporaryPage();const errors=[];
 process.stderr.write("Chrome PID " + browser.pid + " profile " + browser.profilePath + "\n");
 page.on(event=>{
  if(event.method==='Runtime.exceptionThrown')errors.push(event.params.exceptionDetails?.exception?.description||event.params.exceptionDetails?.text||'exception');
  if(event.method==='Page.javascriptDialogOpening'){
   errors.push("Unexpected browser dialog");
   void page.send('Page.handleJavaScriptDialog',{accept:false});
  }
 });
 async function until(expression){for(let i=0;i<180;i++){if(await page.evaluate(expression))return;await new Promise(r=>setTimeout(r,50));}const diagnostic=await page.evaluate(`({notice:document.querySelector('#provider-notice')?.textContent,dialogs:[...document.querySelectorAll('dialog[open]')].map(x=>x.id),buttons:[...document.querySelectorAll('.feedback-actions button')].map(x=>({text:x.textContent,disabled:x.disabled,pressed:x.getAttribute('aria-pressed')}))})`);await shot('failure');throw Error('UI state timeout: '+expression+' exceptions='+JSON.stringify(errors)+' diagnostic='+JSON.stringify(diagnostic));}
 async function settleLayout(){await page.evaluate(`new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(()=>resolve(true))))`);}
 async function click(selector){await settleLayout();await page.evaluate(`document.querySelector(${JSON.stringify(selector)}).scrollIntoView({block:'center',behavior:'instant'})`);await settleLayout();const p=await page.evaluate(`(()=>{const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return{x:r.x+r.width/2,y:r.y+r.height/2}})()`);await page.send('Input.dispatchMouseEvent',{type:'mousePressed',button:'left',clickCount:1,...p});await page.send('Input.dispatchMouseEvent',{type:'mouseReleased',button:'left',clickCount:1,...p});}
 async function shot(name){await writeFile(join(artifacts,name+'.png'),Buffer.from((await page.send('Page.captureScreenshot',{format:'png'})).data,'base64'));}
 for(const[label,width,height]of[['desktop',1440,1000],['mobile',390,844]]){
  await page.send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:label==='mobile'});await page.navigate(origin);await until(`document.querySelector('#runtime-version')?.textContent.includes('go') && document.querySelector('#result-items .presentable-item')`);
  await until(`!document.querySelector('#timeline-panel')?.classList.contains('hidden')`);
  const why='#result-items .recommendation-why';
  await click(why+' summary');
  await until(`document.querySelector('${why}')?.open && document.querySelector('${why}').textContent.includes('Why this?')`);
  await until(`!!document.querySelector('#result-items .source-layout-card:not(.hidden)')`);
  const more='.feedback-actions > button:first-child',less='.feedback-actions > button:nth-of-type(2)';await click(less);await until(`document.querySelector('${less}')?.getAttribute('aria-pressed')==='true'`);await click(more);await until(`document.querySelector('${more}')?.getAttribute('aria-pressed')==='true'`);
  await page.evaluate(`document.querySelector('${more}').focus()`);assert.equal(await page.evaluate(`document.activeElement===document.querySelector('${more}')`),true);
  await until(`document.querySelector('${why}')?.open`);
  await click(why+' summary');
  const toggle='#result-items .presentation-toggle';
  await click(toggle);
  await until(`document.querySelector('#result-items .item-layout-view:not(.hidden) .brief-evidence summary')?.textContent.includes('Capture details')`);
  await click(toggle);
  await until(`!!document.querySelector('#result-items .source-layout-card:not(.hidden)')`);
  await shot(label+'-timeline');
  const hide = '#result-items .hide-timeline-post', undoHide = '#result-items .timeline-post-hidden button';
  const menu = '#result-items .post-screenshot-menu-button';
  await click(menu);
  await click(hide);
  await until(`document.activeElement.matches('${undoHide}') && !document.querySelector('#result-items .presentable-item')`);
  assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), true);
  await click(undoHide);
  await until(`document.activeElement.matches('${menu}') && document.querySelector('${more}')?.getAttribute('aria-pressed') === 'true'`);
  const read='.memory-read-later-button', confirm='.read-later-confirmation';
  if(label==='desktop'){
   await click(read);
   await until(`document.activeElement.matches('${confirm} .text-button')`);
   await click(confirm+' .text-button');
   assert.ok(await page.evaluate(`document.activeElement.matches('${read}') && !document.querySelector('${confirm}')`));
   await click(read);
   await click(confirm+' .primary-button');
   await until(`document.querySelector('${read}')?.textContent==='Saved'`);
  }
  assert.ok(await page.evaluate(`document.querySelector('${read}').disabled && document.querySelector('${read}').textContent==='Saved'`));
  await click('#settings-view-button');await until(`!document.querySelector('#settings-panel').classList.contains('hidden')`);
  await click('[data-settings-nav="recommendations"]');
  await click('#reader-rules summary');
  await until(`document.querySelector('#reader-rules').open && (document.querySelector('[data-rules-list]').childElementCount || document.querySelector('[data-rules-status]').textContent==='No rules yet.')`);
  await page.evaluate(`document.querySelector('#reader-rules [name=topic]').value='test-${label}'`);
  await click('#reader-rules [name=enabled]');
  await click('#reader-rules button[type=submit]');
  await until(`document.querySelector('[data-rules-list]').textContent.includes('Active · test-${label}')`);
  assert.equal(await page.evaluate('document.documentElement.scrollWidth <= innerWidth'),true);
  await click('#reader-rules summary');
  await until(`document.querySelector('[data-rules-list]').childElementCount===0`);
  await click('[data-settings-nav="sources"]');
  await page.evaluate(`(()=>{const field=document.querySelector('#timeline-capacity');field.value=field.value==='12'?'13':'12';field.dispatchEvent(new Event('input',{bubbles:true}));field.dispatchEvent(new Event('change',{bubbles:true}));})()`);
  await until(`!document.querySelector('#save-runtime-settings').disabled`);await shot(label+'-settings-dirty');
  await click('#save-runtime-settings');await until(`document.querySelector('#runtime-settings-status').textContent.startsWith('Saved') && document.querySelector('#save-runtime-settings').disabled`);
  await click('#session-view-button');await until(`document.querySelector('#result-items .presentable-item')`);assert.equal(await page.evaluate(`document.querySelector('.memory-read-later-button').textContent`),'Saved');
  await click('#inbox-view-button');await until(`!document.querySelector('#inbox-panel').classList.contains('hidden')`);
  await click('#library-view-button');await until(`!document.querySelector('#library-panel').classList.contains('hidden') && document.querySelector('#library-results .library-card-shell')`);
  await shot(label+'-library');
  await click('#topics-view-button');await until(`!document.querySelector('#topics-panel').classList.contains('hidden')`);
  await click('#session-view-button');await until(`document.querySelector('#result-items .presentable-item')`);
  await page.evaluate(`document.querySelector('.timeline-content-context-anchor').scrollIntoView({block:'center',behavior:'instant'})`);await settleLayout();
  {
   await until(`document.querySelector('.timeline-content-context-tab').classList.contains('is-visible')`);
   await click('.timeline-content-context-tab');await until(`document.querySelector('#timeline-content-context-drawer').getAttribute('aria-hidden')==='false' && document.querySelector('#timeline-content-context-body').textContent.includes('No related local context found.')`);
   await shot(label+'-context');await click('#timeline-content-context-close');await until(`document.querySelector('#timeline-content-context-drawer').getAttribute('aria-hidden')==='true'`);
  }
  assert.equal(await page.evaluate('document.documentElement.scrollWidth <= innerWidth'),true);results.push({viewport:label,width,height,bootstrap:true,feedback:true,readLater:true,settingsDirtySave:true,navigation:true,librarySavedRead:true,topicsNavigation:true,context:'open-close',noOverflow:true});
 }
 assert.deepEqual(errors,[]);await page.close();await writeFile(join(artifacts,'result.json'),JSON.stringify({status:'passed',scope:'actual embedded app, real disposable Store/Engine/HTTP, offline provider, no scheduler/capture/profile',results},null,2));console.log(JSON.stringify({status:'passed',results}));
}finally{if(browser)await browser.close();}
