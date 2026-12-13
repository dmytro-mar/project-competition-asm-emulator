import { test, before, after } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";

const skip = browserPath ? false : "no Chrome or Edge installed";

let server;
let browser;

const js = (expression) => browser.evaluate(expression);
const until = (expression) => browser.waitFor(expression);
const money = () => js(`document.getElementById("money").textContent.trim()`);
const installed = (id) => js(`document.querySelector('[data-part="${id}"] .shop-installed') !== null`);

// The old document is marked first, so waiting cannot be fooled by the page that is being left.
async function reload() {
  await js(`window.leaving = true`);
  await browser.open(server.url);
  await until(`!window.leaving && document.getElementById("assembled").textContent !== ""`);
}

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

test("progress survives a reload", { skip }, async () => {
  await js(`document.querySelector('[data-buy="cpu-1khz"]').click()`);
  await until(`document.querySelector('[data-part="cpu-1khz"] .shop-installed') !== null`);
  await js(`window.asmSimulator.editor.source = "; kept across reloads\\n.ORIG x3000\\nHALT\\n.END"`);

  await reload();

  assert.equal(await money(), "60");
  assert.ok(await installed("cpu-1khz"));
  assert.equal(await js(`document.getElementById("clock").options.length`), 3, "the bought CPU is installed again");
  assert.equal(await js(`window.asmSimulator.editor.source`), "; kept across reloads\n.ORIG x3000\nHALT\n.END");
  assert.equal(await js(`document.getElementById("error").textContent`), "");
});

test("a damaged save is ignored and the game starts fresh", { skip }, async () => {
  // The leaving page saves on its way out, so it is stopped from writing over the damage.
  await js(`localStorage.setItem("asm-simulator-save", JSON.stringify({ version: 1, money: -5 })); Storage.prototype.setItem = () => {}`);

  await reload();

  assert.match(await js(`document.getElementById("error").textContent`), /could not be read \(money -5 is not a whole amount\)/);
  assert.equal(await money(), "100");
  assert.ok(await installed("cpu-100hz"));
});

test("reset progress deletes the save after confirming", { skip }, async () => {
  await js(`document.querySelector('[data-buy="ram-8k"]').click()`);
  await until(`document.querySelector('[data-part="ram-8k"] .shop-installed') !== null`);

  await js(`window.confirm = () => false; document.getElementById("reset-progress").click()`);
  assert.ok(await installed("ram-8k"), "cancelling keeps everything");

  await js(`window.leaving = true; window.confirm = () => true; document.getElementById("reset-progress").click()`);
  await until(`!window.leaving && document.getElementById("assembled").textContent.startsWith("Assembled")`);

  assert.equal(await money(), "100");
  assert.ok(await installed("ram-4k"));
  assert.deepEqual(browser.consoleErrors, []);
});

// Browsers send the storage event only to the other tabs, so the page is handed one as if
// another tab had just saved.
test("a tab stops saving once another tab saved the game", { skip }, async () => {
  const before = await js(`localStorage.getItem("asm-simulator-save")`);

  await js(`window.dispatchEvent(new StorageEvent("storage", { key: "asm-simulator-save", newValue: "{}" }))`);
  await js(`document.querySelector('[data-buy="cpu-1khz"]').click()`);
  await until(`document.querySelector('[data-part="cpu-1khz"] .shop-installed') !== null`);

  assert.equal(await js(`localStorage.getItem("asm-simulator-save")`), before, "the other tab's save is kept");
  assert.match(await js(`document.getElementById("save-notice").textContent`), /changed in another tab/);

  await reload();

  assert.equal(await js(`document.getElementById("save-notice").textContent`), "");
  assert.equal(await money(), "100");
});
