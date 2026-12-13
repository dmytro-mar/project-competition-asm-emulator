import { test, before, after } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";
import { buyEverything, installPart } from "./game.mjs";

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

// The status still says "Assembled" from the previous program, so it is cleared first; otherwise
// a test could start the machine before the new sample is loaded and reset.
async function pickSample(name, firstLine) {
  await js(`document.getElementById("assembled").textContent = ""`);
  await js(`document.getElementById("sample").value = "${name}"; document.getElementById("sample").dispatchEvent(new Event("change"))`);
  await until(`window.asmSimulator.editor.source.startsWith(${JSON.stringify(firstLine)}) && document.getElementById("assembled").textContent.startsWith("Assembled")`);
}

test("loads the first sample into the editor", { skip }, async () => {
  assert.equal(await js(`document.getElementById("sample").options.length`), 8);
  assert.match(await js(`window.asmSimulator.editor.source`), /^; Hello world/);
  assert.ok(await js(`document.querySelectorAll(".cm-lineNumbers .cm-gutterElement").length > 5`));
  assert.deepEqual(browser.consoleErrors, []);
});

const clockOptions = () => js(`[...document.getElementById("clock").options].map((o) => o.textContent)`);
const money = () => js(`document.getElementById("money").textContent.trim()`);
const isInstalled = (id) => js(`document.querySelector('[data-part="${id}"] .shop-installed') !== null`);

test("a new player starts with $100 and the starter parts", { skip }, async () => {
  assert.equal(await money(), "100");

  for (const id of ["cpu-100hz", "ram-4k", "monitor-text"]) assert.ok(await isInstalled(id), `${id} installed`);

  assert.deepEqual(await clockOptions(), ["10 Hz", "100 Hz"]);
  assert.ok(await js(`document.getElementById("room").classList.contains("text-display")`));
  assert.ok(!(await js(`document.querySelector('[data-buy="cpu-1khz"]').disabled`)), "affordable from the start");
  assert.equal(await js(`document.querySelector('[data-part="cpu-10khz"] .shop-action').textContent`), "needs Tick 1K");
  assert.ok(await js(`document.querySelector('[data-part="cpu-10khz"]').classList.contains("locked")`));
});

test("every shop card has its picture and description", { skip }, async () => {
  const cards = await js(`[...document.querySelectorAll(".shop-card")].map((card) => {
    const art = card.querySelector("canvas.shop-art");
    const pixels = art.getContext("2d").getImageData(0, 0, art.width, art.height).data;

    return {
      id: card.dataset.part,
      described: card.querySelector(".shop-description").textContent.length > 20,
      drawn: pixels.some((v, i) => i % 4 === 3 && v > 0),
    };
  })`);

  assert.equal(cards.length, 12);
  for (const card of cards) assert.deepEqual(card, { id: card.id, described: true, drawn: true });
});

test("bought parts are installed and owned ones can be swapped back", { skip }, async () => {
  await js(`document.querySelector('[data-buy="cpu-1khz"]').click()`);
  await until(`document.getElementById("clock").options.length === 3`);
  assert.equal(await money(), "60");
  assert.ok(await isInstalled("cpu-1khz"));
  assert.ok(await js(`document.querySelector('[data-buy="monitor-mono"]').disabled`), "$100 is now too much");

  await installPart(browser, "cpu-100hz");
  await until(`document.getElementById("clock").options.length === 2`);
  assert.equal(await money(), "60", "swapping costs nothing");

  await buyEverything(browser);
  assert.ok(!(await js(`document.getElementById("room").classList.contains("text-display")`)));
  assert.deepEqual(await clockOptions(), ["10 Hz", "100 Hz", "1 kHz", "10 kHz", "100 kHz", "1 MHz"]);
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
  await pickSample("hello", "; Hello world");
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);

  await js(`document.getElementById("tab-computer").click()`);
  assert.equal(await js(`document.getElementById("workbench").hidden`), true);
  assert.equal(await js(`document.getElementById("computer").hidden`), false);

  await js(`document.getElementById("start").click()`);
  await until(`document.getElementById("console").textContent.includes("Hello, world!")`);

  await js(`document.getElementById("tab-workbench").click()`);
  assert.equal(await js(`document.getElementById("computer").hidden`), true);
});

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

const breakpointLines = () => js(`window.asmSimulator.editor.breakpointLines()`);

test("clicking a line number toggles its breakpoint", { skip }, async () => {
  await js(`window.asmSimulator.editor.source = [".ORIG x3000", "ADD R0, R0, #1", "ADD R0, R0, #2", "HALT", ".END"].join(String.fromCharCode(10))`);

  await clickLineNumber(2);
  await clickLineNumber(4);
  assert.deepEqual(await breakpointLines(), [2, 4]);
  assert.equal(await js(`document.querySelectorAll(".cm-lineNumbers .cm-gutterElement.cm-breakpoint").length`), 2);

  await clickLineNumber(2);
  assert.deepEqual(await breakpointLines(), [4]);
});

test("breakpoints follow their lines while editing", { skip }, async () => {
  await js(`window.asmSimulator.editor.view.dispatch({ changes: { from: 0, insert: "; added" + String.fromCharCode(10) } })`);
  assert.deepEqual(await breakpointLines(), [5]);

  // Joining line 5 onto line 4 keeps a single breakpoint, on the joined line.
  await clickLineNumber(4);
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

const isWhite = (x, y) =>
  `[...document.querySelector(".room-video").getContext("2d").getImageData(${x}, ${y}, 1, 1).data.slice(0, 3)].every((c) => c === 255)`;

const videoPixel = (x, y) =>
  js(`[...document.querySelector(".room-video").getContext("2d").getImageData(${x}, ${y}, 1, 1).data.slice(0, 3)]`);

test("video memory is drawn on the monitor", { skip }, async () => {
  await js(`document.getElementById("clock").value = "1000000"; document.getElementById("clock").dispatchEvent(new Event("change"))`);
  await pickSample("drawing", "; Drawing");

  // Reset blanks the screen, which shows in the screen's own dark colour.
  await until(`document.querySelector(".room-video").width === 128`);
  assert.deepEqual(await videoPixel(1, 0), [0x43, 0x36, 0x33]);

  await js(`document.getElementById("tab-computer").click(); document.getElementById("start").click()`);
  await until(`document.getElementById("console").textContent.includes("Drawn.")`);
  await js(`new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(true))))`);

  assert.deepEqual(await videoPixel(1, 0), [255, 255, 255], "white outline");
  assert.deepEqual(await videoPixel(5, 5), [255, 0, 0], "red diagonal");
  assert.deepEqual(await videoPixel(6, 5), [0x43, 0x36, 0x33], "untouched pixel");
  assert.deepEqual(await videoPixel(96, 96), [255, 0, 0], "the diagonal just above the popup");
  assert.deepEqual(await videoPixel(0, 97), [255, 255, 255], "the frame of the popup saying Drawn.");
  assert.deepEqual(await videoPixel(123, 123), [255, 255, 255], "the popup covers the diagonal's end");

  await js(`document.getElementById("tab-workbench").click()`);
});

test("keys typed on the computer screen reach the program", { skip }, async () => {
  await pickSample("paint", "; Keyboard paint");

  await js(`document.getElementById("tab-computer").click(); document.getElementById("start").click()`);
  await until(`document.getElementById("console").textContent.includes("c: colour q: quit")`);

  // The program drew its pen before printing, so the help is in the OS's popup at the bottom of the
  // screen, and the console's copy is hidden instead of covering the picture.
  await until(`${isWhite(0, 97)} && ${isWhite(4, 99)}`);
  assert.equal(await js(`getComputedStyle(document.getElementById("console")).visibility`), "hidden");

  await js(`document.getElementById("log").click()`);
  assert.equal(await js(`getComputedStyle(document.getElementById("console")).visibility`), "visible", "the log shows on request");
  await js(`document.getElementById("log").click()`);

  // The keyboard field sends what is typed into it, as the input event does on a real keyboard.
  const type = (text) =>
    js(`(() => { const keys = document.getElementById("keys"); keys.value = ${JSON.stringify(text)}; keys.dispatchEvent(new Event("input")) })()`);

  await type("dd");
  await until(`!${isWhite(0, 97)}`);
  await until(`(() => {
    const data = document.querySelector(".room-video").getContext("2d").getImageData(66, 62, 1, 1).data;
    return data[0] === 255 && data[1] === 255 && data[2] === 255;
  })()`);

  await type("c");
  await until(`document.getElementById("console").textContent.endsWith("Colour 1-4?\\n")`);
  await type("2");
  await type("s");
  await until(`(() => {
    const data = document.querySelector(".room-video").getContext("2d").getImageData(66, 63, 1, 1).data;
    return data[0] === 255 && data[1] === 0;
  })()`);

  await type("q");
  await until(`document.getElementById("console").textContent.includes("Bye.")`);
  await js(`document.getElementById("tab-workbench").click()`);
  assert.deepEqual(browser.consoleErrors, []);
});

test("a text terminal keeps the output on the screen", { skip }, async () => {
  await installPart(browser, "monitor-text");
  await until(`document.getElementById("room").classList.contains("text-display")`);
  await js(`document.getElementById("clock").value = "1000000"; document.getElementById("clock").dispatchEvent(new Event("change"))`);
  await pickSample("drawing", "; Drawing");

  await js(`document.getElementById("tab-computer").click(); document.getElementById("start").click()`);
  await until(`document.getElementById("console").textContent.includes("Drawn.")`);

  assert.equal(await js(`getComputedStyle(document.querySelector(".room-video")).visibility`), "hidden");
  assert.equal(await js(`getComputedStyle(document.getElementById("console")).visibility`), "visible");

  await js(`document.getElementById("tab-workbench").click()`);
  await installPart(browser, "monitor-colour");
  await until(`!document.getElementById("room").classList.contains("text-display")`);
});

test("a program too big for the installed RAM is refused", { skip }, async () => {
  await installPart(browser, "ram-4k");
  await assembleSource(".ORIG x3000\n.BLKW x1001\n.END");
  await until(`document.getElementById("error").textContent !== ""`);

  assert.match(await js(`document.getElementById("error").textContent`), /does not fit: only 4096 words/);

  await installPart(browser, "ram-36k");
  await assembleSource(".ORIG x3000\n.BLKW x1001\n.END");
  await until(`document.getElementById("assembled").textContent.startsWith("Assembled")`);
  assert.deepEqual(browser.consoleErrors, []);
});

const checkSummary = () => js(`document.querySelector(".check-summary")?.textContent ?? ""`);

async function check() {
  await js(`document.getElementById("check-results").replaceChildren(); document.getElementById("check").click()`);
  await until(`document.querySelector(".check-summary") !== null`);
}

test("a challenge is checked and pays its reward once", { skip }, async () => {
  await js(`document.getElementById("tab-challenges").click()`);
  await js(`document.querySelector('[data-challenge="two-lines"] button').click()`);
  await until(`!document.getElementById("challenge-bar").hidden && !document.getElementById("workbench").hidden`);

  assert.match(await js(`window.asmSimulator.editor.source`), /Two lines: print "Hello,"/);

  const before = Number(await money());

  await check();
  assert.equal(await checkSummary(), "0 of 1 cases passed");
  assert.match(await js(`document.querySelector("#check-results li").textContent`), /expected "Hello,⏎World!"\n {2}got ""/);
  assert.equal(Number(await money()), before);

  await js(`window.asmSimulator.editor.source = '.ORIG x3000\\nLEA R0, A\\nPUTS\\nLD R0, NL\\nOUT\\nLEA R0, B\\nPUTS\\nHALT\\nNL .FILL #10\\nA .STRINGZ "Hello,"\\nB .STRINGZ "World!"\\n.END'`);
  await check();
  assert.equal(await checkSummary(), "Passed all 1 case! +$100");
  assert.equal(Number(await money()), before + 100);

  await check();
  assert.equal(await checkSummary(), "Passed all 1 case! Already paid.");
  assert.equal(Number(await money()), before + 100);

  assert.ok(await js(`document.querySelector('[data-challenge="two-lines"]').classList.contains("solved")`));

  await js(`document.getElementById("leave").click()`);
  assert.ok(await js(`document.getElementById("challenge-bar").hidden`));
  assert.deepEqual(browser.consoleErrors, []);
});

test("assembly errors stop a check before it runs", { skip }, async () => {
  await js(`document.getElementById("tab-challenges").click(); document.querySelector('[data-challenge="stairs"] button').click()`);
  await until(`!document.getElementById("challenge-bar").hidden`);

  await js(`window.asmSimulator.editor.source = ".ORIG x3000\\nADD R9, R0, R0\\n.END"; document.getElementById("check").click()`);
  await until(`document.getElementById("asm-errors").textContent.includes("line 2")`);

  assert.equal(await js(`document.getElementById("check-results").textContent`), "");
  await js(`document.getElementById("leave").click()`);
});

const addDigits = ".ORIG x3000\nLD R2, NEG0\nGETC\nADD R1, R0, R2\nGETC\nADD R0, R0, R2\nADD R0, R0, R1\nLD R2, POS0\nADD R0, R0, R2\nOUT\nHALT\nNEG0 .FILL #-48\nPOS0 .FILL #48\n.END";
const solved = (id) => js(`document.querySelector('[data-challenge="${id}"]').classList.contains("solved")`);

// Starting another challenge in the same task as Check leaves no time for the check to finish first.
test("a check pays the challenge it checked, even when another one was opened meanwhile", { skip }, async () => {
  await js(`document.getElementById("tab-challenges").click(); document.querySelector('[data-challenge="add-digits"] button').click()`);
  await until(`!document.getElementById("challenge-bar").hidden`);

  const before = Number(await money());

  await js(`window.asmSimulator.editor.source = ${JSON.stringify(addDigits)};
    document.getElementById("check").click();
    document.querySelector('[data-challenge="shout"] button').click()`);
  await until(`document.querySelector('[data-challenge="add-digits"]').classList.contains("solved")`);

  assert.equal(Number(await money()), before + 250);
  assert.ok(!(await solved("shout")), "shout stays unsolved");
  assert.match(await js(`document.getElementById("challenge-title").textContent`), /Shout/);
  assert.equal(await js(`document.getElementById("check-results").textContent`), "");

  await js(`document.getElementById("leave").click()`);
});

test("leaving during a check raises no error", { skip }, async () => {
  await js(`document.getElementById("tab-challenges").click(); document.querySelector('[data-challenge="two-lines"] button').click()`);
  await until(`!document.getElementById("challenge-bar").hidden`);

  await js(`window.asmSimulator.editor.source = ".ORIG x3000\\nHALT\\n.END";
    document.getElementById("check").click();
    document.getElementById("leave").click()`);
  await new Promise((resolve) => setTimeout(resolve, 500));

  assert.equal(await js(`document.getElementById("error").textContent`), "");
  assert.deepEqual(browser.consoleErrors, []);
});
