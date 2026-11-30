// Drives a headless Chrome or Edge through the DevTools protocol, so page tests run against
// a real browser without any npm dependency. Tests skip when no browser is installed.
import { spawn } from "node:child_process";
import { existsSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";

const CANDIDATES = [
  process.env.CHROME_PATH,
  "C:/Program Files/Google/Chrome/Application/chrome.exe",
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  "/usr/bin/google-chrome",
  "/usr/bin/chromium",
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
];

export const browserPath = CANDIDATES.find((p) => p && existsSync(p));

export async function launch({ width = 1400, height = 1000, scale = 1 } = {}) {
  const profile = mkdtempSync(path.join(tmpdir(), "asm-sim-browser-"));
  const proc = spawn(browserPath, [
    "--headless=new",
    "--disable-gpu",
    "--hide-scrollbars",
    "--no-first-run",
    "--disable-breakpad",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "about:blank",
  ]);

  const wsUrl = await new Promise((resolve, reject) => {
    let log = "";
    proc.stderr.on("data", (chunk) => {
      log += chunk;
      const match = log.match(/DevTools listening on (ws:\/\/\S+)/);
      if (match) resolve(match[1]);
    });
    proc.on("exit", () => reject(new Error(`browser exited:\n${log}`)));
  });

  const port = new URL(wsUrl).port;
  const targets = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
  const page = targets.find((t) => t.type === "page");

  const socket = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve) => socket.addEventListener("open", resolve, { once: true }));

  let lastId = 0;
  const pending = new Map();
  const consoleErrors = [];

  socket.addEventListener("message", (event) => {
    const msg = JSON.parse(event.data);

    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) reject(new Error(msg.error.message));
      else resolve(msg.result);
    }

    if (msg.method === "Runtime.exceptionThrown") consoleErrors.push(msg.params.exceptionDetails.exception?.description);
    if (msg.method === "Runtime.consoleAPICalled" && msg.params.type === "error") {
      consoleErrors.push(msg.params.args.map((a) => a.value ?? a.description).join(" "));
    }
  });

  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = ++lastId;
      pending.set(id, { resolve, reject });
      socket.send(JSON.stringify({ id, method, params }));
    });

  await send("Runtime.enable");
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: scale, mobile: width < 700 });

  async function evaluate(expression) {
    const { result, exceptionDetails } = await send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);

    return result.value;
  }

  return {
    consoleErrors,
    evaluate,

    async open(url) {
      await send("Page.navigate", { url });
    },

    // An expression that throws counts as not yet true: right after navigating, the old or a
    // half-loaded document can lack the elements it reads. The last error is kept for the timeout.
    async waitFor(expression, ms = 10000) {
      const deadline = Date.now() + ms;
      let failure = null;

      for (;;) {
        try {
          if (await evaluate(expression)) return;
          failure = null;
        } catch (err) {
          failure = err;
        }

        if (Date.now() > deadline) {
          throw new Error(`timed out waiting for: ${expression}${failure ? ` (${failure.message})` : ""}`);
        }

        await new Promise((resolve) => setTimeout(resolve, 50));
      }
    },

    async screenshot() {
      const { data } = await send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
      return Buffer.from(data, "base64");
    },

    async close() {
      socket.close();
      proc.kill();
      await new Promise((resolve) => proc.once("exit", resolve));

      // Chrome's helper processes can keep writing to the profile for a moment after it exits (on
      // Windows they hold files, on Linux they add them). A leftover temporary folder is harmless,
      // so failing to remove it must not fail the test.
      try {
        rmSync(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 });
      } catch {
        // The system's temporary folder is cleaned up eventually.
      }
    },
  };
}
