// Runs the real main.wasm in Node with a fake worker scope, so the message protocol can be
// tested without a browser. Each test file runs in its own process, which matters because
// the Go runtime can only be started once per process.
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";
import path from "node:path";

export const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../web");

const handlers = [];
export const outbox = [];
let waiters = [];

export async function startWorker() {
  createRequire(import.meta.url)(path.join(web, "wasm_exec.js"));

  globalThis.addEventListener = (type, fn) => handlers.push(fn);
  globalThis.postMessage = (msg) => {
    outbox.push(structuredClone(msg));
    waiters = waiters.filter((check) => !check());
  };

  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(readFileSync(path.join(web, "main.wasm")), go.importObject);
  go.run(instance);

  return waitFor((m) => m.type === "ready");
}

export function send(data) {
  handlers.forEach((fn) => fn({ data: structuredClone(data) }));
}

export function waitFor(pred, ms = 3000) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("timed out waiting for a message")), ms);
    const check = () => {
      const msg = outbox.find(pred);
      if (!msg) return false;

      clearTimeout(timer);
      resolve(msg);
      return true;
    };

    if (!check()) waiters.push(check);
  });
}

let lastId = 0;

export async function call(type, fields = {}) {
  const id = ++lastId;
  send({ id, type, ...fields });

  return waitFor((m) => m.type === "reply" && m.id === id);
}

export function snapshots(since = 0) {
  return outbox.slice(since).filter((m) => m.type === "state").map((m) => JSON.parse(m.snapshot));
}

export function lastSnapshot() {
  return snapshots().at(-1);
}

export function outputSince(mark) {
  return snapshots(mark).map((s) => s.output).join("");
}

export const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
