import { test, before, after } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";

const skip = browserPath ? false : "no Chrome or Edge installed";

let server;
let browser;

const js = (expression) => browser.evaluate(expression);
const until = (expression) => browser.waitFor(expression);

before(async () => {
  if (skip) return;

  server = await serve();
  browser = await launch();

  await browser.open(server.url);
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);
});

after(async () => {
  await browser?.close();
  await server?.close();
});

async function assembleSource(source) {
  await js(`window.asmSimulator.editor.source = ${JSON.stringify(source)}`);
  await js(`document.getElementById("assembled").textContent = ""`);
  await js(`document.getElementById("assemble").click()`);
  await until(`document.getElementById("assembled").textContent !== ""`);
}

test("loads the first sample into the editor", { skip }, async () => {
  assert.equal(await js(`document.getElementById("sample").options.length`), 6);
  assert.match(await js(`window.asmSimulator.editor.source`), /^; Hello world/);
  assert.ok(await js(`document.querySelectorAll(".cm-lineNumbers .cm-gutterElement").length > 5`));
  assert.deepEqual(browser.consoleErrors, []);
});

test("highlights LC-3 tokens", { skip }, async () => {
  await assembleSource(".ORIG x3000\nLOOP ADD R1, R1, #-1 ; comment\n.END");

  const styled = await js(`[...document.querySelectorAll(".cm-line:nth-child(2) span")].map((s) => s.textContent)`);
  assert.deepEqual(styled, ["LOOP", "ADD", "R1", "R1", "#-1", "; comment"]);
});

test("marks assembly errors on their lines", { skip }, async () => {
  await assembleSource(".ORIG x3000\nADD R1, R1, #99\nFOO R2\nHALT\n.END");

  assert.equal(await js(`document.getElementById("assembled").textContent`), "2 errors, nothing loaded");
  assert.deepEqual(await js(`[...document.querySelectorAll(".cm-error-line")].map((l) => l.textContent)`), [
    "ADD R1, R1, #99",
    "FOO R2",
  ]);
  assert.equal(await js(`document.querySelectorAll(".cm-lint-marker-error").length`), 2);
  assert.deepEqual(await js(`[...document.querySelectorAll("#asm-errors button")].map((b) => b.textContent)`), [
    "line 2: #99 does not fit in 5 bits (-16..15)",
    'line 3: unknown instruction "FOO"',
  ]);
});

test("clicking an error moves the cursor to its line", { skip }, async () => {
  await js(`document.querySelectorAll("#asm-errors button")[1].click()`);

  const line = await js(`(() => { const v = window.asmSimulator.editor.view; return v.state.doc.lineAt(v.state.selection.main.head).number })()`);
  assert.equal(line, 3);
});

test("a successful assembly clears the errors", { skip }, async () => {
  await assembleSource(".ORIG x3000\nHALT\n.END");

  assert.equal(await js(`document.querySelectorAll(".cm-error-line, .cm-lint-marker-error, #asm-errors button").length`), 0);
  assert.equal(await js(`document.getElementById("assembled").textContent`), "Assembled 1 words at x3000");
});

test("Ctrl+Enter assembles", { skip }, async () => {
  await js(`window.asmSimulator.editor.source = ".ORIG x3000\\nADD R0, R0, #1\\nHALT\\n.END"`);
  await js(`document.getElementById("assembled").textContent = ""`);
  await js(`document.querySelector(".cm-content").dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, bubbles: true }))`);
  await until(`document.getElementById("assembled").textContent !== ""`);

  assert.equal(await js(`document.getElementById("assembled").textContent`), "Assembled 2 words at x3000");
});

test("the program's output shows on the computer screen", { skip }, async () => {
  await js(`document.getElementById("sample").value = "hello"; document.getElementById("sample").dispatchEvent(new Event("change"))`);
  await until(`window.asmSimulator.editor.source.startsWith("; Hello world")`);
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);

  await js(`document.getElementById("tab-computer").click()`);
  assert.equal(await js(`document.getElementById("workbench").hidden`), true);
  assert.equal(await js(`document.getElementById("computer").hidden`), false);

  await js(`document.getElementById("start").click()`);
  await until(`document.getElementById("console").textContent.includes("Hello, world!")`);

  await js(`document.getElementById("tab-workbench").click()`);
  assert.equal(await js(`document.getElementById("computer").hidden`), true);
});

// Breakpoint gutter cells exist only for lines that have a marker, so clicks are aimed by
// position: at the gutter's x and the target line's y.
async function clickGutterAt(lineNumber) {
  await js(`(() => {
    const view = window.asmSimulator.editor.view;
    const line = view.state.doc.line(${lineNumber});
    const y = view.coordsAtPos(line.from).top + 2;
    const gutter = document.querySelector(".cm-breakpoint-gutter").getBoundingClientRect();
    const target = document.elementFromPoint(gutter.left + gutter.width / 2, y);
    target.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, clientX: gutter.left + gutter.width / 2, clientY: y }));
  })()`);
}

const breakpointLines = () => js(`window.asmSimulator.editor.breakpointLines()`);

test("clicking the gutter toggles breakpoints", { skip }, async () => {
  await js(`window.asmSimulator.editor.source = [".ORIG x3000", "ADD R0, R0, #1", "ADD R0, R0, #2", "HALT", ".END"].join(String.fromCharCode(10))`);

  await clickGutterAt(2);
  await clickGutterAt(4);
  assert.deepEqual(await breakpointLines(), [2, 4]);
  assert.equal(await js(`document.querySelectorAll(".cm-breakpoint-gutter .cm-gutterElement:not([style*=hidden]) .cm-breakpoint").length`), 2);

  await clickGutterAt(2);
  assert.deepEqual(await breakpointLines(), [4]);
});

test("breakpoints follow their lines while editing", { skip }, async () => {
  await js(`window.asmSimulator.editor.view.dispatch({ changes: { from: 0, insert: "; added" + String.fromCharCode(10) } })`);
  assert.deepEqual(await breakpointLines(), [5]);

  // Joining line 5 onto line 4 keeps a single breakpoint, on the joined line.
  await clickGutterAt(4);
  await js(`(() => { const v = window.asmSimulator.editor.view; const l = v.state.doc.line(4); v.dispatch({ changes: { from: l.to, to: l.to + 1 } }) })()`);
  assert.deepEqual(await breakpointLines(), [4]);
});

test("F9 toggles the breakpoint on the cursor line", { skip }, async () => {
  await js(`window.asmSimulator.editor.goToLine(2)`);
  await js(`document.querySelector(".cm-content").dispatchEvent(new KeyboardEvent("keydown", { key: "F9", bubbles: true }))`);
  assert.deepEqual(await breakpointLines(), [2, 4]);
});

test("loading new text clears breakpoints", { skip }, async () => {
  assert.ok((await breakpointLines()).length > 0);

  await js(`window.asmSimulator.editor.source = ".ORIG x3000"`);
  assert.deepEqual(await breakpointLines(), []);
});
