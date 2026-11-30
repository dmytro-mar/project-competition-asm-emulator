import { test, before, after } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";
import { screens } from "./screens.mjs";

const skip = browserPath ? false : "no Chrome or Edge installed";

// Only the carpet behind the monitor and the duck sitting on it may share space with other things.
const ALLOWED = new Set(["carpet|monitor", "carpet|duck", "duck|monitor"]);

let server;

before(async () => {
  if (!skip) server = await serve();
});

after(async () => {
  await server?.close();
});

async function measure(browser) {
  return browser.evaluate(`(() => {
    const room = window.asmSimulator.room.layout;
    const canvas = document.querySelector(".room-canvas").getBoundingClientRect();
    const screen = document.getElementById("console").getBoundingClientRect();
    const video = document.querySelector(".room-video").getBoundingClientRect();
    const keys = document.getElementById("keys").getBoundingClientRect();
    const unit = 1 / room.dpr;

    return {
      room,
      unit,
      canvas: { left: canvas.left, top: canvas.top, right: canvas.right },
      screen: { left: screen.left, top: screen.top, width: screen.width, height: screen.height },
      video: { left: video.left, top: video.top, width: video.width, height: video.height },
      keysBottom: keys.bottom,
      innerWidth,
      innerHeight,
      sideways: document.documentElement.scrollWidth > document.documentElement.clientWidth,
    };
  })()`);
}

function problems(m) {
  const found = [];
  const { room } = m;

  if (m.sideways) found.push("the page scrolls sideways");
  if (m.canvas.right > m.innerWidth + 0.5) found.push("the room is wider than the window");
  if (m.keysBottom > m.innerHeight + 0.5) found.push("the keyboard field is below the window");

  for (const r of room.rects) {
    if (r.x < 0 || r.y < 0 || r.x + r.w > room.W || r.y + r.h > room.H) found.push(`${r.name} is outside the room`);
  }

  for (let i = 0; i < room.rects.length; i++) {
    for (let j = i + 1; j < room.rects.length; j++) {
      const a = room.rects[i];
      const b = room.rects[j];
      const overlap = a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;

      if (overlap && !ALLOWED.has([a.name, b.name].sort().join("|"))) found.push(`${a.name} overlaps ${b.name}`);
    }
  }

  const monitor = room.rects.find((r) => r.name === "monitor");
  if (monitor.w <= room.W / 2 && monitor.h <= room.H / 2) found.push("the monitor takes less than half the room");

  const expected = {
    left: m.canvas.left + room.screen.x * m.unit,
    top: m.canvas.top + room.screen.y * m.unit,
    width: room.screen.w * m.unit,
    height: room.screen.h * m.unit,
  };

  for (const key of Object.keys(expected)) {
    if (Math.abs(expected[key] - m.screen[key]) > 0.5) found.push(`the console's ${key} is off the monitor's display`);
    if (Math.abs(expected[key] - m.video[key]) > 0.5) found.push(`the video canvas's ${key} is off the monitor's display`);
  }

  return found;
}

for (const screen of screens) {
  test(`room fits a ${screen.name} window (${screen.width}x${screen.height} at ${screen.scale}x)`, { skip }, async () => {
    const browser = await launch(screen);

    try {
      await browser.open(server.url);
      // The font changes the keyboard field's height, which the room's height depends on.
      await browser.waitFor(`window.asmSimulator?.room && document.fonts.status === "loaded"`);
      await browser.evaluate(`document.getElementById("tab-computer").click()`);
      await browser.waitFor(`window.asmSimulator.room.layout`);
      await browser.evaluate(`new Promise((done) => requestAnimationFrame(() => done(true)))`);

      for (const model of ["lc3", "wide"]) {
        await browser.evaluate(`window.asmSimulator.room.setModel("${model}")`);
        const m = await measure(browser);

        assert.deepEqual(problems(m), [], `${model} monitor, ${m.room.layout} layout`);
        assert.equal(Number.isInteger(m.room.k) && Number.isInteger(m.room.s), true);
      }

      assert.deepEqual(browser.consoleErrors, []);
    } finally {
      await browser.close();
    }
  });
}
