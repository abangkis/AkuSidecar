import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile,mkdir,mkdtemp,writeFile,rm} from 'node:fs/promises';
import {fileURLToPath,pathToFileURL} from 'node:url';
import {join,resolve,sep} from 'node:path';
import {spawnSync} from 'node:child_process';
import {sourceAssets} from './source-assets.mjs';

function browserFixture(spec) {
  const location=new URL('https://www.instagram.com/');
  const window={location,innerHeight,innerWidth,scrollY:0,scrollX:0};
  window.top=window;
  const chrome={runtime:{onMessage:{addListener(){}},sendMessage:async()=>({ok:false})}};
  for(const code of spec.assets)new Function('window','location','chrome',code)(window,location,chrome);
  const registry=globalThis.AkuSourceAdapters,adapter=registry.get('instagram'),primitives=globalThis.AkuCapturePrimitives;
  const compactText=value=>String(value?.innerText??value??'').replace(/\s+/g,' ').trim();
  const {expandSourceContent:expandWindowed,captureVisibleSnapshot}=window.fixture;
  const short='A primary caption preview',full='A primary caption expanded with additional owned source evidence.';
  const rows=[];
  function setup(item){
    location.href='https://www.instagram.com/';
    const button='<button type="button">more</button>';
    const caption='<span dir="auto">'+short+(item.sibling?'':button+(item.ambiguous?button:''))+'</span>';
    const own=item.wrapper?'<div class="caption">'+caption+(item.sibling?button:'')+'</div>':caption;
    const other=item.comment?'<div data-comment-id="comment"><span dir="auto">A much longer comment that must never become the primary caption '+button+'</span></div>':'';
    document.querySelector('main').innerHTML='<article><a href="/fixture_author/">fixture_author</a><a class="post" href="/p/Fixture123/">Post</a>'+(item.comment?'<span dir="auto">'+short+'</span>':own)+other+'</article>';
    const article=document.querySelector('article');let clicks=0;
    for(const control of article.querySelectorAll('button'))control.onclick=()=>{
      clicks++;
      if(item.unresponsive)return;
      const span=article.querySelector('span[dir="auto"]');span.textContent=full;
      control.textContent='less';span.append(control);
      if(item.ownerChanged)article.querySelector('a.post').href='/p/Other123/';
      if(item.routeChanged)location.href='https://www.instagram.com/p/Other123/';
    };
    return {article,clicks:()=>clicks};
  }
  return (async()=>{
    for(const item of [
      {name:'direct detect only',detectOnly:true},
      {name:'wrapped detect only',wrapper:true,detectOnly:true},
      {name:'direct expansion'},
      {name:'wrapped expansion',wrapper:true},
      {name:'sibling control in exact wrapper',wrapper:true,sibling:true},
      {name:'comment control excluded',comment:true},
      {name:'ambiguous controls stay partial',ambiguous:true},
      {name:'expired deadline',expired:true},
      {name:'unresponsive control',unresponsive:true},
      {name:'changed primary identity',ownerChanged:true},
      {name:'changed route',routeChanged:true},
    ]){
      const w=setup(item),deadlineAt=Date.now()+(item.expired?-1:5000);
      const windowed=item.detectOnly ? await primitives.expandContent({container:w.article,adapter,
        readText:root=>adapter.extractText(root,{compactText}),canExpand:()=>false,route:()=>location.href,deadlineAt})
        : await expandWindowed(w.article,'instagram',deadlineAt);
      const windowedText=adapter.extractText(w.article,{compactText});
      const h=setup(item);
      globalThis.AkuWorkerCapturePolicy={allowContentExpansion:!item.detectOnly,deadlineAt:Date.now()+(item.expired?-1:5000)};
      const snapshot=await globalThis.AkuWorkerExtractor.collect(),post=snapshot.posts.find(p=>p.id==='instagram:p:Fixture123');
      rows.push({name:item.name,windowed:{state:windowed.state,expanded:windowed.expanded,
        textCompleteness:primitives.textCompleteness({expansionState:windowed.state}),text:windowedText,clicks:w.clicks()},
        headless:post?{text:post.text,textCompleteness:post.textCompleteness,collapsed:post.textCollapsed,status:post.textStatus,limitations:post.limitations,clicks:h.clicks()}:{rejected:true,clicks:h.clicks()}});
    }
    location.href='https://www.instagram.com/';
    const main=document.querySelector('main');
    const link=id=>'<a class="post" href="/p/'+id+'">Post</a>';
    const card=(id,extra='',caption='I want more')=>'<article><a href="/fixture_author/">fixture_author</a>'+
      link(id)+'<span dir="auto">'+caption+'</span>'+extra+'</article>';
    const capture=async (html,retry=0)=>{
      main.innerHTML=html;
      return captureVisibleSnapshot('instagram',{maxBlocksPerSnapshot:8,maxBlockCharacters:4000,
        qualityRetryBudget:retry,qualityRetrySettleMs:150},window,Date.now()+4000,'quiet',null);
    };
    const cache=adapter.structuredMediaEvidence.runtime();
    const poster='https://fixture.cdninstagram.com/owned.jpg';
    const image={kind:'image',url:poster,width:640,height:480};
    cache.ingestStructured({candidates:[{candidateId:'instagram:post:Cached',media:[image]}]});
    let clicks=0;
    main.onclick=()=>clicks++;
    const conflict=await capture(card('Cached/',link('Other/'),'A valid primary caption <button>more</button>'));
    const conflictLookup=adapter.mediaAcquisition.extractStructuredCandidates(main.firstElementChild).length;
    const headless=await globalThis.AkuWorkerExtractor.collect();
    const first=await capture(card('Aaa/?ref=1',link('Aaa/?ref=2')));
    const firstHeadless=await globalThis.AkuWorkerExtractor.collect();
    const second=await capture(card('Aaa/?ref=3'));
    const pair=await capture(card('Aaa/')+card('Bbb/'));
    const seen=new Set();
    const counts=[first,second,pair].map(s=>globalThis.AkuBoundedCapturePolicy.countNewCandidates(s.blocks,seen));
    const cached=await capture(card('Cached/'));
    const missing=await capture(card('Empty/','<img width="320" height="180">'));
    const pending=capture(card('Initial/','<img width="320" height="180">'),1);
    setTimeout(()=>{main.querySelector('.post').href='/p/Replacement/';},40);
    const swapped=await pending;
    const retry=capture(card('Retry/','<img width="320" height="180">'),1);
    setTimeout(()=>cache.ingestStructured({candidates:[{candidateId:'instagram:post:Retry',media:[image]}]}),40);
    const recovered=await retry;
    const deferred=await capture(card('Late/','<img width="320" height="180">')+card('Neighbor/'));
    main.innerHTML=card('Replacement/');
    cache.ingestStructured({candidates:[{candidateId:'instagram:post:Late',media:[
      {...image,kind:'video',posterUrl:poster,playbackUrl:'https://fixture.cdninstagram.com/owned.mp4'},
    ]}]});
    const enrich=()=>window.fixture.enrichSnapshots('instagram',[deferred],cache);
    const delivered=enrich(),repeat=enrich();
    const reportsMatch=deferred.blocks.every((b,i)=>b.captureQuality===deferred.qualityReports[i]);
    const summarize=s=>s.blocks.map(b=>({id:b.platformId,key:b.captureQuality.candidateKey,text:b.text,
      media:b.media.map(m=>m.kind),outcome:b.mediaRecovery.outcome,count:b.mediaRecovery.recoveredCount,
      evidence:b.captureQuality.evidenceModalities,kind:b.contentKind,attempt:b.captureQuality.attempt}));
    return {rows,short,full,deferred:summarize(deferred),delivered,repeat,reportsMatch,
      retry:summarize(recovered),nativeIds:firstHeadless.posts.map(p=>p.id),rejections:conflict.candidateDiagnostics.rejectedReasons,
      conflict:summarize(conflict),clicks,conflictLookup,headless:headless.rejectionReasons,
      first:summarize(first),counts,cached:summarize(cached),missing:summarize(missing),swapped:summarize(swapped)};
  })();
}

test('real offline DOM uses one guarded Instagram primary-caption implementation in Windowed and Headless',
  {skip:!process.env.AKU_OFFLINE_CHROME&&'Set AKU_OFFLINE_CHROME for isolated Instagram DOM parity.'},async t=>{
    const workspace=fileURLToPath(new URL('../../../../../../',import.meta.url));
    const root=join(workspace,'AkuSidecar','build','instagram-caption-parity');await mkdir(root,{recursive:true});
    const scratch=await mkdtemp(join(root,'fixture-'));
    const assets=await sourceAssets(join(workspace,'AkuBridge'),'instagram');
    const content=await readFile(join(workspace,'AkuBridge','content-script.js'),'utf8');
    const scripts=assets.filter(a=>a.execute).map(a=>a.content);
    scripts.push(await readFile(join(workspace,'AkuBridge','media-acquisition-engine.js'),'utf8'));
    scripts.push(content.replace(/\}\)\(\);\s*$/, 'window.fixture={expandSourceContent,captureVisibleSnapshot,enrichSnapshots};})();'));
    const script='('+browserFixture.toString()+')('+JSON.stringify({assets:scripts})+').then(r=>document.getElementById("result").textContent=JSON.stringify(r)).catch(e=>document.getElementById("result").textContent=JSON.stringify({error:String(e.stack||e)}));';
    const file=join(scratch,'fixture.html');
    await writeFile(file,'<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; script-src \'unsafe-inline\' \'unsafe-eval\'; style-src \'unsafe-inline\'"><base href="https://www.instagram.com/"><style>article{width:600px;min-height:100px}span{display:block}</style><main></main><pre id="result"></pre><script>'+script.replaceAll('</script','<\\/script')+'</script>');
    const profile=join(scratch,'profile'),temp=join(scratch,'temp');await mkdir(temp);
    try{
      const run=spawnSync(process.env.AKU_OFFLINE_CHROME,['--headless','--dump-dom','--virtual-time-budget=20000',
        '--disable-background-networking','--disable-component-update','--no-first-run','--no-default-browser-check',
        '--host-resolver-rules=MAP * ~NOTFOUND','--window-size=1200,900','--user-data-dir='+profile,pathToFileURL(file).href],
      {windowsHide:true,timeout:30000,encoding:'utf8',maxBuffer:8*1024*1024,env:{...process.env,TEMP:temp,TMP:temp}});
      assert.equal(run.status,0,String(run.error??run.stderr).slice(-1000));
      const encoded=run.stdout.match(/<pre id="result">([\s\S]*?)<\/pre>/)?.[1];assert.ok(encoded);
      const result=JSON.parse(encoded.replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&amp;','&'));assert.ok(!result.error,result.error);
      await writeFile(join(scratch,'results.json'),JSON.stringify(result,null,2));
      await t.test('two shortcodes reject capture, expansion and cache lookup',()=>{
        assert.equal(result.headless.ambiguous_identity,1);
        assert.equal(result.rejections.ambiguous_identity,1);
        assert.equal(result.clicks,0);
        assert.deepEqual(result.conflict,[]);
        assert.equal(result.conflictLookup,0);
      });
      await t.test('query variants count once and distinct posts count separately',()=>{
        assert.deepEqual(result.counts,[1,0,1]);
        assert.equal(result.first[0].id,'instagram:p:Aaa');
        assert.deepEqual(result.nativeIds,['instagram:p:Aaa']);
      });
      await t.test('authored more survives without a control',()=>assert.equal(result.first[0].text,'I want more'));
      await t.test('cached media, snapshot and quality agree',()=>{
        const [cached]=result.cached;
        assert.deepEqual(cached.media,['image']);
        assert.equal(cached.outcome,'recovered');
        assert.equal(cached.count,1);
        assert.ok(cached.evidence.includes('image'));
        assert.notEqual(result.missing[0].outcome,'recovered');
      });
      await t.test('a recycled card never inherits the first capture attempt',()=>assert.deepEqual(result.swapped,[]));
      await t.test('a late cache hit on the same post completes the bounded retry',()=>{
        const [block]=result.retry;
        assert.equal(block.id,'instagram:p:Retry');
        assert.equal(block.key,block.id);
        assert.equal(block.attempt,1);
        assert.deepEqual(block.media,['image']);
        assert.equal(block.outcome,'recovered');
        assert.equal(block.count,1);
      });
      await t.test('late video updates only its original snapshot and quality report once',()=>{
        const [late,neighbor]=result.deferred;
        assert.equal(late.id,'instagram:p:Late');
        assert.equal(late.key,late.id);
        assert.equal(late.kind,'video');
        assert.deepEqual(late.media,['video']);
        assert.equal(late.count,1);
        assert.equal(late.outcome,'recovered');
        assert.deepEqual(late.evidence,['text','video']);
        assert.deepEqual(neighbor.media,[]);
        assert.equal(result.reportsMatch,true);
        assert.equal(result.delivered.enrichedBlockCount,1);
        assert.equal(result.repeat.enrichedBlockCount,0);
      });
      for(const row of result.rows){
        if(['changed primary identity','changed route'].includes(row.name)){
          assert.equal(row.windowed.expanded,false,row.name);assert.equal(row.headless.rejected,true,row.name);continue;
        }
        assert.equal(row.windowed.textCompleteness,row.headless.textCompleteness,row.name);
        assert.equal(row.windowed.text,row.headless.text,row.name);
        if(['direct expansion','wrapped expansion','sibling control in exact wrapper'].includes(row.name)){
          assert.equal(row.windowed.text,result.full,row.name);assert.equal(row.headless.textCompleteness,'expanded');
          assert.equal(row.windowed.clicks,1);assert.equal(row.headless.clicks,1);
        }else if(row.name==='unresponsive control'){
          assert.equal(row.headless.textCompleteness,'partial');assert.equal(row.windowed.clicks,1);assert.equal(row.headless.clicks,1);
        }else{
          assert.equal(row.windowed.clicks,0,row.name);assert.equal(row.headless.clicks,0,row.name);
          assert.equal(row.headless.textCompleteness,row.name==='comment control excluded'?'no_collapse_observed':'partial',row.name);
        }
      }
    }finally{
      for(const directory of [profile,temp]){
        assert.ok(resolve(directory).startsWith(resolve(scratch)+sep));
        await rm(directory,{recursive:true,force:true}).catch(()=>{});
      }
    }
  });
