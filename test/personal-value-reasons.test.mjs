import test from "node:test";
import assert from "node:assert/strict";
import {reasons} from "../internal/httpapi/web/personal-value-reasons.js";
test("refine once without adding a topic rule",()=>{
 const document={createElement(){return {setAttribute(){}}}};
 const nodes=[];let saved;
 reasons(document)({append:e=>nodes.push(e)}, {id:"a",value:"not-useful"}, e=>saved=e);
 nodes.at(-1).value="Keep grants with clear terms.";
 nodes[1].onclick();
 assert.deepEqual(saved,{id:"a",value:"not-useful",action:"refine",reason:"Too promotional",note:"Keep grants with clear terms."});
});
