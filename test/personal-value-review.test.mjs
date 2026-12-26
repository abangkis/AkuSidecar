import test from "node:test";
import assert from "node:assert/strict";
import {showUnderstanding} from "../internal/httpapi/web/personal-value-review.js";
test("standing instructions show their origin and require an explicit unlock", () => {
  const el = () => ({ children: [], append(e) { this.children.push(e); }, replaceChildren() { this.children = []; } });
  const root = el();
  root.ownerDocument = { createElement: el };
  const aspect = {Dimension: "interest:tools", Source: "all"};
  let choice;
  showUnderstanding(root, [{aspect, finding: {State: "lock", Score: 0, Expires: "0001-01-01T00:00:00Z"}}],
    {onAction: (name, key) => choice = [name, key]});
  assert.match(JSON.stringify(root), /Locked by you/);
  assert.match(JSON.stringify(root), /No expiry/);
  root.children.at(-1).children.at(-1).onclick();
  assert.deepEqual(choice, ["Unlock", aspect]);
});
test("redraw drops old evidence",()=>{
 const el=()=>({children:[],append(e){this.children.push(e)},replaceChildren(){this.children=[]}});
 const root=el();root.ownerDocument={createElement:el};
 showUnderstanding(root,[{aspect:{Dimension:"secret"},finding:{Support:["a"]}}],{});
 assert.match(JSON.stringify(root),/secret/);
 showUnderstanding(root,[],{decision:{Reason:"Discovery"}});
 assert.doesNotMatch(JSON.stringify(root),/secret/);
});
