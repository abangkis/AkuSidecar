import test from "node:test";
import assert from "node:assert/strict";
import {showUnderstanding} from "../internal/httpapi/web/personal-value-review.js";
test("redraw drops old evidence",()=>{
 const el=()=>({children:[],append(e){this.children.push(e)},replaceChildren(){this.children=[]}});
 const root=el();root.ownerDocument={createElement:el};
 showUnderstanding(root,[{aspect:{Dimension:"secret"},finding:{Support:["a"]}}],{});
 assert.match(JSON.stringify(root),/secret/);
 showUnderstanding(root,[],{decision:{Reason:"Discovery"}});
 assert.doesNotMatch(JSON.stringify(root),/secret/);
});
