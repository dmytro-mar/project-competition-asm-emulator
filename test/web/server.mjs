// A minimal static server for page tests, so they need neither Go nor a fixed port.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import path from "node:path";

import { web } from "./harness.mjs";

const TYPES = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".css": "text/css",
  ".wasm": "application/wasm",
  ".woff2": "font/woff2",
};

export async function serve() {
  const server = createServer(async (req, res) => {
    const file = path.join(web, decodeURIComponent(new URL(req.url, "http://x").pathname.replace(/\/$/, "/index.html")));

    if (!file.startsWith(web)) {
      res.writeHead(403).end();
      return;
    }

    try {
      const body = await readFile(file);
      res.writeHead(200, { "content-type": TYPES[path.extname(file)] ?? "application/octet-stream" }).end(body);
    } catch {
      res.writeHead(404).end();
    }
  });

  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));

  return {
    url: `http://127.0.0.1:${server.address().port}/`,
    close: () => new Promise((resolve) => server.close(resolve)),
  };
}
