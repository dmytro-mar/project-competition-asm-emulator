"use strict";

async function loadEmulator() {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
  go.run(instance);
  return globalThis.emulator;
}

loadEmulator()
  .then((emulator) => {
    document.getElementById("version").textContent = emulator.version();
  })
  .catch((err) => {
    document.getElementById("version").textContent = `failed to load: ${err}`;
  });
