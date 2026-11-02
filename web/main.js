"use strict";

const DEMO_PROGRAM = [0x1001, 0x1102, 0x1203, 0x2000];
const MEMORY_WORDS = 8;
const UNLIMITED_STEPS_PER_FRAME = 100000;

async function loadEmulator() {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
  go.run(instance);
  return wrapErrors(globalThis.emulator);
}

// The Go side returns Error values instead of throwing, so rethrow them here.
function wrapErrors(raw) {
  const wrapped = {};
  for (const [name, fn] of Object.entries(raw)) {
    wrapped[name] = (...args) => {
      const result = fn(...args);
      if (result instanceof Error) throw result;
      return result;
    };
  }
  return wrapped;
}

const hex = (n) => "x" + n.toString(16).toUpperCase().padStart(4, "0");

function render(emulator) {
  const state = JSON.parse(emulator.state());
  document.getElementById("state").textContent = JSON.stringify(state, null, 2);
  const words = JSON.parse(emulator.memory(0, MEMORY_WORDS));
  document.getElementById("memory").textContent = words
    .map((w, addr) => `${addr === state.pc ? ">" : " "} ${hex(addr)}  ${hex(w)}`)
    .join("\n");
  return state;
}

function setup(emulator) {
  document.getElementById("version").textContent = emulator.version();
  emulator.load(0, DEMO_PROGRAM);

  const clock = document.getElementById("clock");
  const startButton = document.getElementById("start");
  let running = false;
  let lastFrame = 0;

  const applyClock = () => emulator.setClock(Number(clock.value));
  const setRunning = (value) => {
    running = value;
    startButton.textContent = running ? "Pause" : "Start";
  };

  function frame(now) {
    if (!running) return;
    if (Number(clock.value) === 0) {
      emulator.run(UNLIMITED_STEPS_PER_FRAME);
    } else {
      emulator.advance(now - lastFrame);
    }
    lastFrame = now;
    if (render(emulator).halted) setRunning(false);
    else requestAnimationFrame(frame);
  }

  startButton.addEventListener("click", () => {
    setRunning(!running);
    if (running) {
      lastFrame = performance.now();
      requestAnimationFrame(frame);
    }
  });
  clock.addEventListener("change", () => {
    applyClock();
    render(emulator);
  });

  const actions = {
    step: () => emulator.step(),
    run: () => emulator.run(100),
    reset: () => emulator.reset(),
  };
  for (const [id, action] of Object.entries(actions)) {
    document.getElementById(id).addEventListener("click", () => {
      action();
      render(emulator);
    });
  }

  applyClock();
  render(emulator);
}

loadEmulator()
  .then(setup)
  .catch((err) => {
    document.getElementById("version").textContent = `failed to load: ${err}`;
  });
