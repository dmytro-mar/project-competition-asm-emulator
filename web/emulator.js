"use strict";

// The emulator runs in a Web Worker so a busy CPU never blocks the page. Every command
// resolves or rejects with the worker's reply; state arrives separately as snapshots.
function createEmulator(workerUrl = "worker.js") {
  const worker = new Worker(workerUrl);
  const pending = new Map();
  const listeners = new Set();
  let nextId = 1;

  const send = (type, fields = {}) =>
    new Promise((resolve, reject) => {
      const id = nextId++;
      pending.set(id, { resolve, reject });
      worker.postMessage({ id, type, ...fields });
    });

  const failAll = (error) => {
    for (const { reject } of pending.values()) reject(error);
    pending.clear();
  };

  return new Promise((resolve, reject) => {
    worker.addEventListener("message", ({ data }) => {
      switch (data.type) {
        case "ready":
          resolve(api(data.version));
          break;

        case "reply": {
          const request = pending.get(data.id);
          if (!request) break;

          pending.delete(data.id);
          if (data.error) request.reject(Object.assign(new Error(data.error), { errors: data.errors ?? [] }));
          else request.resolve(data.result);
          break;
        }

        case "state": {
          const snapshot = JSON.parse(data.snapshot);
          if (data.screen) snapshot.screen = new Uint16Array(data.screen.buffer);

          for (const listener of listeners) listener(snapshot);
          break;
        }

        case "fatal": {
          const error = new Error(data.error);
          failAll(error);
          reject(error);
          break;
        }
      }
    });

    worker.addEventListener("error", (event) => {
      const error = new Error(event.message || "emulator worker failed to start");
      failAll(error);
      reject(error);
    });
  });

  function api(version) {
    return {
      version,
      load: (origin, words) => send("load", { origin, words }),
      loadObj: (data) => send("loadObj", { data }),
      loadAsm: (source) => send("loadAsm", { source }),
      start: () => send("start"),
      pause: () => send("pause"),
      step: () => send("step"),
      run: (steps) => send("run", { steps }),
      reset: () => send("reset"),
      setClock: (hz) => send("setClock", { hz }),
      watch: (start, count) => send("watch", { start, count }),
      input: (text) => send("input", { text }),
      setBreakpoints: (addresses) => send("setBreakpoints", { addresses }),
      samples: () => send("samples").then((result) => result.samples),
      catalog: () => send("catalog").then((result) => result.parts),
      install: (parts) => send("install", { parts }),
      challenges: () => send("challenges").then((result) => result.challenges),
      check: (challenge, source) => send("check", { challenge, source }),
      onState(listener) {
        listeners.add(listener);
        return () => listeners.delete(listener);
      },
      terminate() {
        worker.terminate();
        failAll(new Error("emulator terminated"));
      },
    };
  }
}
