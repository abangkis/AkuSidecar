import { readFileSync } from "node:fs";
import assert from "node:assert/strict";
import test from "node:test";

const asset = name => readFileSync(new URL("../internal/httpapi/web/" + name, import.meta.url), "utf8");
const css = asset("styles.css");
const options = asset("index.html").match(/<select id="stream-width"[^>]*>([\s\S]*?)<\/select>/)[1];

test("saved stream choices advertise the same width and default font size as the reading column", () => {
  for (const [mode, width, size] of [
    ["compact", 560, 15], ["social", 640, 16], ["comfortable", 760, 17], ["wide", 960, 18],
  ]) {
    const label = options.split('value="' + mode + '">')[1]?.split("<")[0];
    assert.ok(label?.includes(width + " / " + size + " px"), mode);
    const rule = css.split('body[data-stream-width="' + mode + '"] {')[1]?.split("}")[0];
    assert.ok(rule?.includes("--stream-width: " + width + "px"), mode);
    assert.ok(rule?.includes("--stream-font-size: " + size / 16 + "rem"), mode);
  }
});

test("viewport width cannot enlarge stream presets or post text", () => {
  assert.doesNotMatch(css, /--stream-(?:width|font-size):[^;]*vw/);
  assert.match(css, /\.source-layout-content p[^{]*\{[^}]*font-size:\s*var\(--stream-font-size\)/);
  assert.doesNotMatch(css, /\.source-layout-content p[^{]*\{[^}]*font-size:[^;]*vw/);
});
