import { test, before, after } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";
import { buyEverything } from "./game.mjs";

const skip = browserPath ? false : "no Chrome or Edge installed";

let server;
let browser;

const js = (expression) => browser.evaluate(expression);
const until = (expression) => browser.waitFor(expression);
const text = (id) => js(`document.getElementById("${id}").textContent`);
const click = (id) => js(`document.getElementById("${id}").click()`);

before(async () => {
  if (skip) return;

  server = await serve();
  browser = await launch();

  await browser.open(server.url);
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);
  await buyEverything(browser);
  await js(`document.getElementById("clock").value = "1000000"; document.getElementById("clock").dispatchEvent(new Event("change"))`);
});

after(async () => {
  await browser?.close();
  await server?.close();
});

async function assembleSource(lines) {
  await js(`window.asmSimulator.editor.source = ${JSON.stringify(lines.join("\n"))}`);
  await js(`document.getElementById("assembled").textContent = ""`);
  await click("assemble");
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);
}

// Clicks the line's number, aimed at the point a player would press, since that decides the line.
async function clickLineNumber(lineNumber) {
  await js(`(() => {
    const cell = [...document.querySelectorAll(".cm-lineNumbers .cm-gutterElement")]
      .find((e) => e.textContent === "${lineNumber}" && e.style.visibility !== "hidden");
    const box = cell.getBoundingClientRect();
    const x = box.left + box.width / 2;
    const y = box.top + box.height / 2;
    document.elementFromPoint(x, y).dispatchEvent(new MouseEvent("mousedown", { bubbles: true, clientX: x, clientY: y }));
  })()`);
}

// The status also counts instructions, so a new stop at the same place still reads differently.
async function runUntil(status) {
  const before = await text("status");

  await click("start");
  await until(`(() => {
    const now = document.getElementById("status").textContent;
    return now !== ${JSON.stringify(before)} && now.startsWith(${JSON.stringify(status)});
  })()`);
}

const markers = (kind) => js(`document.querySelectorAll(".cm-lineNumbers .cm-gutterElement.cm-breakpoint${kind}").length`);

const pcLine = () => js(`document.querySelector(".cm-pc-line")?.textContent ?? null`);
const register = (n) => js(`document.getElementById("registers").textContent.split("\\n")[${n}]`);
const memoryRows = () => js(`document.getElementById("memory").textContent.split("\\n")`);

const LOOP = [".ORIG x3000", "; counts up forever", "LOOP ADD R0, R0, #1", "ADD R1, R1, #2", "BR LOOP", ".END"];

test("Run stops at a breakpoint and shows where", { skip }, async () => {
  await assembleSource(LOOP);
  await clickLineNumber(4);
  await runUntil("Stopped at breakpoint (line 4)");

  assert.equal(await text("start"), "Run");
  assert.equal(await pcLine(), "ADD R1, R1, #2");
  assert.match(await register(0), /^R0 x0001/);
  assert.ok((await memoryRows()).some((row) => row.startsWith("> x3001")));
});

test("Run from a breakpoint continues to the next stop", { skip }, async () => {
  await runUntil("Stopped at breakpoint (line 4)");

  assert.match(await register(0), /^R0 x0002/);
  assert.match(await register(1), /^R1 x0002/);
});

test("Step moves the highlighted line", { skip }, async () => {
  await click("step");
  await until(`document.querySelector(".cm-pc-line")?.textContent === "BR LOOP"`);

  await click("step");
  await until(`document.querySelector(".cm-pc-line")?.textContent === "LOOP ADD R0, R0, #1"`);
});

test("a breakpoint on a line without an instruction is hollow and never stops", { skip }, async () => {
  const program = [".ORIG x3000", "; nothing to stop at", "ADD R0, R0, #1", "HALT", ".END"];

  await js(`window.asmSimulator.editor.source = ${JSON.stringify(program.join("\n"))}`);
  await clickLineNumber(2);
  await clickLineNumber(3);

  // Before assembling, nothing has an address yet.
  assert.equal(await markers(".cm-breakpoint-idle"), 2);

  // New text clears them, so after assembling they are set again: only the instruction is solid.
  await assembleSource(program);
  await clickLineNumber(2);
  await clickLineNumber(3);

  assert.equal(await markers(".cm-breakpoint-idle"), 1);
  assert.equal(await markers(":not(.cm-breakpoint-idle)"), 1);

  await clickLineNumber(3);
  await runUntil("Halted");
});

test("memory can be shown from any address", { skip }, async () => {
  await js(`document.getElementById("address").value = "xFE00"; document.getElementById("memory-at").requestSubmit()`);
  await until(`document.getElementById("memory").textContent.trimStart().startsWith("xFE00")`);
  assert.equal((await memoryRows()).length, 64);

  await js(`document.getElementById("address").value = "nope"; document.getElementById("memory-at").requestSubmit()`);
  await until(`document.getElementById("error").textContent !== ""`);
  assert.match(await text("error"), /not an address/);

  await click("go-pc");
  await until(`document.getElementById("memory").textContent.startsWith(">")`);
  assert.deepEqual(browser.consoleErrors, []);
});

const setClock = (hz) =>
  js(`document.getElementById("clock").value = "${hz}"; document.getElementById("clock").dispatchEvent(new Event("change"))`);

test("the highlight hides while running too fast to follow", { skip }, async () => {
  await assembleSource(LOOP);
  await setClock(1000);

  try {
    await click("start");
    await until(`document.getElementById("status").textContent.startsWith("Running")`);
    await js(`new Promise((done) => setTimeout(() => requestAnimationFrame(() => done(true)), 100))`);
    assert.equal(await pcLine(), null);

    await click("start");
    await until(`document.getElementById("start").textContent === "Run" && document.querySelector(".cm-pc-line") !== null`);
  } finally {
    await setClock(1000000);
  }
});

test("stepping into an OS routine keeps the calling line highlighted", { skip }, async () => {
  await assembleSource([".ORIG x3000", "LD R0, CHAR", "OUT", "HALT", "CHAR .FILL x41", ".END"]);

  await click("step");
  await until(`document.querySelector(".cm-pc-line")?.textContent === "OUT"`);

  await click("step");
  await until(`document.getElementById("registers").textContent.includes("PC x0")`);
  await js(`new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(true))))`);
  assert.equal(await pcLine(), "OUT");
});
