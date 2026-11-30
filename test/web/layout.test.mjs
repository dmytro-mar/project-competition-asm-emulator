import { test } from "node:test";
import assert from "node:assert/strict";

import { browserPath, launch } from "./browser.mjs";
import { serve } from "./server.mjs";

const skip = browserPath ? false : "no Chrome or Edge installed";

// A 1266 px window at 125% scaling is a common laptop setup that the first layout did not fit.
const windows = [
  { name: "laptop at 125%", width: 1266, height: 940, scale: 1.25, layout: "wide" },
  { name: "desktop", width: 1920, height: 960, scale: 1, layout: "wide" },
  { name: "small window", width: 1024, height: 700, scale: 1, layout: "stacked" },
  { name: "phone", width: 390, height: 800, scale: 3, layout: "stacked" },
];

for (const window of windows) {
  test(`fits a ${window.name} window`, { skip }, async () => {
    const server = await serve();
    const browser = await launch(window);

    try {
      await browser.open(server.url);
      await browser.waitFor(`document.getElementById("assembled").textContent.startsWith("Assembled")`);

      const fit = await browser.evaluate(`(() => {
        const root = document.documentElement;
        const dpr = window.devicePixelRatio;
        const px = parseFloat(root.style.getPropertyValue("--px")) * dpr;
        const insideFrames = [...document.querySelectorAll(".frame button, .frame select, .frame pre, #editor")].every((e) => {
          return e.getBoundingClientRect().right <= e.closest(".frame").getBoundingClientRect().right + 0.5;
        });

        return {
          layout: root.dataset.layout,
          wholeDevicePixels: Math.abs(px - Math.round(px)) < 1e-6,
          horizontalScroll: root.scrollWidth > root.clientWidth,
          insideFrames,
        };
      })()`);

      assert.deepEqual(fit, { layout: window.layout, wholeDevicePixels: true, horizontalScroll: false, insideFrames: true });

      if (window.layout === "wide") {
        assert.equal(await browser.evaluate(`document.documentElement.scrollHeight <= innerHeight`), true);
      }

      await browser.evaluate(`document.getElementById("tab-computer").click()`);
      const keyboardBottom = await browser.evaluate(`document.getElementById("keys").getBoundingClientRect().bottom`);
      assert.ok(keyboardBottom <= window.height, `keyboard ends at ${keyboardBottom}, below the ${window.height} px window`);
    } finally {
      await browser.close();
      await server.close();
    }
  });
}
