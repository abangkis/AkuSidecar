import assert from 'node:assert/strict';
import test from 'node:test';
import {runInNewContext} from 'node:vm';
import {probeDailyReaderHome, READER_HOME_SURFACE_EXPRESSION} from './daily-reader-home-probe.mjs';
import {ACCOUNT_READY_EXPRESSION, READER_HOME_SAMPLE_EXPRESSION} from './shared/x-native-observation-policy.mjs';

for (const [scenario, samples, counts] of [
  ['ready',['both'],[1,1,1]],
  ['sign_in',['sign_in'],[0,0,0]],
  ['neither',['neither'],[1,0,0]],
  ['alternating',['account_only','profile_only'],[2,1,1]],
  ['close_failed',['both'],[1,1,1]],
]) {
  test('live reader probe: '+scenario, async t => {
    t.mock.timers.enable({apis:['Date'], now:0});
    const targets = new Set(['original']);
    let index = 0;
    let surfaceReads = 0;
    const noop = () => {};
    const transport = {
      reserveSession:noop, releaseSession:noop, reserveTarget:noop, releaseTarget:noop, alive:() => true,
      async call(method, params, session) {
        switch (method) {
          case 'Target.getTargets': return {targetInfos:[...targets].map(targetId => ({targetId}))};
          case 'Target.createTarget':
            assert.deepEqual(params,{url:'https://x.com/home',background:true});
            targets.add('probe'); return {targetId:'probe'};
          case 'Target.attachToTarget':
            assert.equal(params.targetId,'probe'); return {sessionId:'own'};
          case 'Page.enable': assert.equal(session,'own'); return {};
          case 'Runtime.evaluate':
            assert.equal(session,'own');
            if (params.expression === READER_HOME_SURFACE_EXPRESSION) {
              surfaceReads++;
              if (scenario === 'alternating') throw new Error('navigation');
              return {result:{value:scenario === 'sign_in' ? 'sign_in_route' : 'loading_indicator'}};
            }
            assert.equal(params.expression, READER_HOME_SAMPLE_EXPRESSION);
            const value = samples[index++];
            if (index === samples.length) t.mock.timers.setTime(45000);
            return {result:{value}};
          case 'Target.closeTarget':
            assert.equal(params.targetId,'probe');
            if (scenario === 'close_failed') return {success:false};
            targets.delete('probe'); return {success:true};
          default: throw new Error('unexpected operation: '+method);
        }
      },
    };
    const r = await probeDailyReaderHome(transport);
    assert.equal(r.outcome,samples.includes('both') ? 'ready' : 'reader_home_timeout');
    assert.deepEqual([r.homeSamples,r.accountSwitcherVisibleSamples,r.profileLinkVisibleSamples], counts);
    assert.equal(r.pageState,scenario === 'sign_in' ? 'sign_in' : 'home');
    assert.equal(r.cleanup,scenario === 'close_failed' ? 'uncertain' : 'verified');
    assert.equal(surfaceReads,samples.includes('both') ? 0 : 1);
    assert.equal(r.timeoutSurface, scenario === 'sign_in' ? 'sign_in_route' : scenario === 'neither' ? 'loading_indicator' : 'unobserved');
    assert.ok(targets.has('original'));
  });
}

test('timeout snapshot distinguishes visible surfaces and limits output to labels', () => {
  for (const [marker,bodyText,expected] of [
    ['article[data-testid="tweet"]','Something went wrong','timeline_post'],
    ['input[autocomplete="username"]','','sign_in_form'],
    ['a[href="/login"]','','sign_in_prompt'],
    ['[role="progressbar"]','','loading_indicator'],
    ['', 'Something went wrong. Try reloading.', 'error'],
    ['', 'Private page wording', 'other_visible_text'],
    ['', '', 'no_recognized_content'],
  ]) {
    const el = {getBoundingClientRect:() => ({top:1,left:1,right:10,bottom:10,width:9,height:9})};
    const document = {documentURI:'https://x.com/home',body:{innerText:bodyText},
      querySelectorAll:selector => selector.split(', ').includes(marker) ? [el] : []};
    const ctx = {location:new URL(document.documentURI),document,innerHeight:600,innerWidth:800,
      getComputedStyle:() => ({visibility:'visible',display:'block'})};
    assert.equal(runInNewContext(READER_HOME_SURFACE_EXPRESSION,ctx), expected);
    document.documentURI = 'chrome-error://chromewebdata/';
    assert.equal(runInNewContext(READER_HOME_SURFACE_EXPRESSION,ctx), 'browser_error');
  }
});

test('current Home list requires a visible post permalink inside a timeline item', () => {
  const selector = 'main section[aria-labelledby] li [role="link"] a[href*="/status/"]';
  for (const [href,top,expected] of [['/fixture/status/123',1,'timeline_post'],
    ['/fixture/status/123/analytics',1,'other_visible_text'],['/fixture/status/123',900,'other_visible_text']]) {
    const link = {getAttribute:() => href, getBoundingClientRect:() => ({top,left:1,right:40,bottom:top+20,width:39,height:20})};
    const document = {body:{innerText:'Home'}, querySelectorAll:key => key === selector ? [link] : []};
    const context = {location:new URL('https://x.com/home'),document,innerHeight:600,innerWidth:800,
      getComputedStyle:() => ({visibility:'visible',display:'inline'})};
    assert.equal(runInNewContext(READER_HOME_SURFACE_EXPRESSION,context),expected);
  }
});

test('diagnostic and daily gate agree on both generations of Home and reject login pages', () => {
  const legacyMenu = '[data-testid="SideNav_AccountSwitcher_Button"]';
  const legacyProfile = 'a[data-testid="AppTabBar_Profile_Link"]';
  const menu = 'button[aria-label="Account menu"][aria-haspopup]';
  const profile = 'nav a[aria-label="Profile"][href]';
  for (const [url,controls,expected] of [
    ['https://x.com/home',[legacyMenu,legacyProfile],'both'],
    ['https://x.com/home',[menu,profile],'both'],
    ['https://x.com/home',[legacyMenu,profile],'both'],
    ['https://x.com/home',[menu],'account_only'],
    ['https://x.com/home',[profile],'profile_only'],
    ['https://x.com/home',[],'neither'],
    ['https://x.com/i/flow/login',[menu,profile],'sign_in'],
    ['https://x.com/login',[menu,profile],'sign_in'],
    ['https://x.com/explore',[menu,profile],'other_x_page'],
    ['https://example.org/home',[menu,profile],'other_origin'],
  ]) {
    const document = {querySelectorAll:selector => controls.filter(key => selector.split(', ').includes(key))
      .flatMap(() => [{getClientRects:() => []},{getClientRects:() => [{}]}])};
    const context = {location:new URL(url),document,getComputedStyle:() => ({display:'block',visibility:'visible'})};
    assert.equal(runInNewContext(READER_HOME_SAMPLE_EXPRESSION,context), expected);
    assert.equal(runInNewContext(ACCOUNT_READY_EXPRESSION,context), expected === 'both');
    context.getComputedStyle = () => ({display:'none',visibility:'visible'});
    assert.equal(runInNewContext(ACCOUNT_READY_EXPRESSION,context), false);
  }
});
