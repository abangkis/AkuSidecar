import test from "node:test";
import assert from "node:assert/strict";
import {reviewSearch} from "../internal/httpapi/web/personal-value-search.js";
test("search disclosure preserves exactly the reviewed text, cancellation is final", () => {
 const root={ownerDocument:{createElement(){return {}}},append(x){this.rows.push(x)},replaceChildren(){this.rows=[]}};
 const preview={Query:"startup funding",Destination:"x",Disclosure:"Search can affect recommendations"};
 const calls=[];
 reviewSearch(root,preview,(p,ok)=>calls.push([p.Query,ok]));
 const [source,query,notice,cancel,allow]=root.rows;
 assert.deepEqual([source.textContent,query.textContent,notice.textContent],["x","startup funding",preview.Disclosure]);
 preview.Query="changed";
 cancel.onclick();allow.onclick();
 assert.deepEqual(calls,[["startup funding",false]]);
});
