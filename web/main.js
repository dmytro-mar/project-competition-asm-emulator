"use strict";

const ORIGIN = 0x3000;
const DEMO_PROGRAM = [
  0xe20b, 0x2408, 0x5020, 0x6640, 0x1003, 0x1261, 0x14bf, 0x03fb, 0x3002, 0x0fff,
  5, 0, 3, 7, 0xfffe, 10, 100,
];
const SELF_LOOP = 0x0fff;
const FLAGS = [[4, "N"], [2, "Z"], [1, "P"]];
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

function describe(state, words) {
  if (state.error) return `Stopped: ${state.error}`;
  if (state.halted) return "Halted";
  if (words[state.pc - ORIGIN] === SELF_LOOP) return "Looping at END";

  return "Ready";
}

function render(emulator) {
  const state = JSON.parse(emulator.state());
  const words = JSON.parse(emulator.memory(ORIGIN, DEMO_PROGRAM.length));
  const flags = FLAGS.map(([bit, name]) => (state.status & bit ? name : "-")).join("");
  const regs = state.regs.map((v, i) => `R${i} ${hex(v)}  ${String(v).padStart(5)}`);

  document.getElementById("status").textContent =
    `${describe(state, words)} · ${state.steps} instructions · ${state.cycles} cycles`;
  document.getElementById("registers").textContent =
    [...regs, `PC ${hex(state.pc)}`, `NZP ${flags}`].join("\n");
  document.getElementById("memory").textContent = words
    .map((w, i) => `${ORIGIN + i === state.pc ? ">" : " "} ${hex(ORIGIN + i)}  ${hex(w)}`)
    .join("\n");

  return state;
}

function setup(emulator) {
  document.getElementById("version").textContent = emulator.version();
  emulator.load(ORIGIN, DEMO_PROGRAM);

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
