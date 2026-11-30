// Saves a screenshot of the Computer screen, running the Hello world sample, at every size in
// screens.mjs, plus index.json with each one's layout. Usage: node test/web/shoot-room.mjs <dir>
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

import { launch } from "./browser.mjs";
import { serve } from "./server.mjs";
import { fileName, screens } from "./screens.mjs";

const dir = process.argv[2];
if (!dir) throw new Error("usage: node test/web/shoot-room.mjs <dir>");

mkdirSync(dir, { recursive: true });

const server = await serve();
const index = [];

for (const screen of screens) {
  const browser = await launch(screen);

  await browser.open(server.url);
  await browser.waitFor(`document.getElementById("assembled").textContent.startsWith("Assembled")`);
  await browser.evaluate(`document.getElementById("tab-computer").click(); document.getElementById("start").click()`);
  await browser.waitFor(`document.getElementById("console").textContent.includes("Hello, world!")`);

  const { layout, k, s, dpr } = await browser.evaluate(`window.asmSimulator.room.layout`);
  const file = `${fileName(screen)}.png`;

  writeFileSync(join(dir, file), await browser.screenshot());
  index.push({ ...screen, file, layout, roomPixel: k / dpr, screenPixel: s / dpr });
  console.log(`${screen.name}: ${layout} layout, display pixel ${s / dpr} CSS px, room pixel ${k / dpr} CSS px`);

  await browser.close();
}

writeFileSync(join(dir, "index.json"), JSON.stringify(index, null, 2));
await server.close();
