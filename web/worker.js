"use strict";

importScripts("wasm_exec.js");

const go = new Go();

WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
  .then(({ instance }) => go.run(instance))
  .then(() => postMessage({ type: "fatal", error: "emulator exited" }))
  .catch((err) => postMessage({ type: "fatal", error: String(err) }));
