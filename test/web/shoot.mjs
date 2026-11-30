// Saves screenshots of the page for a visual check: node test/web/shoot.mjs <out-dir>
import { writeFileSync, mkdirSync } from "node:fs";
import path from "node:path";

import { launch } from "./browser.mjs";
import { serve } from "./server.mjs";

const out = process.argv[2] ?? ".";
mkdirSync(out, { recursive: true });

const server = await serve();

const views = [
  { name: "desktop", width: 1400, height: 1000, scale: 1 },
  { name: "desktop-125", width: 1400, height: 1000, scale: 1.25 },
  { name: "phone", width: 390, height: 844, scale: 3 },
];

for (const view of views) {
  const browser = await launch(view);

  try {
    await browser.open(server.url);
    await browser.waitFor(`document.getElementById("assembled")?.textContent.startsWith("Assembled")`);
    writeFileSync(path.join(out, `${view.name}-workbench.png`), await browser.screenshot());

    await browser.evaluate(`document.getElementById("tab-computer").click(); document.getElementById("start").click()`);
    await new Promise((resolve) => setTimeout(resolve, 800));
    writeFileSync(path.join(out, `${view.name}-computer.png`), await browser.screenshot());

    if (browser.consoleErrors.length) console.log(view.name, "console errors:", browser.consoleErrors);
  } finally {
    await browser.close();
  }
}

await server.close();
console.log("saved to", out);
