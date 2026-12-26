import test from "node:test";
import assert from "node:assert/strict";
import { personalFeedback } from "../internal/httpapi/web/personal-value-feedback.js";
export function fixture() {
  let focus;
  const document = { createElement(tag) {
    return { tag, children: [], setAttribute(k,v){this[k]=v}, append(...els){this.children.push(...els)},
      replaceChildren(...els){this.children=els}, focus(opts){assert.ok(opts.preventScroll);focus=this} };
  }};
  return {document, focused:()=>focus};
}
test("pilot controls preserve identity on retry, keyboard escape, undo, manage", async () => {
  const f=fixture(), calls=[];
  let managed=false;
  const root=personalFeedback({...f,item:"a",uuid:()=>"id",manage:()=>managed=true,
    async write(e){calls.push(e);if(calls.length===1)throw Error()}});
  const [toggle,panel,status,undo,retry]=root.children;
  toggle.onclick();assert.equal(f.focused(),panel.children[0]);
  root.onkeydown({key:"Escape",preventDefault(){}});
  assert.ok(panel.hidden);
  toggle.onclick();
  await panel.children[2].onclick();
  assert.match(status.textContent,/Could not/);
  await retry.onclick();
  assert.equal(calls[0],calls[1]);
  assert.equal(calls[1].value,"not-useful");
  assert.equal(f.focused(),toggle);
  await undo.onclick();
  assert.equal(calls[2].action,"undo");
  assert.equal(calls[2].id,"id");
  toggle.onclick();panel.children[3].onclick();
  assert.ok(managed);assert.equal(calls.length,3);
});
